package http

import (
	"context"
	"database/sql"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type HealthStatus string

const (
	HealthStatusUp      HealthStatus = "UP"
	HealthStatusDown    HealthStatus = "DOWN"
	HealthStatusDegraded HealthStatus = "DEGRADED"
)

type ComponentHealth struct {
	Status  HealthStatus `json:"status"`
	Message string       `json:"message,omitempty"`
	Latency string       `json:"latency,omitempty"`
}

type HealthResponse struct {
	Status     HealthStatus               `json:"status"`
	Timestamp  string                     `json:"timestamp"`
	Version    string                     `json:"version,omitempty"`
	Components map[string]ComponentHealth `json:"components,omitempty"`
}

type HealthChecker struct {
	db      *sql.DB
	redis   redis.UniversalClient
	version string
	timeout time.Duration
}

func NewHealthChecker(db *sql.DB, redis redis.UniversalClient, version string) *HealthChecker {
	return &HealthChecker{
		db:      db,
		redis:   redis,
		version: version,
		timeout: 5 * time.Second,
	}
}

func (h *HealthChecker) LivenessHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    HealthStatusUp,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	}
}

func (h *HealthChecker) ReadinessHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
		defer cancel()

		response := HealthResponse{
			Status:     HealthStatusUp,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
			Version:    h.version,
			Components: make(map[string]ComponentHealth),
		}

		var wg sync.WaitGroup
		var mu sync.Mutex

		wg.Add(2)

		go func() {
			defer wg.Done()
			health := h.checkDatabase(ctx)
			mu.Lock()
			response.Components["database"] = health
			if health.Status != HealthStatusUp {
				response.Status = HealthStatusDegraded
			}
			mu.Unlock()
		}()

		go func() {
			defer wg.Done()
			health := h.checkRedis(ctx)
			mu.Lock()
			response.Components["redis"] = health
			if health.Status != HealthStatusUp {
				response.Status = HealthStatusDegraded
			}
			mu.Unlock()
		}()

		wg.Wait()

		for _, comp := range response.Components {
			if comp.Status == HealthStatusDown {
				response.Status = HealthStatusDown
				break
			}
		}

		statusCode := http.StatusOK
		if response.Status == HealthStatusDown {
			statusCode = http.StatusServiceUnavailable
		}

		c.JSON(statusCode, response)
	}
}

func (h *HealthChecker) checkDatabase(ctx context.Context) ComponentHealth {
	start := time.Now()

	if h.db == nil {
		return ComponentHealth{
			Status:  HealthStatusDown,
			Message: "database connection not configured",
		}
	}

	if err := h.db.PingContext(ctx); err != nil {
		return ComponentHealth{
			Status:  HealthStatusDown,
			Message: err.Error(),
			Latency: time.Since(start).String(),
		}
	}

	return ComponentHealth{
		Status:  HealthStatusUp,
		Latency: time.Since(start).String(),
	}
}

func (h *HealthChecker) checkRedis(ctx context.Context) ComponentHealth {
	start := time.Now()

	if h.redis == nil {
		return ComponentHealth{
			Status:  HealthStatusDown,
			Message: "redis connection not configured",
		}
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		return ComponentHealth{
			Status:  HealthStatusDown,
			Message: err.Error(),
			Latency: time.Since(start).String(),
		}
	}

	return ComponentHealth{
		Status:  HealthStatusUp,
		Latency: time.Since(start).String(),
	}
}

func (h *HealthChecker) RegisterRoutes(r *gin.Engine) {
	health := r.Group("/health")
	{
		health.GET("/live", h.LivenessHandler())
		health.GET("/ready", h.ReadinessHandler())
	}
}
