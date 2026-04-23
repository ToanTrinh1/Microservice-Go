package initialize

import (
	"github.com/gunk2/go-base/pkg/auth"
	"github.com/gunk2/go-base/pkg/settings"
	"github.com/redis/go-redis/v9"
)

func InitJWT(cfg settings.JWTSetting, rdb *redis.Client) *auth.JWTManager {
	return auth.NewJWTManager(
		cfg.SecretKey,
		cfg.AccessTokenExpiry,
		cfg.RefreshTokenExpiry,
		cfg.Issuer,
		rdb,
	)
}
