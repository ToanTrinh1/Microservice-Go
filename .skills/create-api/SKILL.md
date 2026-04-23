---
name: create-api
description: Create new REST API endpoints following DDD/CQRS architecture in go-base. Use when adding new API routes, controllers, domain entities, repositories, or query/command handlers. Covers the full flow from domain layer to router registration with Wire DI.
metadata:
  author: go-base-team
  version: "1.0"
compatibility: Requires Go 1.25+, sqlc, Wire, and make
allowed-tools: Bash(make:*) Bash(go:*) Read Write Edit Glob Grep
---

# Create API Endpoint (DDD/CQRS)

## Architecture Flow

```
Router -> Controller -> Query/Command Handler -> Domain Service -> Repository Interface -> PostgreSQL (Implementation)
```

## File Creation Order

Always create files in this order to maintain dependency direction:

1. **Domain Layer** (pure business logic, no external dependencies)
2. **Infrastructure Layer** (implements domain interfaces)
3. **Application Layer** (orchestrates domain via CQRS)
4. **Interface Layer** (HTTP controllers + routes)
5. **Wire DI** (dependency injection wiring)

## Step 1: Domain Layer

### 1.1 Create domain directory

```bash
mkdir -p internal/domain/{aggregate_name}
```

### 1.2 Value Objects (`internal/domain/{aggregate}/value_objects.go`)

- Immutable types with validation in constructors
- Use `NewXxx()` factory functions that return `(Type, error)`
- Expose values via getter methods only
- Module: `github.com/gunk2/go-base/internal/domain/{aggregate}`

### 1.3 Entity (`internal/domain/{aggregate}/entity.go`)

- Aggregate root with private fields + getter methods
- `NewXxx()` constructor for creation (validates business rules)
- `Reconstitute()` function for loading from DB (no validation)
- Business methods that enforce invariants
- Embed `shared.AggregateRoot` if using domain events

### 1.4 Repository Interface (`internal/domain/{aggregate}/repository.go`)

- Define interface in domain package (Dependency Inversion)
- Methods: `FindByID`, `FindAll`, `Save`, `Update`, `Delete`
- Use domain value objects as parameters (not primitives)

### 1.5 Domain Service (`internal/domain/{aggregate}/service.go`)

- Takes repository interface as dependency
- Orchestrates business logic across entities
- Returns domain errors from `domain/shared`

## Step 2: Infrastructure Layer

### 2.1 SQL Queries (`sql/queries/{aggregate}.sql`)

Use sqlc format:

```sql
-- name: GetXxxByID :one
SELECT ... FROM table WHERE id = $1;

-- name: CreateXxx :one
INSERT INTO table (...) VALUES (...) RETURNING id;
```

### 2.2 Run sqlc

```bash
make sqlgen
```

### 2.3 Repository Implementation (`internal/infrastructure/persistence/postgres/{aggregate}_repository.go`)

- Implement domain repository interface
- Use `database.Queries` (sqlc generated) for DB access
- Convert between DB rows and domain entities using `Reconstitute()`
- Add interface compliance check: `var _ domain.Repository = (*XxxRepository)(nil)`

## Step 3: Application Layer

### 3.1 DTO (`internal/application/dto/{aggregate}_dto.go`)

- Request DTOs with `binding` tags for validation
- Response DTOs with `json` tags
- Keep flat, no domain types

### 3.2 Query Handler (`internal/application/query/{aggregate}/get_{aggregate}.go`)

For read operations:

```go
type GetXxxQuery struct {
    service *domain.Service
}

func NewGetXxxQuery(service *domain.Service) *GetXxxQuery { ... }
func (q *GetXxxQuery) Execute(ctx context.Context, id int64) (*dto.XxxResponse, error) { ... }
```

### 3.3 Command Handler (`internal/application/command/{aggregate}/create_{aggregate}.go`)

For write operations:

```go
type CreateXxxCommand struct {
    service *domain.Service
}

func NewCreateXxxCommand(service *domain.Service) *CreateXxxCommand { ... }
func (c *CreateXxxCommand) Execute(ctx context.Context, req dto.CreateXxxRequest) (*dto.XxxResponse, error) { ... }
```

## Step 4: Interface Layer

### 4.1 Controller (`internal/interfaces/http/controller/{aggregate}_controller.go`)

- Inject query/command handlers
- Parse request params and body
- Map domain errors to HTTP status codes using `shared.ErrXxx`
- Use `response.SuccessResponse()` and `response.ErrorResponse()`
- Add Swagger annotations (`@Summary`, `@Tags`, `@Router`, etc.)

### 4.2 Router (`internal/interfaces/http/router/router.go`)

- Add controller to `Router` struct
- Add to `NewRouter()` constructor
- Register routes in `Setup()` method
- Use route groups: `api.Group("/{aggregate}")`
- Protected routes use `r.authMiddleware.AuthRequired()`

## Step 5: Wire DI

### 5.1 Update `internal/wire/ddd_wire.go`

Add to the appropriate Wire sets:

```go
// infrastructureSet
postgres.NewXxxRepository,
wire.Bind(new(domain.Repository), new(*postgres.XxxRepository)),

// domainServiceSet
domain.NewService,

// queryHandlerSet or commandHandlerSet
query.NewGetXxxQuery,

// interfaceSet
controller.NewXxxController,
```

### 5.2 Regenerate Wire

```bash
make wire
```

## Step 6: Build & Verify

```bash
make generate   # sqlc + wire + swagger
go build ./...  # Verify compilation
make dev        # Run with hot reload
```

## Key Conventions

| Pattern | Convention |
|---------|-----------|
| Module path | `github.com/gunk2/go-base` |
| Value Object | `NewXxx() (Xxx, error)` with private fields |
| Entity | Private fields + getters + `Reconstitute()` |
| Repository | Interface in domain, impl in `persistence/postgres/` |
| Query | `internal/application/query/{aggregate}/` |
| Command | `internal/application/command/{aggregate}/` |
| Controller | `internal/interfaces/http/controller/` |
| Error handling | Use `domain/shared` errors, map in controller |
| Response | `pkg/response.SuccessResponse()` / `ErrorResponse()` |
| DI | Google Wire with set-based organization |
| DB queries | sqlc in `sql/queries/`, generated to `internal/database/` |

## With Caching (Optional)

For read-heavy endpoints, add multi-layer caching:

1. Define `CacheRepository` interface in domain
2. Implement with Ristretto (local) + Redis (distributed) in infrastructure
3. Integrate in domain service with SWR pattern
4. Wire up cache dependencies

See `internal/domain/ticket/` and `internal/infrastructure/cache/` for reference implementation.

## Reference Files

- [CREATE_API.md](../../docs/CREATE_API.md) - Detailed step-by-step guide with full code examples
- [Makefile](../../Makefile) - Available make commands
- [sqlc.yaml](../../sqlc.yaml) - sqlc configuration
