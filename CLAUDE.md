# Go-Base Project

## Architecture
This project follows **DDD (Domain-Driven Design)** with **CQRS** pattern in Go.
Module: `github.com/gunk2/go-base` | Go 1.25.5 | Framework: Gin

## Agent Skills
When working on this project, load the relevant skill from `.skills/` directory:

### Core Skills
- **`.skills/create-api/SKILL.md`** — Read BEFORE creating any new API endpoint. Full DDD/CQRS flow: Domain → Infrastructure → Application → Interface → Wire DI.
- **`.skills/project-architecture/SKILL.md`** — Project structure, tech stack, directory layout, and conventions.
- **`.skills/naming-conventions/SKILL.md`** — Naming rules for types, functions, files, tables, routes, and Wire sets. Read when creating anything new.

### Domain & Data Skills
- **`.skills/domain-modeling/SKILL.md`** — How to create entities, value objects, aggregate roots, services, and domain events.
- **`.skills/database/SKILL.md`** — Goose migrations, sqlc queries, repository implementation, SQL NULL handling.
- **`.skills/error-handling/SKILL.md`** — Domain errors, HTTP error mapping, business error codes, response format.

### Advanced Skills
- **`.skills/caching/SKILL.md`** — Multi-layer caching (Ristretto + Redis), SWR, singleflight, stampede prevention.
- **`.skills/testing/SKILL.md`** — Unit tests, table-driven tests, domain testing patterns, test helpers.
- **`.skills/debugging/SKILL.md`** — Troubleshooting build errors, Wire DI issues, sqlc problems, runtime failures.

## Key Rules
- Follow DDD layer dependency: `Interfaces → Application → Domain ← Infrastructure`
- Domain layer has ZERO external dependencies
- Use Value Objects for domain primitives (Email, Password, ProductID...)
- Use `Reconstitute()` for loading entities from DB (no validation)
- Use `NewXxx()` constructors for creating new entities (with validation)
- Repository interfaces live in domain, implementations in `infrastructure/persistence/postgres/`
- All DI wiring goes through Google Wire in `internal/wire/ddd_wire.go`
- SQL queries use sqlc format in `sql/queries/`
- Run `make generate` after changes to SQL, Wire, or Swagger annotations

## Commands
- `make dev` — Run with hot reload
- `make generate` — Regenerate sqlc + Wire + Swagger
- `make test` — Run tests
- `make goose-up` — Apply DB migrations
- `make build` — Build optimized binary
