package initialize

import (
	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
)

func InitLogger(cfg settings.LoggerSetting) *logger.LoggerZap {
	return logger.NewLogger(cfg)
}
