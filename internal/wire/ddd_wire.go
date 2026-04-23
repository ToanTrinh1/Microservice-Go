//go:build wireinject
// +build wireinject

package wire

import (
	"database/sql"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/gunk2/go-base/internal/application"
	"github.com/gunk2/go-base/internal/application/command/auth"
	usercommand "github.com/gunk2/go-base/internal/application/command/user"
	appmiddleware "github.com/gunk2/go-base/internal/application/middleware"
	ticketquery "github.com/gunk2/go-base/internal/application/query/ticket"
	userquery "github.com/gunk2/go-base/internal/application/query/user"
	"github.com/gunk2/go-base/internal/database"
	authdomain "github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/internal/domain/shared"
	ticketdomain "github.com/gunk2/go-base/internal/domain/ticket"
	userdomain "github.com/gunk2/go-base/internal/domain/user"
	"github.com/gunk2/go-base/internal/infrastructure/cache"
	"github.com/gunk2/go-base/internal/infrastructure/outbox"
	"github.com/gunk2/go-base/internal/infrastructure/persistence/postgres"
	redisstore "github.com/gunk2/go-base/internal/infrastructure/persistence/redis"
	"github.com/gunk2/go-base/internal/infrastructure/security"
	"github.com/gunk2/go-base/internal/interfaces/http/controller"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
	"github.com/gunk2/go-base/internal/interfaces/http/router"
	"github.com/gunk2/go-base/pkg/logger"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

// DDDConfig holds configuration for DDD components
type DDDConfig struct {
	JWTSecret        string
	JWTRefreshSecret string
}

// DDDContainer holds all DDD components
type DDDContainer struct {
	Router          *router.Router
	OutboxProcessor *outbox.OutboxProcessor
	Bus             *application.Bus
}

// Infrastructure providers
var infrastructureSet = wire.NewSet(
	// Unit of Work
	postgres.NewPostgresUnitOfWork,
	wire.Bind(new(shared.UnitOfWork), new(*postgres.PostgresUnitOfWork)),

	// Repositories
	postgres.NewUserRepository,
	wire.Bind(new(userdomain.Repository), new(*postgres.UserRepository)),

	postgres.NewVerificationRepository,
	wire.Bind(new(authdomain.VerificationRepository), new(*postgres.VerificationRepository)),

	postgres.NewTicketRepository,
	wire.Bind(new(ticketdomain.Repository), new(*postgres.TicketRepository)),

	// Redis stores
	redisstore.NewOTPStore,
	wire.Bind(new(authdomain.OTPStore), new(*redisstore.OTPStore)),

	// Local cache (Ristretto)
	provideLocalCache,

	// Cache
	cache.NewTicketCache,
	wire.Bind(new(ticketdomain.CacheRepository), new(*cache.TicketCache)),

	// Security
	provideTokenManager,
	wire.Bind(new(authdomain.TokenManager), new(*security.JWTTokenManager)),

	security.NewHashService,
	wire.Bind(new(authdomain.HashService), new(*security.HashService)),

	// Password hasher for user domain
	security.NewPasswordHasher,
	wire.Bind(new(userdomain.PasswordHasher), new(*security.PasswordHasher)),

	// Outbox pattern (transactional event publishing)
	outbox.NewPostgresOutboxRepository,
	wire.Bind(new(outbox.OutboxRepository), new(*outbox.PostgresOutboxRepository)),

	outbox.NewTransactionalOutbox,
	wire.Bind(new(shared.EventPublisher), new(*outbox.TransactionalOutbox)),

	outbox.NewKafkaOutboxPublisher,
	wire.Bind(new(outbox.OutboxPublisher), new(*outbox.KafkaOutboxPublisher)),

	outbox.NewOutboxProcessor,
)

// Domain services
var domainServiceSet = wire.NewSet(
	userdomain.NewService,
	authdomain.NewService,
	ticketdomain.NewService,
)

// Application command handlers
var commandHandlerSet = wire.NewSet(
	auth.NewRegisterCommand,
	auth.NewLoginCommand,
	auth.NewVerifyOTPCommand,
	auth.NewSetPasswordCommand,
	auth.NewLogoutCommand,
	auth.NewLogoutAllCommand,
	auth.NewRefreshTokenCommand,
	usercommand.NewUpdateProfileCommand,
)

// Application query handlers
var queryHandlerSet = wire.NewSet(
	userquery.NewGetCurrentUserQuery,
	ticketquery.NewGetTicketItemQuery,
	ticketquery.NewGetTicketItemDetailQuery,
)

// Interface layer (controllers, middleware, router)
var interfaceSet = wire.NewSet(
	controller.NewAuthController,
	controller.NewUserController,
	controller.NewTicketController,
	middleware.NewAuthMiddleware,
	router.NewRouter,
)

// Application bus
var busSet = wire.NewSet(
	provideBus,
)

// DDDSet combines all DDD wire sets
var DDDSet = wire.NewSet(
	infrastructureSet,
	domainServiceSet,
	commandHandlerSet,
	queryHandlerSet,
	interfaceSet,
	busSet,
)

// provideTokenManager creates a JWTTokenManager
func provideTokenManager(config DDDConfig, redisClient *redis.Client) *security.JWTTokenManager {
	return security.NewJWTTokenManager(config.JWTSecret, config.JWTRefreshSecret, redisClient)
}

// provideBus creates the command/query bus with middleware chain: Logging → Transaction
func provideBus(uow shared.UnitOfWork, log *logger.LoggerZap) *application.Bus {
	return application.NewBus(
		appmiddleware.LoggingMiddleware(log.Logger),
		appmiddleware.TransactionMiddleware(uow),
	)
}

// provideLocalCache creates a local Ristretto cache for ticket items
func provideLocalCache() *ristretto.Cache[string, any] {
	cache, err := ristretto.NewCache(&ristretto.Config[string, any]{
		NumCounters: 1e5,     // 100K counters for 10K items
		MaxCost:     1 << 26, // 64MB max cache size
		BufferItems: 64,      // 64 buffer items for write coalescing
	})
	if err != nil {
		panic("failed to create local cache: " + err.Error())
	}
	return cache
}

// InitDDDContainer initializes all DDD components
func InitDDDContainer(
	db *database.Queries,
	sqlDB *sql.DB,
	redisClient *redis.Client,
	kafkaWriter *kafka.Writer,
	engine *gin.Engine,
	config DDDConfig,
	log *logger.LoggerZap,
) (*DDDContainer, error) {
	wire.Build(
		DDDSet,
		wire.Struct(new(DDDContainer), "*"),
	)
	return nil, nil
}
