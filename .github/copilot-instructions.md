# Go-Base Project — Copilot Instructions

## Architecture
This project uses **DDD (Domain-Driven Design)** with **CQRS** in Go (Gin framework).
Module: `github.com/gunk2/go-base`

## Skills
Detailed guides are available in `.skills/` directory. Read them before making changes:

**Core:**
- `.skills/create-api/SKILL.md` — How to create new API endpoints (DDD/CQRS flow)
- `.skills/project-architecture/SKILL.md` — Project structure and conventions
- `.skills/naming-conventions/SKILL.md` — Naming rules for types, files, tables, routes, Wire

**Domain & Data:**
- `.skills/domain-modeling/SKILL.md` — Entities, value objects, aggregates, services, events
- `.skills/database/SKILL.md` — Goose migrations, sqlc queries, repository implementation
- `.skills/error-handling/SKILL.md` — Domain errors, HTTP mapping, business error codes

**Advanced:**
- `.skills/caching/SKILL.md` — Multi-layer caching (Ristretto + Redis), SWR, singleflight
- `.skills/testing/SKILL.md` — Unit tests, table-driven tests, domain testing patterns
- `.skills/debugging/SKILL.md` — Troubleshooting build, Wire, sqlc, runtime issues

## Layer Structure
```
internal/domain/          → Entities, Value Objects, Repository interfaces, Services
internal/infrastructure/  → PostgreSQL repos, Redis, Cache, Kafka, JWT
internal/application/     → Command handlers (write), Query handlers (read), DTOs
internal/interfaces/      → HTTP controllers, middleware, router, gRPC
internal/wire/            → Google Wire dependency injection
```

## Conventions
- Domain layer has NO external dependencies
- Value Objects: `NewXxx() (Xxx, error)` with private fields + getters
- Entities: private fields + getters + `Reconstitute()` for DB loading
- Repository: interface in domain package, implementation in `persistence/postgres/`
- Query handlers: `internal/application/query/{aggregate}/`
- Command handlers: `internal/application/command/{aggregate}/`
- DTOs: `internal/application/dto/` with `binding` tags for validation
- Controllers: `internal/interfaces/http/controller/` with Swagger annotations
- Routes: registered in `internal/interfaces/http/router/router.go`
- DI: Google Wire sets in `internal/wire/ddd_wire.go`
- SQL: sqlc queries in `sql/queries/`, generated to `internal/database/`
- Errors: defined in `internal/domain/shared/errors.go`
- Response: use `pkg/response.SuccessResponse()` / `ErrorResponse()`

## File Creation Order for New APIs
1. Domain (entity, value objects, repository interface, service)
2. Infrastructure (SQL queries → `make sqlgen` → repository impl)
3. Application (DTOs, query/command handler)
4. Interface (controller, router registration)
5. Wire (`make wire`)
6. Verify: `make generate && go build ./...`
