---
name: project-architecture
description: Understand the go-base project architecture, directory structure, technology stack, and conventions. Use when navigating the codebase, understanding how components connect, or when needing context about the project before making changes.
metadata:
  author: go-base-team
  version: "1.0"
---

# go-base Project Architecture

## Overview

A production-ready Go API following **Domain-Driven Design (DDD)** with **CQRS** pattern. Module: `github.com/gunk2/go-base`, Go 1.25.5.

## Directory Structure

```
cmd/
  server/main.go          # Main HTTP server entry point (port 8002)
  grpcserver/             # gRPC server entry point
  cli/                    # CLI utilities
config/
  local.yaml              # Local dev configuration
  production.yaml         # Production configuration
internal/
  domain/                 # Domain layer (pure business logic)
    auth/                 # Auth aggregate (Verification, Session, OTP)
    user/                 # User aggregate (User entity, Email, Password VOs)
    ticket/               # Ticket aggregate (TicketItem, Stock, Price VOs)
    shared/               # Shared domain: errors, events, AggregateRoot
  application/            # Application layer (CQRS handlers)
    command/              # Write operations (auth/, user/)
    query/                # Read operations (ticket/, user/)
    dto/                  # Request/Response DTOs
  infrastructure/         # Infrastructure layer
    persistence/postgres/ # PostgreSQL repository implementations
    persistence/redis/    # Redis stores (OTP)
    cache/                # Multi-layer cache (Ristretto + Redis + SWR)
    security/             # JWT, password hashing
    messaging/            # Kafka event publisher
    outbox/               # Transactional outbox pattern
    resilience/           # Circuit breaker
    tracing/              # OpenTelemetry middleware
  interfaces/             # Interface layer
    http/controller/      # HTTP handlers (Gin)
    http/middleware/       # Auth, rate limit, CORS middleware
    http/router/          # Route registration
    grpc/                 # gRPC handlers
  initilalize/            # Bootstrap & initialization
  wire/                   # Google Wire DI
  database/               # sqlc generated code
  utils/                  # Utility functions
  const/                  # Constants
pkg/                      # Shared packages (importable)
  response/               # HTTP response helpers
  settings/               # Config structs
  validator/              # Request validation
  logger/                 # Zap logger wrapper
  auth/                   # Auth utilities
sql/
  schema/                 # Goose database migrations
  queries/                # sqlc query definitions
```

## Technology Stack

| Category | Technology |
|----------|-----------|
| HTTP Framework | Gin |
| Database | PostgreSQL (sqlc + GORM) |
| Cache | Ristretto (local) + Redis (distributed) |
| Messaging | Kafka (Sarama) |
| Auth | JWT (golang-jwt/v5) + bcrypt |
| DI | Google Wire |
| Config | Viper (YAML) |
| Logging | Zap + Lumberjack |
| Metrics | Prometheus |
| Tracing | OpenTelemetry |
| API Docs | Swagger (swag) |
| Migrations | Goose |
| Validation | go-playground/validator |
| Resilience | gobreaker (circuit breaker) |
| Rate Limit | ulule/limiter |

## API Endpoints

**Public:**
- `POST /api/v1/auth/register` - Register user
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/verify-otp` - Verify OTP
- `POST /api/v1/auth/set-password` - Set password
- `GET /api/v1/tickets/:id` - Get ticket

**Protected (Bearer token):**
- `POST /api/v1/auth/logout` - Logout
- `GET /api/v1/user/profile` - Get profile
- `PUT /api/v1/user/profile` - Update profile

**System:**
- `GET /ping` - Health check
- `GET /metrics` - Prometheus metrics
- `GET /swagger/*` - API docs

## Key Make Commands

```bash
make dev          # Run with hot reload (Air)
make build        # Build optimized binary
make generate     # Run sqlgen + wire + swag
make sqlgen       # Generate sqlc code
make wire         # Generate Wire DI
make swag         # Generate Swagger docs
make goose-up     # Run DB migrations
make goose-down   # Rollback last migration
make test         # Run tests
make docker_up    # Start Docker services
```

## Initialization Flow

`cmd/server/main.go` -> `initilalize.Run()`:
1. LoadConfig (Viper/YAML)
2. InitLogger (Zap)
3. validator.Init
4. InitPostgressSql (PostgreSQL)
5. InitPostgressSqlC (sqlc queries)
6. InitRedisSentinel
7. InitJWT
8. InitRateLimiter
9. InitKafka
10. InitRouter (Wire DI -> Router.Setup())

## Layer Dependencies (Dependency Rule)

```
Interfaces -> Application -> Domain <- Infrastructure
```

- Domain has ZERO external dependencies (pure Go)
- Infrastructure implements domain interfaces
- Application orchestrates domain services
- Interfaces handle HTTP/gRPC concerns only

## Naming Conventions

- Entities: `User`, `TicketItem`, `Verification`
- Value Objects: `Email`, `Password`, `ProductID`, `Price`
- Domain Services: `auth.Service`, `user.Service`
- Repositories: `user.Repository` (interface), `postgres.UserRepository` (impl)
- Query Handlers: `GetCurrentUserQuery`, `GetTicketItemQuery`
- Command Handlers: `RegisterCommand`, `LoginCommand`
- Controllers: `AuthController`, `UserController`
- DTOs: `LoginRequest`, `UserResponse`
