package initialize

import (
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// InitRateLimiter initializes rate limiting
func InitRateLimiter(cfg settings.RateLimitSetting, rdb *redis.Client, log *logger.LoggerZap) {
	if err := middleware.InitRateLimiter(cfg, rdb, log.Logger); err != nil {
		log.Error("Rate limiter initialization failed", zap.Error(err))
		return
	}
	log.Info("Rate limiter initialized", zap.Bool("enabled", cfg.Enabled))
}
