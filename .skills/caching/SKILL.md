---
name: caching
description: Multi-layer caching architecture for go-base. Use when implementing caching for read-heavy endpoints, configuring cache invalidation, or troubleshooting cache issues. Covers Ristretto (local), Redis (distributed), SWR, singleflight, and stampede prevention.
metadata:
  author: go-base-team
  version: "1.0"
---

# Multi-Layer Caching

## Architecture

```
Request → Local Cache (Ristretto) → Redis Cache → Database (PostgreSQL)
            ~1μs                     ~1ms            ~10ms
```

## 3-Layer Cache Strategy

| Layer | Technology | TTL | Purpose |
|-------|-----------|-----|---------|
| L1 | Ristretto (in-memory) | Short (30s-5min) | Ultra-fast hot data |
| L2 | Redis (distributed) | Medium (5min-1h) | Shared across instances |
| L3 | PostgreSQL | Permanent | Source of truth |

## Key Patterns Implemented

### 1. Stale-While-Revalidate (SWR)
Serve stale cache immediately, refresh in background:
- Reduces perceived latency
- Cache never "misses" for frequently accessed data

### 2. Singleflight
Deduplicate concurrent requests for same key:
- 100 concurrent requests for same ticket → only 1 DB query
- Others wait and share the result

### 3. Distributed Lock (RedisLock)
Prevent cache stampede on expiry:
- Only one instance refreshes cache
- Others serve stale or wait briefly

### 4. Negative Caching
Cache "not found" results too:
- Prevents repeated DB queries for non-existent items
- Short TTL (30s) to allow eventual creation

### 5. TTL Jitter
Randomize expiration to prevent thundering herd:
- Base TTL ± random percentage
- Prevents all caches from expiring simultaneously

### 6. Pub/Sub Invalidation
Cross-instance cache invalidation via Redis pub/sub:
- Instance A updates DB → publishes invalidation
- Instance B, C receive → clear local Ristretto cache

## Implementation Reference

See `internal/infrastructure/cache/` for the full implementation and
`internal/domain/ticket/` for the cache repository interface.

### Domain Cache Interface

```go
// In domain layer - internal/domain/{aggregate}/repository.go
type CacheRepository interface {
    Get(ctx context.Context, id TicketID) (*TicketItem, error)
    Set(ctx context.Context, item *TicketItem) error
    Delete(ctx context.Context, id TicketID) error
}
```

### Cache Key Convention

```
{project}:{entity}:{id}
```
Examples:
- `go-base:ticket:123`
- `go-base:user:456`
- `go-base:product:789`

### Domain Service with Cache

```go
func (s *Service) GetByID(ctx context.Context, id TicketID) (*TicketItem, error) {
    // 1. Try cache first
    if s.cacheRepo != nil {
        item, err := s.cacheRepo.Get(ctx, id)
        if err == nil {
            return item, nil
        }
    }

    // 2. Fallback to DB
    item, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // 3. Populate cache
    if s.cacheRepo != nil {
        _ = s.cacheRepo.Set(ctx, item)
    }

    return item, nil
}
```

## When to Add Caching

Add caching when:
- Endpoint is **read-heavy** (>80% reads)
- Data changes **infrequently**
- Response time is **critical** (flash sales, product pages)
- Database is a **bottleneck**

Skip caching when:
- Data changes on every request
- Strong consistency is required
- Data is user-specific and rarely re-read

## Wire DI Setup

```go
// In infrastructureSet
cache.NewTicketCacheRepository,
wire.Bind(new(ticketdomain.CacheRepository), new(*cache.TicketCacheRepository)),
provideLocalCache,

// Provider function
func provideLocalCache() *ristretto.Cache {
    cache, _ := ristretto.NewCache(&ristretto.Config{
        NumCounters: 1e7,
        MaxCost:     1 << 30,  // 1GB
        BufferItems: 64,
    })
    return cache
}
```

## Cache Invalidation

```go
// After mutation (create/update/delete), invalidate cache
func (s *Service) UpdateItem(ctx context.Context, id TicketID, ...) error {
    // 1. Update DB
    err := s.repo.Update(ctx, id, ...)
    if err != nil { return err }

    // 2. Invalidate cache
    if s.cacheRepo != nil {
        _ = s.cacheRepo.Delete(ctx, id)
    }

    return nil
}
```

## Monitoring

Cache metrics are exposed via Prometheus at `/metrics`:
- `cache_hits_total` - L1/L2 hit count
- `cache_misses_total` - Cache miss count
- `cache_latency_seconds` - Cache operation latency
