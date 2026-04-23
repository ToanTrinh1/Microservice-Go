package initialize

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/pkg/validator"
	"go.uber.org/zap"
)

func Run() (*gin.Engine, *AppDeps) {
	cfg := LoadConfig()
	fmt.Println("Loading config sql", cfg.PostgreSQL.UserName)

	log := InitLogger(cfg.Logger)
	log.Info("Config log ok!!", zap.String("ok", "successs"))

	validator.Init()
	log.Info("Validator initialized")

	pdbc := InitPostgreSQLC(cfg.PostgreSQL, log)
	var rdb = InitRedis(cfg.Redis, log)
	if strings.EqualFold(cfg.Redis.Mode, "sentinel") {
		rdb = InitRedisSentinel(cfg.Redis.Sentinel, log)
	}
	jwtManager := InitJWT(cfg.JWT, rdb)
	InitRateLimiter(cfg.RateLimit, rdb, log)
	kafkaProducer := InitKafka(cfg.Kafka, cfg.Server.Mode)

	deps := &AppDeps{
		Config:        cfg,
		Logger:        log,
		Rdb:           rdb,
		Pdbc:          pdbc,
		KafkaProducer: kafkaProducer,
		JWTManager:    jwtManager,
	}

	router := InitRouter(deps)
	return router, deps
}
