---
name: database
description: Database operations for go-base including Goose migrations, sqlc query generation, PostgreSQL repository implementation, and SQL NULL handling. Use when creating tables, writing migrations, defining sqlc queries, or implementing repository patterns.
metadata:
  author: go-base-team
  version: "1.0"
---

# Database Operations

## Stack

- **PostgreSQL** - Primary database (port 5434 locally)
- **Goose** - Schema migrations (`sql/schema/`)
- **sqlc** - Type-safe query generation (`sql/queries/` → `internal/database/`)
- **GORM** - Used for some operations alongside sqlc

## 1. Create Migration

```bash
make goose-create name=create_products_table
```

This creates: `sql/schema/{YYYYMMDDHHMMSS}_{NNNNNN}_{name}.sql`

### Migration Template

```sql
-- +goose Up
-- +goose StatementBegin

-- Create table
CREATE TABLE "pre_go_{module}_{entity}" (
    "id" BIGSERIAL PRIMARY KEY,
    "name" VARCHAR(255) NOT NULL,
    "description" TEXT,
    "status" SMALLINT DEFAULT 1,
    "created_at" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX "idx_{entity}_{field}" ON "pre_go_{module}_{entity}" ("{field}");

-- Unique constraints
ALTER TABLE "pre_go_{module}_{entity}"
    ADD CONSTRAINT "unique_{entity}_{field}" UNIQUE ("{field}");

-- Auto-update trigger for updated_at
CREATE OR REPLACE FUNCTION update_{entity}_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_{entity}_updated_at
    BEFORE UPDATE ON "pre_go_{module}_{entity}"
    FOR EACH ROW
    EXECUTE FUNCTION update_{entity}_updated_at();

COMMENT ON TABLE "pre_go_{module}_{entity}" IS '{module}_{entity}';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trigger_update_{entity}_updated_at ON "pre_go_{module}_{entity}";
DROP FUNCTION IF EXISTS update_{entity}_updated_at();
DROP TABLE IF EXISTS "pre_go_{module}_{entity}";
-- +goose StatementEnd
```

### Table Naming Convention

```
pre_go_{module}_{entity}
```

| Module | Table | Description |
|--------|-------|-------------|
| `acc` | `pre_go_acc_user_base` | User credentials |
| `acc` | `pre_go_acc_user_info` | User profile |
| `acc` | `pre_go_acc_user_verify` | OTP verification |
| `ticket` | `pre_go_ticket_item` | Ticket items |

### Column Conventions

- Primary key: `id` (BIGSERIAL) or `{entity}_id` (SERIAL)
- Timestamps: `created_at`, `updated_at` with `DEFAULT CURRENT_TIMESTAMP`
- Status fields: `SMALLINT` (0=inactive, 1=active, 2=pending...)
- Strings: `VARCHAR(n)` with explicit length
- Nullable: avoid unless necessary, use `NULL DEFAULT` syntax

### Migration Commands

```bash
make goose-up       # Apply all pending migrations
make goose-down     # Rollback last migration
make goose-reset    # Rollback all migrations
make goose-status   # Show migration status
```

## 2. Write sqlc Queries

Create file: `sql/queries/{NNNNNN}_{table_name}.sql`

### Query Annotations

| Annotation | Returns | Use Case |
|-----------|---------|----------|
| `:one` | Single row | Get by ID, Get by unique field |
| `:many` | Multiple rows | List, Search |
| `:exec` | Nothing | Update, Delete (no return needed) |
| `:execresult` | Result with affected rows | Update/Delete with confirmation |

### Query Patterns

```sql
-- name: GetProductByID :one
SELECT id, name, description, price, stock, status, created_at, updated_at
FROM pre_go_shop_product
WHERE id = $1 LIMIT 1;

-- name: GetProductsByStatus :many
SELECT id, name, description, price, stock, status, created_at, updated_at
FROM pre_go_shop_product
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateProduct :one
INSERT INTO pre_go_shop_product (name, description, price, stock, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: UpdateProduct :exec
UPDATE pre_go_shop_product
SET
    name = COALESCE(NULLIF(sqlc.arg(name)::text, ''), name),
    description = COALESCE(NULLIF(sqlc.arg(description)::text, ''), description),
    price = sqlc.arg(price),
    updated_at = NOW()
WHERE id = sqlc.arg(id);

-- name: DeleteProduct :exec
DELETE FROM pre_go_shop_product
WHERE id = $1;

-- name: CheckProductExists :one
SELECT COUNT(*) as count
FROM pre_go_shop_product
WHERE name = $1;

-- name: DecrementProductStock :one
UPDATE pre_go_shop_product
SET stock = stock - 1, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND stock > 0
RETURNING *;
```

### Named Parameters with `sqlc.arg()`

```sql
-- Use sqlc.arg() when parameter names differ from column names
UPDATE pre_go_acc_user_info
SET
    user_nickname = COALESCE(NULLIF(sqlc.arg(user_nickname)::text, ''), user_nickname),
    user_avatar = COALESCE(NULLIF(sqlc.arg(user_avatar)::text, ''), user_avatar),
    updated_at = NOW()
WHERE user_id = sqlc.arg(user_id);
```

### Generate Code

```bash
make sqlgen
```

Generated files go to `internal/database/` (configured in `sqlc.yaml`).

## 3. Repository Implementation

File: `internal/infrastructure/persistence/postgres/{entity}_repository.go`

```go
package postgres

import (
    "context"
    "database/sql"
    domain "github.com/gunk2/go-base/internal/domain/{aggregate}"
    "github.com/gunk2/go-base/internal/domain/shared"
    "github.com/gunk2/go-base/internal/database"
)

// Interface compliance check
var _ domain.Repository = (*ProductRepository)(nil)

type ProductRepository struct {
    queries *database.Queries
}

func NewProductRepository(queries *database.Queries) *ProductRepository {
    return &ProductRepository{queries: queries}
}

func (r *ProductRepository) FindByID(ctx context.Context, id domain.ProductID) (*domain.Product, error) {
    row, err := r.queries.GetProductByID(ctx, id.Int64())
    if err != nil {
        return nil, shared.ErrProductNotFound
    }
    return r.mapToDomain(row)
}

func (r *ProductRepository) Save(ctx context.Context, p *domain.Product) error {
    params := database.CreateProductParams{
        Name:        p.Name(),
        Description: toNullString(p.Description()),
        Price:       p.Price().Value(),
        Stock:       int32(p.Stock().Available()),
        Status:      int16(p.Status()),
    }
    _, err := r.queries.CreateProduct(ctx, params)
    return err
}

// Map DB row to domain entity using Reconstitute (no validation)
func (r *ProductRepository) mapToDomain(row database.PreGoShopProduct) (*domain.Product, error) {
    id, _ := domain.NewProductID(row.ID)
    price, _ := domain.NewPrice(row.Price)
    stock, _ := domain.NewStock(int(row.StockInitial), int(row.StockAvailable), true)

    return domain.Reconstitute(
        id,
        row.Name,
        fromNullString(row.Description),
        price,
        stock,
        domain.ProductStatus(row.Status),
        fromNullTime(row.CreatedAt),
        fromNullTime(row.UpdatedAt),
    ), nil
}
```

### SQL NULL Helpers

Every repository file uses these helpers:

```go
func toNullString(s string) sql.NullString {
    if s == "" {
        return sql.NullString{Valid: false}
    }
    return sql.NullString{String: s, Valid: true}
}

func fromNullString(s sql.NullString) string {
    if !s.Valid { return "" }
    return s.String
}

func toNullInt64(i int64) sql.NullInt64 {
    if i == 0 {
        return sql.NullInt64{Valid: false}
    }
    return sql.NullInt64{Int64: i, Valid: true}
}

func fromNullInt64(i sql.NullInt64) int64 {
    if !i.Valid { return 0 }
    return i.Int64
}

func fromNullTime(t sql.NullTime) time.Time {
    if !t.Valid { return time.Time{} }
    return t.Time
}
```

## sqlc Configuration

File: `sqlc.yaml`

```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "sql/queries"
    schema: "sql/schema"
    gen:
      go:
        package: "database"
        out: "internal/database"
```

## Workflow Summary

```
1. make goose-create name=xxx  → Create migration file
2. Edit sql/schema/xxx.sql     → Write DDL
3. make goose-up               → Apply migration
4. Edit sql/queries/xxx.sql    → Write sqlc queries
5. make sqlgen                 → Generate Go code
6. Implement repository        → internal/infrastructure/persistence/postgres/
7. Wire up in ddd_wire.go      → Add to infrastructureSet
8. make wire                   → Regenerate Wire
```
