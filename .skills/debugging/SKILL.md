---
name: debugging
description: Debug and troubleshoot common issues in go-base project. Use when encountering build errors, Wire DI failures, sqlc issues, migration problems, runtime errors, or cache/Kafka connection issues.
metadata:
  author: go-base-team
  version: "1.0"
---

# Debugging & Troubleshooting

## Wire DI Issues

### "no provider found for type"
- Missing provider in Wire sets in `internal/wire/ddd_wire.go`
- Check that the constructor is added to the correct set (infrastructure, domain, command, query, interface)
- Ensure interface bindings exist: `wire.Bind(new(Interface), new(*Implementation))`
- Run `make wire` to regenerate

### "multiple bindings for type"
- Duplicate provider in Wire sets
- Check all sets for the conflicting type

### Wire generation fails
```bash
# Clean and regenerate
rm internal/wire/wire_gen.go
make wire
```

## sqlc Issues

### Generated code doesn't match
```bash
# Regenerate after changing sql/queries/*.sql
make sqlgen
```

### Query parameter mismatch
- Check column types in migration match query parameters
- Use `:one` for single row, `:many` for multiple, `:exec` for no return

## Build Errors

### "undefined: ..." after adding new code
1. Check import paths use `github.com/gunk2/go-base/...`
2. Ensure all new packages are properly imported
3. Run `go mod tidy`
4. Regenerate: `make generate`

### Circular import
- Domain layer must NOT import from infrastructure or application
- Use interfaces in domain, implementations in infrastructure
- DTOs belong in application layer, not domain

## Runtime Errors

### Database connection failed
- Check `config/local.yaml` postgres section
- Verify PostgreSQL is running: `docker ps`
- Default port: 5434 (not standard 5432)

### Redis connection failed
- Check `config/local.yaml` redis section
- Default: `localhost:6379`
- Start Redis: `docker compose -f environment/docker-compose-dev.yaml up redis`

### Kafka connection failed
- Check `config/local.yaml` kafka section
- Default broker: `localhost:9093`
- Start Kafka: `docker compose -f environment/docker-compose-dev.yaml up kafka`

### JWT token errors
- Check `jwt.secret_key` in config
- Verify token format: `Authorization: Bearer <token>`
- Access token expires in 15 minutes (configurable)

## Migration Issues

### Run migrations
```bash
make goose-up       # Apply all pending
make goose-down     # Rollback last one
make goose-status   # Check current state
```

### Create new migration
```bash
make goose-create name=add_products_table
```

## Cache Issues

### Stale data after update
- Check if cache invalidation is triggered
- Redis pub/sub propagates invalidation across instances
- Local Ristretto cache has shorter TTL than Redis

### Cache stampede
- The project uses distributed locks (redislock) and singleflight
- Check `internal/infrastructure/cache/` for implementation

## Testing

```bash
make test            # Run all tests
make test-coverage   # Run with coverage report
go test ./internal/domain/...  # Test domain layer only
```

## Useful Debug Commands

```bash
# Check running services
docker compose -f environment/docker-compose-dev.yaml ps

# View application logs
tail -f storages/log/dev.001.log

# Check API health
curl http://localhost:8002/ping

# View Swagger docs
open http://localhost:8002/swagger/index.html

# Prometheus metrics
curl http://localhost:8002/metrics

# Kafka UI
open http://localhost:8080

# Grafana dashboards
open http://localhost:3002
```
