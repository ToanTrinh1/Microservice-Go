# Go Base API - DDD Architecture

A production-ready Go REST API boilerplate following **Domain-Driven Design (DDD)** with **CQRS** pattern. Built with Gin, Wire DI, PostgreSQL, Redis, Kafka, and advanced multi-layer caching.

## Architecture Overview

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                              INTERFACES LAYER                                │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────┐  ┌──────────────────────┐  │
│  │ Controllers │  │  Middleware   │  │  Router  │  │  gRPC Server         │  │
│  │             │  │ - Auth       │  │          │  │  - Interceptors      │  │
│  │             │  │ - RateLimit  │  │          │  │  - Health Check      │  │
│  │             │  │ - Correlation│  │          │  │                      │  │
│  └──────┬──────┘  └──────────────┘  └──────────┘  └──────────────────────┘  │
└─────────┼────────────────────────────────────────────────────────────────────┘
          │
┌─────────▼────────────────────────────────────────────────────────────────────┐
│                            APPLICATION LAYER                                  │
│  ┌───────────────────┐  ┌──────────────────┐  ┌────────────────────────────┐ │
│  │  Command Handlers │  │  Query Handlers  │  │   Bus + Middleware         │ │
│  │  (Write Ops)      │  │  (Read Ops)      │  │  - LoggingMiddleware       │ │
│  │  - Register       │  │  - GetTicketItem │  │  - TransactionMiddleware   │ │
│  │  - Login          │  │  - GetCurrentUser│  │                            │ │
│  │  - SetPassword    │  │  - GetTicketDetail│ │                            │ │
│  │  - UpdateProfile  │  │                  │  │                            │ │
│  └────────┬──────────┘  └────────┬─────────┘  └────────────────────────────┘ │
└───────────┼──────────────────────┼───────────────────────────────────────────┘
            │                      │
┌───────────▼──────────────────────▼───────────────────────────────────────────┐
│                              DOMAIN LAYER                                     │
│  ┌────────────────┐  ┌────────────────┐  ┌─────────────────────────────────┐ │
│  │   Entities     │  │ Value Objects  │  │     Domain Services             │ │
│  │  - User        │  │ - Email        │  │  - user.Service                 │ │
│  │  - Verification│  │ - Password     │  │  - auth.Service                 │ │
│  │  - TicketItem  │  │ - Stock, Price │  │  - ticket.Service               │ │
│  └────────────────┘  └────────────────┘  └─────────────────────────────────┘ │
│                                                                               │
│  ┌────────────────────────────┐  ┌──────────────────────────────────────────┐│
│  │  Repository Interfaces     │  │  Shared Kernel                           ││
│  │  - WriteRepository         │  │  - AggregateRoot + DomainEvents          ││
│  │  - ReadRepository          │  │  - UnitOfWork interface                  ││
│  │  - CacheRepository         │  │  - EventPublisher interface              ││
│  └────────────────────────────┘  └──────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────────────────┘
                                       │
┌──────────────────────────────────────▼───────────────────────────────────────┐
│                          INFRASTRUCTURE LAYER                                 │
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────────────────────┐  │
│  │   Persistence    │  │      Cache       │  │        Security            │  │
│  │  - PostgreSQL    │  │  - Ristretto     │  │  - JWT (dual secret)       │  │
│  │  - Redis Store   │  │  - Redis Cache   │  │  - Password Hasher         │  │
│  │  - sqlc Queries  │  │  - SWR Pattern   │  │  - Hash Service            │  │
│  │  - UnitOfWork    │  │                  │  │                            │  │
│  └──────────────────┘  └──────────────────┘  └────────────────────────────┘  │
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────────────────────┐  │
│  │  Outbox Pattern  │  │    Messaging     │  │      Resilience            │  │
│  │  - Transactional │  │  - Kafka Writer  │  │  - Circuit Breaker         │  │
│  │  - Processor     │  │  - Event Bus     │  │  - Retry w/ Backoff        │  │
│  │  - Kafka Publish │  │                  │  │                            │  │
│  └──────────────────┘  └──────────────────┘  └────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

## Key Features

### DDD + CQRS Architecture
- **Domain Layer**: Pure business logic with entities, value objects, aggregate roots, and domain events — zero external dependencies
- **Application Layer**: Command/Query handlers with Bus middleware (Logging, Transaction)
- **Infrastructure Layer**: Database, cache, outbox, security, and resilience implementations
- **Interfaces Layer**: HTTP controllers, gRPC server, middleware (Auth, RateLimit, CORS, Correlation ID)

### Transactional Outbox Pattern
```
Command → UnitOfWork (Begin TX)
  ├── Repository.Save(aggregate)          ── same transaction
  └── TransactionalOutbox.PublishAll()     ── same transaction
       └── OutboxProcessor (async) → Kafka
```
Domain events are saved atomically with business data, then published to Kafka asynchronously by the OutboxProcessor. Guarantees at-least-once delivery without dual-write problems.

### CQRS Repository Separation
```go
type WriteRepository interface {
    Save(ctx context.Context, entity *Entity) error
    Delete(ctx context.Context, id EntityID) error
}

type ReadRepository interface {
    FindByID(ctx context.Context, id EntityID) (*Entity, error)
    Exists(ctx context.Context, key Key) (bool, error)
}

type Repository interface {
    WriteRepository
    ReadRepository
}
```

### Advanced Multi-Layer Caching
```
Request → Local Cache (Ristretto) → Redis Cache → Database
              ↓                         ↓
         ~100ns latency           ~1-5ms latency
```

| Feature | Description |
|---------|-------------|
| **3-Layer Cache** | Local (Ristretto) → Redis → PostgreSQL |
| **Singleflight** | Prevents duplicate in-flight requests |
| **Distributed Lock** | Redis lock prevents cache stampede across instances |
| **SWR** | Stale-While-Revalidate serves stale data while refreshing |
| **Negative Cache** | Caches "not found" to prevent DB hammering |
| **TTL Jitter** | Randomizes expiry to prevent thundering herd |
| **Pre-encoded JSON** | Stores serialized response for zero-marshal hot path |
| **Pub/Sub Invalidation** | Cross-instance cache invalidation |

### Authentication & Security
- JWT access/refresh tokens with separate secrets
- Unverified claims parsing for token type detection (prevents secret confusion)
- TTL-based in-memory revocation with periodic cleanup
- Redis-backed token blacklist
- Password hashing with bcrypt
- Auth middleware stores raw token in context for downstream use

### UnitOfWork & Transaction Management
- `shared.UnitOfWork` interface in domain layer
- `PostgresUnitOfWork` stores `*sql.Tx` in context
- All repositories automatically participate in transactions via `queriesFromContext(ctx)`
- `TransactionMiddleware` wraps Bus commands in Begin → Execute → Commit/Rollback

### Resilience
- **Circuit Breaker** (sony/gobreaker): configurable per-service with injectable logger
- **Retry with Exponential Backoff**: context-aware, generic `RetryWithResult[T]`
- **CircuitBreakerManager**: manages multiple breakers with double-check locking

### Database & Migrations
- PostgreSQL with connection pooling
- Type-safe queries with sqlc
- Database migrations with Goose
- Atomic upsert (`INSERT ... ON CONFLICT`) for race-condition-free saves
- DB sequence for ID generation (no timestamp-based IDs)
- JOIN queries to eliminate N+1 problems

### Developer Experience
- Wire for compile-time dependency injection
- Swagger/OpenAPI documentation
- Hot reload with Air
- Prometheus metrics endpoint
- Structured logging with Zap
- Correlation ID propagation via `X-Correlation-ID` header

## Project Structure

```
go-base/
├── cmd/
│   ├── server/                        # HTTP server entry point
│   └── grpcserver/                    # gRPC server entry point
│
├── config/
│   └── local.yaml                     # Configuration (loaded by Viper)
│
├── internal/
│   ├── application/                   # Application layer (CQRS)
│   │   ├── bus.go                     # Command/Query Bus with middleware
│   │   ├── middleware/                # Application middleware
│   │   │   ├── transaction.go         # UnitOfWork transaction wrapping
│   │   │   └── logging.go            # Command logging with duration
│   │   ├── command/                   # Write operations
│   │   │   ├── auth/                  # Register, Login, VerifyOTP, SetPassword, Logout
│   │   │   └── user/                  # UpdateProfile
│   │   ├── query/                     # Read operations
│   │   │   ├── ticket/                # GetTicketItem, GetTicketItemDetail
│   │   │   └── user/                  # GetCurrentUser
│   │   └── dto/                       # Data Transfer Objects
│   │
│   ├── domain/                        # Domain layer (Business Logic)
│   │   ├── auth/                      # Auth aggregate
│   │   │   ├── entity.go             # Verification entity
│   │   │   ├── value_objects.go      # VerificationKey, OTP, etc.
│   │   │   ├── service.go            # Auth domain service
│   │   │   ├── repository.go         # Repository interfaces
│   │   │   ├── errors.go             # Auth-specific domain errors
│   │   │   └── events.go             # Auth domain events
│   │   ├── ticket/                    # Ticket aggregate
│   │   │   ├── entity.go             # TicketItem entity with domain events
│   │   │   ├── value_objects.go      # TicketID, Stock, Price, SalePeriod
│   │   │   ├── service.go            # Ticket domain service
│   │   │   ├── repository.go         # WriteRepository + ReadRepository
│   │   │   ├── errors.go             # Ticket-specific domain errors
│   │   │   └── events.go             # Ticket domain events
│   │   ├── user/                      # User aggregate
│   │   │   ├── entity.go             # User entity
│   │   │   ├── value_objects.go      # Email, Password, Nickname, Avatar
│   │   │   ├── service.go            # User domain service
│   │   │   ├── repository.go         # WriteRepository + ReadRepository
│   │   │   └── errors.go             # User-specific domain errors
│   │   └── shared/                    # Shared domain kernel
│   │       ├── events.go             # AggregateRoot, DomainEvent, EventPublisher
│   │       ├── entity.go             # Timestamps, base types
│   │       ├── errors.go             # Shared errors (ErrInvalidArgument, etc.)
│   │       └── unit_of_work.go       # UnitOfWork interface
│   │
│   ├── infrastructure/                # Infrastructure layer
│   │   ├── cache/                     # Multi-layer caching
│   │   │   └── ticket_cache.go       # Ristretto + Redis + SWR
│   │   ├── persistence/
│   │   │   ├── postgres/             # PostgreSQL implementations
│   │   │   │   ├── user_repository.go        # Atomic upsert, JOIN queries
│   │   │   │   ├── verification_repository.go
│   │   │   │   ├── ticket_repository.go
│   │   │   │   └── unit_of_work.go           # UoW with tx-in-context
│   │   │   └── redis/                # Redis stores (OTP, etc.)
│   │   ├── security/
│   │   │   ├── token_manager.go      # JWT with dual secrets + TTL cleanup
│   │   │   ├── password_hasher.go
│   │   │   └── hash_service.go
│   │   ├── outbox/                    # Transactional Outbox pattern
│   │   │   ├── outbox.go             # TransactionalOutbox (EventPublisher)
│   │   │   ├── postgres_repository.go # Outbox table persistence
│   │   │   └── kafka_publisher.go    # OutboxProcessor → Kafka
│   │   ├── messaging/                 # Event bus implementations
│   │   │   ├── kafka_event_bus.go    # Kafka + InMemory event bus
│   │   │   └── noop_publisher.go     # No-op for testing
│   │   └── resilience/               # Circuit breaker + retry
│   │       └── circuit_breaker.go
│   │
│   ├── interfaces/                    # Interface layer
│   │   ├── http/
│   │   │   ├── controller/           # Auth, User, Ticket controllers
│   │   │   ├── middleware/           # Auth, RateLimit, CORS, CorrelationID
│   │   │   └── router/              # Route definitions
│   │   └── grpc/
│   │       ├── server.go             # gRPC server with injected logger
│   │       └── interceptors.go       # Logging, Recovery, Auth interceptors
│   │
│   ├── initialize/                    # Bootstrap & initialization
│   │   ├── run.go                    # App startup (no global state)
│   │   ├── router.go                 # DDD container init via Wire
│   │   └── ...                       # Config, DB, Redis, JWT, Kafka init
│   │
│   ├── wire/                          # Dependency injection
│   │   ├── ddd_wire.go               # Wire provider sets
│   │   └── wire_gen.go               # Generated injectors
│   │
│   └── database/                      # sqlc generated code
│
├── pkg/                               # Shared packages
│   ├── response/                      # HTTP response helpers + error mapping
│   ├── settings/                      # Config structs (JWT, DB, Redis, etc.)
│   ├── logger/                        # Zap logger wrapper
│   └── validator/                     # Request validation
│
├── sql/
│   ├── schema/                        # Goose migrations
│   └── queries/                       # sqlc query definitions
│
└── environment/                       # Docker compose for dev stack
    └── docker-compose-dev.yaml        # PostgreSQL, Redis, Kafka, Prometheus
```

## Prerequisites

- **Go** 1.21+
- **PostgreSQL** 14+
- **Redis** 6+
- **Kafka** (optional, for event publishing)

## Quick Start

### 1. Clone & Install Dependencies
```bash
git clone <repo-url>
cd go-base
go mod download
```

### 2. Configure
Edit `config/local.yaml`:
```yaml
server:
  mode: dev
  port: 8002

postgressql:
  host: localhost
  port: 5434
  username: postgres
  password: your_password
  database: go-base

redis:
  host: localhost
  port: 6379

jwt:
  secret_key: your-access-secret
  refresh_secret_key: your-refresh-secret
  access_token_expiry: 15    # minutes
  refresh_token_expiry: 7    # days
```

### 3. Database Setup
```bash
# Run migrations
make goose-up

# Generate sqlc code (if queries changed)
make sqlgen
```

### 4. Run
```bash
# Development with hot reload
make dev

# Or direct run
GO_ENV=local go run ./cmd/server

# gRPC server
GO_ENV=local go run ./cmd/grpcserver
```

### 5. Verify
- **Swagger UI**: http://localhost:8002/swagger/index.html
- **Health Check**: http://localhost:8002/health/live
- **Metrics**: http://localhost:8002/metrics

## API Endpoints

### Public Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login & get tokens |
| POST | `/api/v1/auth/verify-otp` | Verify OTP |
| POST | `/api/v1/auth/set-password` | Set password after OTP |
| GET | `/api/v1/tickets/:id` | Get ticket by ID |

### Protected Endpoints (Bearer Token)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/logout` | Logout (blacklist token) |
| GET | `/api/v1/user/profile` | Get current user profile |
| PUT | `/api/v1/user/profile` | Update user profile |

## Development Commands

```bash
# Code generation
make generate      # Run all generators (sqlc, wire, swag)
make sqlgen        # Generate sqlc code
make wire          # Generate Wire injectors
make swag          # Generate Swagger docs

# Database
make goose-up      # Run migrations
make goose-down    # Rollback migration
make goose-status  # Check migration status

# Run & Test
make dev           # Run with hot reload (Air)
make test          # Run tests
make build         # Build optimized binary
```

## Design Decisions

| Decision | Rationale |
|----------|-----------|
| **Per-aggregate errors** | Each aggregate (user, auth, ticket) owns its domain errors. Shared kernel only has generic errors. |
| **Reconstitute pattern** | `Reconstitute()` loads entities from DB without re-validation. `NewXxx()` constructors validate on creation. |
| **Immutable value objects** | No setters. Use constructors like `NewVerificationKeyWithHash()` instead of `SetHash()`. |
| **Transactional Outbox** | Events saved in same DB transaction as business data, then published asynchronously. No dual-write. |
| **UoW via context** | Transaction stored in `context.Context`, repositories auto-detect via `queriesFromContext(ctx)`. |
| **DB sequence IDs** | `SELECT nextval(...)` instead of timestamp-based IDs for uniqueness guarantees. |
| **Dual JWT secrets** | Separate secrets for access and refresh tokens. Unverified claims parsed first to select correct secret. |
| **No global state** | All dependencies injected via Wire DI or constructor parameters. Zero `global.*` imports. |

## Tech Stack

| Component | Technology |
|-----------|------------|
| Web Framework | Gin |
| gRPC | google.golang.org/grpc |
| Database | PostgreSQL + sqlc |
| Cache | Redis + Ristretto |
| Message Broker | Kafka (segmentio/kafka-go) |
| DI | Wire (compile-time) |
| Auth | JWT (dual secret) |
| Observability | Zap + OpenTelemetry + Prometheus |
| Resilience | gobreaker (Circuit Breaker) |
| Docs | Swagger/OpenAPI |
| Config | Viper |
| Validation | go-playground/validator |

## License

MIT
