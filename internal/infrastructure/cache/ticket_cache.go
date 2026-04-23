package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bsm/redislock"
	"github.com/dgraph-io/ristretto/v2"
	"github.com/gunk2/go-base/internal/domain/ticket"
	"github.com/gunk2/go-base/pkg/logger"
	"github.com/redis/go-redis/v9"
	"github.com/vmihailenco/msgpack/v5"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

const (
	ticketKeyPrefix    = "ticket_item:"
	ticketLockPrefix   = "lock:ticket_item:"
	ticketInvalidateCh = "ticket:invalidate"

	// Base TTL values (in seconds)
	baseFreshTTL       = 60  // 1 minute fresh
	baseStaleMaxTTL    = 300 // 5 minutes max stale
	localCacheTTL      = 60  // 1 minute local cache
	distributedLockTTL = 5 * time.Second

	// Negative cache TTL (for not found)
	negativeCacheTTL = 30 // 30 seconds

	// Background refresh control
	maxBgRefreshInFlight = 100

	// Jitter range (percentage)
	jitterPercent = 20

	// Negative cache marker
	negativeCacheMarker = "__nil__"
)

// localNotFoundMarker is stored in local cache to represent "not found"
type localNotFoundMarker struct{}

// CacheEnvelope wraps cached data with SWR metadata
type CacheEnvelope struct {
	Payload        []byte `msgpack:"p"`           // Msgpack-encoded TicketCacheDTO
	FreshUntilUnix int64  `msgpack:"fu"`          // Unix timestamp: data is fresh until this time
	StaleUntilUnix int64  `msgpack:"su"`          // Unix timestamp: data can be served stale until this time
	V              int    `msgpack:"v"`           // Version for future migrations
	JSON           []byte `msgpack:"j,omitempty"` // Pre-encoded JSON for API responses
}

// TicketCacheDTO is used for msgpack serialization (faster than JSON)
type TicketCacheDTO struct {
	ID             int64     `msgpack:"id"`
	Name           string    `msgpack:"name"`
	Description    string    `msgpack:"desc"`
	StockInitial   int       `msgpack:"si"`
	StockAvailable int       `msgpack:"sa"`
	StockPrepared  bool      `msgpack:"sp"`
	PriceOriginal  int64     `msgpack:"po"`
	PriceFlash     int64     `msgpack:"pf"`
	SaleStartTime  time.Time `msgpack:"sst"`
	SaleEndTime    time.Time `msgpack:"set"`
	Status         int       `msgpack:"st"`
	ActivityID     int64     `msgpack:"aid"`
	CreatedAt      time.Time `msgpack:"ca"`
	UpdatedAt      time.Time `msgpack:"ua"`
}

// TicketCacheJSONDTO is used for pre-encoded JSON responses
type TicketCacheJSONDTO struct {
	TicketItemID   int64  `json:"ticketItemId"`
	TicketItemName string `json:"ticketItemName"`
	StockAvailable int    `json:"stockAvailable"`
	StockInitial   int    `json:"stockInitial"`
}

// TicketCacheResponse is the pre-encoded API response shape stored in cache
type TicketCacheResponse struct {
	Code    int                `json:"code"`
	Message string             `json:"message"`
	Data    TicketCacheJSONDTO `json:"data"`
}

// TicketCache implements ticket.CacheRepository with advanced caching techniques
// Features:
// - Three-layer caching: Local Cache (Ristretto) -> Redis -> Database
// - Singleflight: Prevents duplicate in-flight requests within same process
// - Distributed Lock: Prevents cache stampede across multiple instances
// - SWR (Stale-While-Revalidate): Serve stale data while refreshing in background
// - Negative Caching: Cache "not found" results to prevent repeated DB queries
// - TTL Jitter: Randomize TTL to prevent cache stampede
// - Pre-encoded JSON: Store pre-encoded JSON for faster API responses
// - Pub/Sub: Cross-instance cache invalidation
type TicketCache struct {
	redis      *redis.Client
	localCache *ristretto.Cache[string, any] // Changed to any to support both *ticket.TicketItem and localNotFoundMarker
	locker     *redislock.Client
	sfGroup    singleflight.Group
	logger     *logger.LoggerZap

	// Background refresh control
	bgRefreshInFlight int64
	bgRefreshMu       sync.Mutex

	// Pre-encoded JSON cache (local only, for API responses)
	jsonCache *ristretto.Cache[string, []byte]
}

// NewTicketCache creates a new ticket cache with advanced features
func NewTicketCache(redisClient *redis.Client, localCache *ristretto.Cache[string, any], log *logger.LoggerZap) *TicketCache {
	// Create JSON cache for pre-encoded responses
	jsonCache, _ := ristretto.NewCache(&ristretto.Config[string, []byte]{
		NumCounters: 1e4,
		MaxCost:     1 << 24, // 16MB
		BufferItems: 64,
	})

	return &TicketCache{
		redis:      redisClient,
		localCache: localCache,
		locker:     redislock.New(redisClient),
		jsonCache:  jsonCache,
		logger:     log,
	}
}

// ttlWithJitter adds random jitter to prevent cache stampede
func (c *TicketCache) ttlWithJitter(baseTTL int) time.Duration {
	jitter := rand.Intn(baseTTL * jitterPercent / 100)
	return time.Duration(baseTTL+jitter) * time.Second
}

// getFromLocalCache - Layer 1: Local Cache (Ristretto) - fastest
// Returns: item, isNegative, found
func (c *TicketCache) getFromLocalCache(id ticket.TicketID) (*ticket.TicketItem, bool, bool) {
	key := c.formatKey(id)
	val, found := c.localCache.Get(key)
	if !found {
		return nil, false, false
	}

	// Check for negative cache marker
	if _, isNegative := val.(localNotFoundMarker); isNegative {
		return nil, true, true
	}

	item, ok := val.(*ticket.TicketItem)
	if !ok {
		return nil, false, false
	}
	return item, false, true
}

// setToLocalCache stores item in local cache AND jsonCache together
func (c *TicketCache) setToLocalCache(id ticket.TicketID, item *ticket.TicketItem) {
	key := c.formatKey(id)
	c.localCache.SetWithTTL(key, item, 1, time.Duration(localCacheTTL)*time.Second)

	// Also pre-generate and cache JSON for fast path
	jsonEnvelope := TicketCacheResponse{
		Code:    http.StatusOK,
		Message: "",
		Data: TicketCacheJSONDTO{
			TicketItemID:   item.ID().Value(),
			TicketItemName: item.Name(),
			StockAvailable: item.Stock().Available(),
			StockInitial:   item.Stock().Initial(),
		},
	}
	if jsonData, err := json.Marshal(jsonEnvelope); err == nil {
		c.jsonCache.SetWithTTL(key, jsonData, 1, time.Duration(localCacheTTL)*time.Second)
	}
}

// setNegativeToLocalCache stores negative cache marker
func (c *TicketCache) setNegativeToLocalCache(id ticket.TicketID) {
	key := c.formatKey(id)
	c.localCache.SetWithTTL(key, localNotFoundMarker{}, 1, time.Duration(negativeCacheTTL)*time.Second)
}

// getFromRedisCache - Layer 2: Redis Cache with SWR support
// Returns: item, envelope, isNegative, isStale, error
func (c *TicketCache) getFromRedisCache(ctx context.Context, id ticket.TicketID) (*ticket.TicketItem, *CacheEnvelope, bool, bool, error) {
	key := c.formatKey(id)
	data, err := c.redis.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil, false, false, nil // Cache miss
		}
		return nil, nil, false, false, err
	}

	// Check for negative cache marker
	if string(data) == negativeCacheMarker {
		return nil, nil, true, false, nil
	}

	// Deserialize envelope
	var envelope CacheEnvelope
	if err := msgpack.Unmarshal(data, &envelope); err != nil {
		return nil, nil, false, false, err
	}

	// Deserialize payload
	item, err := c.deserializePayload(envelope.Payload)
	if err != nil {
		return nil, nil, false, false, err
	}

	// Check SWR status
	now := time.Now().Unix()
	isStale := now > envelope.FreshUntilUnix

	// If past stale deadline, treat as cache miss
	if now > envelope.StaleUntilUnix {
		return nil, nil, false, false, nil
	}

	return item, &envelope, false, isStale, nil
}

// setToRedisCache stores item in Redis with SWR envelope
func (c *TicketCache) setToRedisCache(ctx context.Context, item *ticket.TicketItem) error {
	key := c.formatKey(item.ID())

	// Create DTO and serialize payload
	payload, err := c.serializePayload(item)
	if err != nil {
		return fmt.Errorf("serialize payload failed: %w", err)
	}

	// Pre-encode JSON for API responses (entire response envelope)
	jsonEnvelope := TicketCacheResponse{
		Code:    http.StatusOK,
		Message: "",
		Data: TicketCacheJSONDTO{
			TicketItemID:   item.ID().Value(),
			TicketItemName: item.Name(),
			StockAvailable: item.Stock().Available(),
			StockInitial:   item.Stock().Initial(),
		},
	}
	jsonData, err := json.Marshal(jsonEnvelope)
	if err != nil {
		return fmt.Errorf("json marshal failed: %w", err)
	}

	// Create envelope with SWR timestamps
	now := time.Now().Unix()
	freshTTL := c.ttlWithJitter(baseFreshTTL)
	staleMaxTTL := c.ttlWithJitter(baseStaleMaxTTL)

	envelope := CacheEnvelope{
		Payload:        payload,
		FreshUntilUnix: now + int64(freshTTL.Seconds()),
		StaleUntilUnix: now + int64(staleMaxTTL.Seconds()),
		V:              1,
		JSON:           jsonData,
	}

	// Serialize envelope
	data, err := msgpack.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("serialize envelope failed: %w", err)
	}

	return c.redis.Set(ctx, key, data, staleMaxTTL).Err()
}

// setNegativeToRedisCache stores negative cache marker
func (c *TicketCache) setNegativeToRedisCache(ctx context.Context, id ticket.TicketID) error {
	key := c.formatKey(id)
	return c.redis.Set(ctx, key, negativeCacheMarker, time.Duration(negativeCacheTTL)*time.Second).Err()
}

// Get retrieves a ticket item from cache (local -> redis)
func (c *TicketCache) Get(ctx context.Context, id ticket.TicketID) (*ticket.TicketItem, error) {
	// Layer 1: Try local cache first (fastest)
	if item, isNegative, found := c.getFromLocalCache(id); found {
		if isNegative {
			return nil, ticket.ErrTicketNotFound
		}
		return item, nil
	}

	// Layer 2: Try Redis cache
	item, _, isNegative, _, err := c.getFromRedisCache(ctx, id)
	if err != nil {
		return nil, err
	}
	if isNegative {
		c.setNegativeToLocalCache(id)
		return nil, ticket.ErrTicketNotFound
	}
	if item != nil {
		// Warm up local cache
		c.setToLocalCache(id, item)
		return item, nil
	}

	return nil, ticket.ErrTicketNotFound // Cache miss
}

// Set stores a ticket item in both caches
func (c *TicketCache) Set(ctx context.Context, item *ticket.TicketItem) error {
	// Store in Redis first
	if err := c.setToRedisCache(ctx, item); err != nil {
		return err
	}
	// Then local cache
	c.setToLocalCache(item.ID(), item)
	return nil
}

// Delete removes a ticket item from all caches
func (c *TicketCache) Delete(ctx context.Context, id ticket.TicketID) error {
	key := c.formatKey(id)
	c.localCache.Del(key)
	c.jsonCache.Del(key)
	return c.redis.Del(ctx, key).Err()
}

// GetWithLock retrieves ticket with SWR + singleflight + distributed lock
// Flow: Local Cache -> Singleflight -> Redis (SWR check) -> Distributed Lock -> Database
func (c *TicketCache) GetWithLock(ctx context.Context, id ticket.TicketID, loader func() (*ticket.TicketItem, error)) (*ticket.TicketItem, error) {
	key := c.formatKey(id)

	// Layer 1: Check Local Cache first (fastest)
	// Note: jsonCache is always populated together with localCache in setToLocalCache
	if item, isNegative, found := c.getFromLocalCache(id); found {
		if isNegative {
			return nil, ticket.ErrTicketNotFound
		}
		return item, nil
	}

	// Layer 2: Use singleflight to prevent duplicate in-flight requests
	result, err, _ := c.sfGroup.Do(key, func() (interface{}, error) {
		return c.getWithSWRAndLock(ctx, id, loader)
	})

	if err != nil {
		return nil, err
	}

	if result == nil {
		return nil, ticket.ErrTicketNotFound
	}

	return result.(*ticket.TicketItem), nil
}

// getWithSWRAndLock handles Redis SWR check and distributed lock
func (c *TicketCache) getWithSWRAndLock(ctx context.Context, id ticket.TicketID, loader func() (*ticket.TicketItem, error)) (*ticket.TicketItem, error) {
	// Layer 2: Check Redis Cache with SWR
	item, _, isNegative, isStale, err := c.getFromRedisCache(ctx, id)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	// Handle negative cache
	if isNegative {
		c.setNegativeToLocalCache(id)
		return nil, ticket.ErrTicketNotFound
	}

	// If we have data (fresh or stale)
	if item != nil {
		// setToLocalCache also populates jsonCache
		c.setToLocalCache(id, item)

		if isStale {
			// Stale data - trigger background refresh
			c.triggerBackgroundRefresh(id, loader)
		}

		return item, nil
	}

	// Layer 3: Acquire distributed lock and query database
	return c.getFromDatabaseWithLock(ctx, id, loader)
}

// triggerBackgroundRefresh starts a goroutine to refresh cache in background
func (c *TicketCache) triggerBackgroundRefresh(id ticket.TicketID, loader func() (*ticket.TicketItem, error)) {
	// Check if we can start another background refresh
	if atomic.LoadInt64(&c.bgRefreshInFlight) >= maxBgRefreshInFlight {
		return
	}

	atomic.AddInt64(&c.bgRefreshInFlight, 1)

	go func() {
		defer atomic.AddInt64(&c.bgRefreshInFlight, -1)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		item, err := loader()
		if err != nil {
			c.logger.Warn("BG REFRESH FAILED", zap.Int64("ticketID", id.Value()), zap.Error(err))
			return
		}

		if item == nil {
			// Item was deleted - set negative cache
			if err := c.setNegativeToRedisCache(ctx, id); err != nil {
				c.logger.Warn("BG REFRESH SET NEGATIVE FAILED", zap.Int64("ticketID", id.Value()), zap.Error(err))
			}
			c.setNegativeToLocalCache(id)
			return
		}

		if err := c.setToRedisCache(ctx, item); err != nil {
			c.logger.Warn("BG REFRESH SET REDIS FAILED", zap.Int64("ticketID", id.Value()), zap.Error(err))
			return
		}
		c.setToLocalCache(id, item)

	}()
}

// getFromDatabaseWithLock queries DB under a distributed lock then populates caches
func (c *TicketCache) getFromDatabaseWithLock(ctx context.Context, id ticket.TicketID, loader func() (*ticket.TicketItem, error)) (*ticket.TicketItem, error) {
	lockKey := c.formatLockKey(id)
	ticketID := id.Value()

	// Try to acquire lock with retry
	lock, err := c.locker.Obtain(ctx, lockKey, distributedLockTTL, &redislock.Options{
		RetryStrategy: redislock.LimitRetry(redislock.LinearBackoff(100*time.Millisecond), 50),
	})
	if err != nil {
		c.logger.Warn("DISTRIBUTED LOCK FAILED, DIRECT QUERY", zap.Int64("ticketID", ticketID), zap.Error(err))
		// Fallback to direct query if can't get lock
		return loader()
	}
	defer func() {
		if err := lock.Release(ctx); err != nil {
			c.logger.Warn("LOCK RELEASE FAILED", zap.Int64("ticketID", ticketID), zap.Error(err))
		}
	}()

	// Double-check Redis after obtaining the lock
	if item, _, isNegative, _, err := c.getFromRedisCache(ctx, id); err == nil {
		if isNegative {
			c.setNegativeToLocalCache(id)
			return nil, ticket.ErrTicketNotFound
		}
		if item != nil {
			c.setToLocalCache(id, item)
			return item, nil
		}
	}

	c.logger.Info("DISTRIBUTED LOCK ACQUIRED -> QUERY DATABASE", zap.Int64("ticketID", ticketID))

	// Load from database
	item, err := loader()
	if err != nil {
		return nil, err
	}

	// Handle "not found" - set negative cache
	if item == nil {
		if err := c.setNegativeToRedisCache(ctx, id); err != nil {
			c.logger.Warn("SET NEGATIVE REDIS FAILED", zap.Int64("ticketID", ticketID), zap.Error(err))
		}
		c.setNegativeToLocalCache(id)
		return nil, ticket.ErrTicketNotFound
	}

	// Populate caches
	if err := c.setToRedisCache(ctx, item); err != nil {
		c.logger.Warn("REDIS CACHE SET FAILED", zap.Int64("ticketID", ticketID), zap.Error(err))
	}
	c.setToLocalCache(id, item)

	return item, nil
}

// GetPreEncodedJSON returns pre-encoded JSON from cache
func (c *TicketCache) GetPreEncodedJSON(ctx context.Context, id ticket.TicketID) ([]byte, error) {
	key := c.formatKey(id)

	// Try local JSON cache first (fastest path)
	if jsonData, found := c.jsonCache.Get(key); found {
		return jsonData, nil
	}

	// Try local item cache - avoid Redis round trip if item is cached locally
	if item, isNegative, found := c.getFromLocalCache(id); found {
		if isNegative {
			return nil, ticket.ErrTicketNotFound
		}
		// Generate JSON from local item
		jsonEnvelope := TicketCacheResponse{
			Code:    http.StatusOK,
			Message: "",
			Data: TicketCacheJSONDTO{
				TicketItemID:   item.ID().Value(),
				TicketItemName: item.Name(),
				StockAvailable: item.Stock().Available(),
				StockInitial:   item.Stock().Initial(),
			},
		}
		jsonData, err := json.Marshal(jsonEnvelope)
		if err != nil {
			return nil, err
		}
		c.jsonCache.SetWithTTL(key, jsonData, 1, time.Duration(localCacheTTL)*time.Second)
		return jsonData, nil
	}

	// Fallback to Redis only if local cache miss
	item, envelope, isNegative, _, err := c.getFromRedisCache(ctx, id)
	if err != nil {
		return nil, err
	}

	if isNegative || item == nil {
		return nil, ticket.ErrTicketNotFound
	}

	// Use pre-encoded JSON from envelope if available
	if envelope != nil && len(envelope.JSON) > 0 {
		c.jsonCache.SetWithTTL(key, envelope.JSON, 1, time.Duration(localCacheTTL)*time.Second)
		return envelope.JSON, nil
	}

	// Fallback: encode JSON on the fly
	jsonEnvelope := TicketCacheResponse{
		Code:    http.StatusOK,
		Message: "",
		Data: TicketCacheJSONDTO{
			TicketItemID:   item.ID().Value(),
			TicketItemName: item.Name(),
			StockAvailable: item.Stock().Available(),
			StockInitial:   item.Stock().Initial(),
		},
	}
	jsonData, err := json.Marshal(jsonEnvelope)
	if err != nil {
		return nil, err
	}

	c.jsonCache.SetWithTTL(key, jsonData, 1, time.Duration(localCacheTTL)*time.Second)
	return jsonData, nil
}

// PublishInvalidation publishes cache invalidation event via Pub/Sub
func (c *TicketCache) PublishInvalidation(ctx context.Context, id ticket.TicketID) error {
	ticketID := id.Value()

	// Delete from local caches first
	key := c.formatKey(id)
	c.localCache.Del(key)
	c.jsonCache.Del(key)

	// Delete from Redis
	if err := c.redis.Del(ctx, key).Err(); err != nil {
		c.logger.Warn("REDIS DELETE FAILED", zap.Int64("ticketID", ticketID), zap.Error(err))
	}

	// Publish invalidation event to other instances
	err := c.redis.Publish(ctx, ticketInvalidateCh, ticketID).Err()
	if err != nil {
		c.logger.Warn("PUBLISH INVALIDATION FAILED", zap.Int64("ticketID", ticketID), zap.Error(err))
		return err
	}

	c.logger.Debug("PUBLISHED INVALIDATION", zap.Int64("ticketID", ticketID))
	return nil
}

// StartInvalidationSubscriber starts listening for invalidation events from other instances
func (c *TicketCache) StartInvalidationSubscriber(ctx context.Context) error {
	pubsub := c.redis.Subscribe(ctx, ticketInvalidateCh)

	go func() {
		defer pubsub.Close()

		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				c.logger.Info("INVALIDATION SUBSCRIBER STOPPED")
				return
			case msg := <-ch:
				if msg == nil {
					continue
				}

				var ticketID int64
				if _, err := fmt.Sscanf(msg.Payload, "%d", &ticketID); err != nil {
					c.logger.Warn("INVALID INVALIDATION MESSAGE", zap.String("payload", msg.Payload))
					continue
				}

				// Clear local caches
				id, err := ticket.NewTicketID(ticketID)
				if err != nil {
					continue
				}

				key := c.formatKey(id)
				c.localCache.Del(key)
				c.jsonCache.Del(key)

				c.logger.Debug("RECEIVED INVALIDATION", zap.Int64("ticketID", ticketID))
			}
		}
	}()

	c.logger.Info("INVALIDATION SUBSCRIBER STARTED", zap.String("channel", ticketInvalidateCh))
	return nil
}

func (c *TicketCache) formatKey(id ticket.TicketID) string {
	return fmt.Sprintf("%s%d", ticketKeyPrefix, id.Value())
}

func (c *TicketCache) formatLockKey(id ticket.TicketID) string {
	return fmt.Sprintf("%s%d", ticketLockPrefix, id.Value())
}

// serializePayload serializes ticket item to msgpack bytes
func (c *TicketCache) serializePayload(item *ticket.TicketItem) ([]byte, error) {
	dto := TicketCacheDTO{
		ID:             item.ID().Value(),
		Name:           item.Name(),
		Description:    item.Description(),
		StockInitial:   item.Stock().Initial(),
		StockAvailable: item.Stock().Available(),
		StockPrepared:  item.Stock().IsPrepared(),
		PriceOriginal:  item.Price().Original(),
		PriceFlash:     item.Price().Flash(),
		SaleStartTime:  item.SalePeriod().StartTime(),
		SaleEndTime:    item.SalePeriod().EndTime(),
		Status:         int(item.Status()),
		ActivityID:     item.ActivityID(),
		CreatedAt:      item.CreatedAt(),
		UpdatedAt:      item.UpdatedAt(),
	}
	return msgpack.Marshal(dto)
}

// deserializePayload deserializes msgpack bytes to ticket item
func (c *TicketCache) deserializePayload(data []byte) (*ticket.TicketItem, error) {
	var dto TicketCacheDTO
	if err := msgpack.Unmarshal(data, &dto); err != nil {
		return nil, err
	}

	id, _ := ticket.NewTicketID(dto.ID)
	stock, _ := ticket.NewStock(dto.StockInitial, dto.StockAvailable, dto.StockPrepared)
	price, _ := ticket.NewPrice(dto.PriceOriginal, dto.PriceFlash)
	salePeriod, _ := ticket.NewSalePeriod(dto.SaleStartTime, dto.SaleEndTime)

	return ticket.Reconstitute(
		id,
		dto.Name,
		dto.Description,
		stock,
		price,
		salePeriod,
		ticket.TicketStatus(dto.Status),
		dto.ActivityID,
		dto.CreatedAt,
		dto.UpdatedAt,
	), nil
}

// Ensure TicketCache implements ticket.CacheRepository
var _ ticket.CacheRepository = (*TicketCache)(nil)
