package initialize

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func InitPostgreSQLC(cfg settings.PostgreSQLSetting, log *logger.LoggerZap) *sql.DB {
	dsn := "host=%s user=%s password=%s dbname=%s port=%v sslmode=disable TimeZone=Asia/Ho_Chi_Minh"
	s := fmt.Sprintf(dsn, cfg.Host, cfg.UserName, cfg.Password, cfg.DbName, cfg.Port)
	db, err := sql.Open("postgres", s)
	if err != nil {
		log.Error("Init DB SQLC Error", zap.Error(err))
		panic(err)
	}

	// Test connection
	err = db.Ping()
	if err != nil {
		log.Error("Ping DB SQLC Error", zap.Error(err))
		panic(err)
	}

	log.Info("Init DB SQLC success")

	// Set pool
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifeTime) * time.Second)

	return db
}
