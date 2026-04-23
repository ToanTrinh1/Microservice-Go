package global

import (
	"database/sql"

	"github.com/gunk2/go-base/pkg/auth"
	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
)

var (
	Config        settings.Config
	Logger        *logger.LoggerZap
	Rdb           *redis.Client
	Pdb           *gorm.DB
	Pdbc          *sql.DB
	KafkaProducer *kafka.Writer
	JWTManager    *auth.JWTManager
)
