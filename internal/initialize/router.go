package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/database"
	httpinterface "github.com/gunk2/go-base/internal/interfaces/http"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
	"github.com/gunk2/go-base/internal/wire"
	"github.com/gunk2/go-base/pkg/settings"
)

func InitRouter(deps *AppDeps) *gin.Engine {
	// Set Gin mode
	if deps.Config.Server.Mode == "dev" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Build engine with minimal default middleware; add logger only if configured
	r := gin.New()
	if deps.Config.Server.LogRequests {
		r.Use(gin.Logger())
	}
	r.Use(gin.Recovery())
	r.Use(middleware.CorrelationID())

	// Initialize DDD container with Wire
	queries := database.New(deps.Pdbc)
	config := wire.DDDConfig{
		JWTSecret:        deps.Config.JWT.SecretKey,
		JWTRefreshSecret: deps.Config.JWT.RefreshSecretKey,
	}

	container, err := wire.InitDDDContainer(queries, deps.Pdbc, deps.Rdb, deps.KafkaProducer, r, config, deps.Logger)
	if err != nil {
		panic("Failed to initialize DDD container: " + err.Error())
	}

	// Setup routes
	container.Router.Setup()

	// Register health check endpoints (/health/live, /health/ready)
	healthChecker := httpinterface.NewHealthChecker(deps.Pdbc, deps.Rdb, "1.0.0")
	healthChecker.RegisterRoutes(r)

	return r
}

// initRouterForConfig creates a gin.Engine with mode set from config (for grpc or other entry points)
func InitGinEngine(cfg settings.ServerSetting) *gin.Engine {
	if cfg.Mode == "dev" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	return r
}
