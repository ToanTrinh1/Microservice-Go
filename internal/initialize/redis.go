package initialize

import (
	"context"
	"fmt"

	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func InitRedis(cfg settings.RedisSetting, log *logger.LoggerZap) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		log.Error("Redis initialization Error", zap.Error(err))
		panic(err)
	}
	log.Info("Init Redis success")
	return rdb
}

func InitRedisSentinel(cfg settings.RedisSentinelSetting, log *logger.LoggerZap) *redis.Client {
	if cfg.MasterName == "" || len(cfg.Addrs) == 0 {
		err := fmt.Errorf("invalid redis sentinel config: master_name and addrs are required")
		log.Error("Redis Sentinel initialization Error", zap.Error(err))
		panic(err)
	}

	rdb := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    cfg.MasterName,
		SentinelAddrs: cfg.Addrs,
		DB:            cfg.DB,
		Password:      cfg.Password,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		log.Error("Redis Sentinel initialization Error", zap.Error(err))
		panic(err)
	}
	log.Info("Init Redis Sentinel success")
	return rdb
}
