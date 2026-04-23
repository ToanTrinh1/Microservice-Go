package middleware

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/pkg/response"
	"github.com/gunk2/go-base/pkg/settings"
	"github.com/redis/go-redis/v9"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	redisStore "github.com/ulule/limiter/v3/drivers/store/redis"
	"go.uber.org/zap"
)

// RateLimitType defines different rate limit tiers
type RateLimitType string

const (
	RateLimitDefault RateLimitType = "default" // General public endpoints
	RateLimitAuth    RateLimitType = "auth"    // Login, register (strict)
	RateLimitAPI     RateLimitType = "api"     // Authenticated API endpoints
)

// rateLimiter holds limiter instances and config
type rateLimiter struct {
	config     settings.RateLimitSetting
	store      limiter.Store
	limiters   map[RateLimitType]*limiter.Limiter
	trustedIPs map[string]bool
	logger     *zap.Logger
	rdb        *redis.Client
}

var rl *rateLimiter

// InitRateLimiter initializes Redis-backed rate limiting
func InitRateLimiter(cfg settings.RateLimitSetting, rdb *redis.Client, logger *zap.Logger) error {
	if !cfg.Enabled {
		logger.Info("Rate limiter is disabled", zap.Bool("enabled", false))
		return nil
	}

	store, err := redisStore.NewStoreWithOptions(rdb, limiter.StoreOptions{
		Prefix:   "ratelimit:",
		MaxRetry: 3,
	})
	if err != nil {
		return fmt.Errorf("failed to create rate limit store: %w", err)
	}

	limiters := make(map[RateLimitType]*limiter.Limiter)

	defaultRate, err := parseRate(cfg.DefaultLimit, cfg.DefaultPeriod)
	if err != nil {
		return err
	}
	limiters[RateLimitDefault] = limiter.New(store, defaultRate)

	authRate, err := parseRate(cfg.AuthLimit, cfg.AuthPeriod)
	if err != nil {
		return err
	}
	limiters[RateLimitAuth] = limiter.New(store, authRate)

	apiRate, err := parseRate(cfg.APILimit, cfg.APIPeriod)
	if err != nil {
		return err
	}
	limiters[RateLimitAPI] = limiter.New(store, apiRate)

	trustedIPs := make(map[string]bool)
	if cfg.TrustedIPs != "" {
		for _, ip := range strings.Split(cfg.TrustedIPs, ",") {
			trustedIPs[strings.TrimSpace(ip)] = true
		}
	}

	rl = &rateLimiter{
		config:     cfg,
		store:      store,
		limiters:   limiters,
		trustedIPs: trustedIPs,
		logger:     logger,
		rdb:        rdb,
	}

	logger.Info("Rate limiter initialized", zap.Bool("enabled", true))
	return nil
}

func parseRate(limit int, period string) (limiter.Rate, error) {
	d, err := time.ParseDuration(period)
	if err != nil {
		return limiter.Rate{}, fmt.Errorf("invalid rate period %s: %w", period, err)
	}
	return limiter.Rate{Limit: int64(limit), Period: d}, nil
}

// RateLimitMiddleware limits by IP with a given tier
func RateLimitMiddleware(limitType RateLimitType) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rl == nil || !rl.config.Enabled {
			c.Next()
			return
		}

		ip := clientIP(c)
		if rl.trustedIPs[ip] {
			c.Next()
			return
		}

		lmt := rl.limiters[limitType]
		key := fmt.Sprintf("%s:%s:%s", limitType, ip, c.FullPath())
		ctx, err := lmt.Get(context.Background(), key)
		if err != nil {
			rl.logger.Warn("rate limiter error", zap.Error(err))
			c.Next()
			return
		}

		setHeaders(c, ctx)
		if ctx.Reached {
			response.ErrorReponse(c, response.ErrTooManyRequests, "Rate limit exceeded. Please try again later.")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimitByUser limits using userID when present; fallback to IP default
func RateLimitByUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		if rl == nil || !rl.config.Enabled {
			c.Next()
			return
		}

		if userID, ok := c.Get("userID"); ok {
			lmt := rl.limiters[RateLimitAPI]
			uid, _ := userID.(int64)
			key := fmt.Sprintf("user:%d", uid)
			ctx, err := lmt.Get(context.Background(), key)
			if err != nil {
				rl.logger.Warn("rate limiter error", zap.Error(err))
				c.Next()
				return
			}
			setHeaders(c, ctx)
			if ctx.Reached {
				response.ErrorReponse(c, response.ErrTooManyRequests, "Rate limit exceeded. Please try again later.")
				c.Abort()
				return
			}
			c.Next()
			return
		}

		// fallback
		RateLimitMiddleware(RateLimitDefault)(c)
	}
}

// RateLimitByIP uses gin middleware driver with custom key getter (handy for simple groups)
func RateLimitByIP(limitType RateLimitType) gin.HandlerFunc {
	if rl == nil || !rl.config.Enabled {
		return func(c *gin.Context) { c.Next() }
	}
	lmt := rl.limiters[limitType]
	return mgin.NewMiddleware(lmt,
		mgin.WithKeyGetter(func(c *gin.Context) string { return clientIP(c) }),
		mgin.WithErrorHandler(func(c *gin.Context, err error) {
			rl.logger.Warn("rate limiter error", zap.Error(err))
			c.Next()
		}),
		mgin.WithLimitReachedHandler(func(c *gin.Context) {
			response.ErrorReponse(c, response.ErrTooManyRequests, "Rate limit exceeded. Please try again later.")
			c.Abort()
		}),
	)
}

// ResetUserLimit clears counters for a user (optional hook after successful auth)
func ResetUserLimit(ctx context.Context, userID int64) error {
	if rl == nil || rl.rdb == nil {
		return nil
	}
	key := fmt.Sprintf("ratelimit:user:%d", userID)
	return rl.rdb.Del(ctx, key).Err()
}

func clientIP(c *gin.Context) string {
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		return xri
	}
	return c.ClientIP()
}

func setHeaders(c *gin.Context, ctx limiter.Context) {
	c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", ctx.Limit))
	c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", ctx.Remaining))
	c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", ctx.Reset))
}
