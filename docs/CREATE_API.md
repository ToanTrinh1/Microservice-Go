# Hướng Dẫn Tạo API Mới (DDD/CQRS Architecture)

Tài liệu này hướng dẫn từng bước tạo API endpoint mới theo kiến trúc DDD/CQRS hiện tại của dự án.

## Mục Lục

1. [Tổng quan kiến trúc](#1-tổng-quan-kiến-trúc)
2. [Tạo Domain Mới (New Aggregate)](#2-tạo-domain-mới-new-aggregate)
3. [Ví dụ: Query API (Read)](#3-ví-dụ-query-api-read)
4. [Ví dụ: Command API (Write)](#4-ví-dụ-command-api-write)
5. [Wire Dependency Injection](#5-wire-dependency-injection)
6. [Error Handling](#6-error-handling)
7. [Checklist](#7-checklist)

---

## 1. Tổng Quan Kiến Trúc

### Flow tổng quan

```
                         ┌─────────────────────────────────────┐
                         │         Interface Layer              │
HTTP Request ──→ Router ──→ Controller ──→ Bus.Dispatch()      │
                         └───────────────────┬─────────────────┘
                                             │
                         ┌───────────────────▼─────────────────┐
                         │       Application Layer              │
                         │  Middleware Chain:                    │
                         │  Logging → Transaction(UoW)          │
                         │           ↓                          │
                         │  Command/Query Handler               │
                         │           ↓                          │
                         │  EventPublisher (Transactional Outbox)│
                         └───────────────────┬─────────────────┘
                                             │
                         ┌───────────────────▼─────────────────┐
                         │          Domain Layer                │
                         │  Service → Entity (AggregateRoot)    │
                         │           ↓                          │
                         │  Repository Interface (defined here) │
                         └───────────────────┬─────────────────┘
                                             │
                         ┌───────────────────▼─────────────────┐
                         │      Infrastructure Layer            │
                         │  PostgreSQL Repository (implements)  │
                         │  ← Transaction-aware via TxFromContext│
                         │  Outbox → Kafka (async events)       │
                         └─────────────────────────────────────┘
```

### Layer dependency rule

```
Interfaces → Application → Domain ← Infrastructure
```

Domain layer có **ZERO** external dependencies. Repository interfaces sống trong domain, implementations ở infrastructure.

### Thứ tự tạo file

1. **Domain Layer**: Errors → Value Objects → Entity (AggregateRoot) → Events → Repository Interface → Service
2. **Infrastructure Layer**: SQL Migration → SQL Queries (sqlc) → Repository Implementation
3. **Application Layer**: DTO → Command/Query Handler
4. **Interface Layer**: Controller → Route registration
5. **Wire DI**: Cập nhật `ddd_wire.go`
6. **Generate & Build**: `make generate && go build ./...`

---

## 2. Tạo Domain Mới (New Aggregate)

Khi tạo một bounded context mới (ví dụ: `product`), cần tạo các file sau:

```
internal/domain/product/
├── errors.go          # Per-aggregate domain errors
├── value_objects.go   # Value Objects (ProductID, Price, ...)
├── entity.go          # Entity / Aggregate Root
├── events.go          # Domain Events
├── repository.go      # Repository interfaces (Write + Read)
└── service.go         # Domain Service
```

### 2.1 Domain Errors (`errors.go`)

Mỗi aggregate định nghĩa errors riêng. **KHÔNG** dùng `shared.ErrXxx` cho business errors cụ thể.

```go
package product

import "errors"

// Product domain errors
var (
    ErrProductNotFound    = errors.New("product not found")
    ErrProductInactive    = errors.New("product is not active")
    ErrInsufficientStock  = errors.New("insufficient stock available")
    ErrInvalidPrice       = errors.New("invalid price")
)
```

> `shared.ErrInvalidArgument`, `shared.ErrConcurrencyConflict` dùng cho validation chung (không thuộc aggregate nào).

### 2.2 Value Objects (`value_objects.go`)

Value Objects có **private fields** + **constructor with validation** + **getters**. Immutable — không có setter.

```go
package product

import "github.com/gunk2/go-base/internal/domain/shared"

// ProductID value object
type ProductID struct {
    value int64
}

func NewProductID(value int64) (ProductID, error) {
    if value <= 0 {
        return ProductID{}, shared.ErrInvalidArgument
    }
    return ProductID{value: value}, nil
}

func (id ProductID) Value() int64  { return id.value }
func (id ProductID) IsEmpty() bool { return id.value == 0 }

// Price value object
type Price struct {
    original int64
    discount int64
}

func NewPrice(original, discount int64) (Price, error) {
    if original < 0 || discount < 0 {
        return Price{}, ErrInvalidPrice
    }
    return Price{original: original, discount: discount}, nil
}

func (p Price) Original() int64 { return p.original }
func (p Price) Discount() int64 { return p.discount }
```

### 2.3 Entity / Aggregate Root (`entity.go`)

Entity embed `shared.AggregateRoot` để hỗ trợ domain events và optimistic locking.

**Hai cách tạo entity:**
- `NewXxx()` — constructor cho entity mới (có validation, emit events)
- `Reconstitute()` — load từ DB (KHÔNG validate, KHÔNG emit events)

```go
package product

import (
    "time"

    "github.com/gunk2/go-base/internal/domain/shared"
)

// Product is the aggregate root
type Product struct {
    shared.AggregateRoot

    id          ProductID
    name        string
    description string
    price       Price
    stock       int
    status      ProductStatus
    createdAt   time.Time
    updatedAt   time.Time
}

type ProductStatus int

const (
    ProductStatusDraft    ProductStatus = 0
    ProductStatusActive   ProductStatus = 1
    ProductStatusInactive ProductStatus = 2
)

// NewProduct creates a new product (constructor — validates + emits event)
func NewProduct(
    id ProductID,
    name string,
    description string,
    price Price,
    stock int,
) (*Product, error) {
    if name == "" {
        return nil, shared.ErrInvalidArgument
    }
    now := time.Now().UTC()
    p := &Product{
        id:          id,
        name:        name,
        description: description,
        price:       price,
        stock:       stock,
        status:      ProductStatusDraft,
        createdAt:   now,
        updatedAt:   now,
    }

    // Emit domain event
    p.AddEvent(NewProductCreatedEvent(id.Value(), name, price.Original()))

    return p, nil
}

// Reconstitute creates a product from persisted data (NO validation, NO events)
func Reconstitute(
    id ProductID,
    name, description string,
    price Price,
    stock int,
    status ProductStatus,
    version int64,
    createdAt, updatedAt time.Time,
) *Product {
    p := &Product{
        id:          id,
        name:        name,
        description: description,
        price:       price,
        stock:       stock,
        status:      status,
        createdAt:   createdAt,
        updatedAt:   updatedAt,
    }
    p.SetVersion(version) // Restore optimistic lock version from DB
    return p
}

// Getters (private fields, public getters)
func (p *Product) ID() ProductID          { return p.id }
func (p *Product) Name() string           { return p.name }
func (p *Product) Description() string    { return p.description }
func (p *Product) Price() Price           { return p.price }
func (p *Product) Stock() int             { return p.stock }
func (p *Product) Status() ProductStatus  { return p.status }
func (p *Product) CreatedAt() time.Time   { return p.createdAt }
func (p *Product) UpdatedAt() time.Time   { return p.updatedAt }

// Business methods (mutate state + emit events)

func (p *Product) Activate() error {
    if p.stock <= 0 {
        return ErrInsufficientStock
    }
    p.status = ProductStatusActive
    p.updatedAt = time.Now().UTC()
    p.AddEvent(NewProductUpdatedEvent(p.id.Value(), "activated"))
    return nil
}

func (p *Product) DecreaseStock(quantity int) error {
    if p.stock < quantity {
        return ErrInsufficientStock
    }
    p.stock -= quantity
    p.updatedAt = time.Now().UTC()
    p.AddEvent(NewProductUpdatedEvent(p.id.Value(), "stock_decreased"))
    return nil
}
```

### 2.4 Domain Events (`events.go`)

```go
package product

import (
    "fmt"

    "github.com/gunk2/go-base/internal/domain/shared"
)

const (
    AggregateTypeProduct = "product"

    EventTypeProductCreated = "product.created"
    EventTypeProductUpdated = "product.updated"
)

// Event data structs
type ProductCreatedEventData struct {
    ProductID int64  `json:"product_id"`
    Name      string `json:"name"`
    Price     int64  `json:"price"`
}

func NewProductCreatedEvent(productID int64, name string, price int64) shared.DomainEvent {
    return shared.NewBaseEvent(
        EventTypeProductCreated,
        fmt.Sprintf("%d", productID),
        AggregateTypeProduct,
        ProductCreatedEventData{
            ProductID: productID,
            Name:      name,
            Price:     price,
        },
    )
}

type ProductUpdatedEventData struct {
    ProductID int64  `json:"product_id"`
    Action    string `json:"action"`
}

func NewProductUpdatedEvent(productID int64, action string) shared.DomainEvent {
    return shared.NewBaseEvent(
        EventTypeProductUpdated,
        fmt.Sprintf("%d", productID),
        AggregateTypeProduct,
        ProductUpdatedEventData{
            ProductID: productID,
            Action:    action,
        },
    )
}
```

### 2.5 Repository Interface (`repository.go`)

CQRS: tách Write và Read repository. Kết hợp lại qua `Repository` interface.

```go
package product

import "context"

// WriteRepository — command side
type WriteRepository interface {
    Save(ctx context.Context, product *Product) error
    NextID(ctx context.Context) (ProductID, error) // DB sequence-based ID
}

// ReadRepository — query side
type ReadRepository interface {
    FindByID(ctx context.Context, id ProductID) (*Product, error)
    FindAll(ctx context.Context, limit, offset int) ([]*Product, error)
}

// Repository combines read and write
type Repository interface {
    WriteRepository
    ReadRepository
}
```

### 2.6 Domain Service (`service.go`)

Domain Service chứa business logic phối hợp giữa repository và entity.

```go
package product

import "context"

type Service struct {
    repo Repository
}

func NewService(repo Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) GetByID(ctx context.Context, id ProductID) (*Product, error) {
    product, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    if product == nil {
        return nil, ErrProductNotFound
    }
    return product, nil
}

func (s *Service) Create(ctx context.Context, product *Product) error {
    return s.repo.Save(ctx, product)
}
```

---

## 3. Ví Dụ: Query API (Read)

Tạo API `GET /api/v1/products/:id` — đọc dữ liệu, không cần transaction.

### 3.1 SQL Migration (`sql/schema/YYYYMMDDHHMMSS_create_product.sql`)

```sql
-- +goose Up
CREATE TABLE pre_go_product (
    id            BIGINT PRIMARY KEY,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    price_original BIGINT NOT NULL DEFAULT 0,
    price_discount BIGINT NOT NULL DEFAULT 0,
    stock         INT NOT NULL DEFAULT 0,
    status        INT NOT NULL DEFAULT 0,
    version       BIGINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE SEQUENCE IF NOT EXISTS pre_go_product_id_seq OWNED BY pre_go_product.id;

-- +goose Down
DROP TABLE IF EXISTS pre_go_product;
```

Chạy `make goose-up` để apply migration.

### 3.2 SQL Queries (`sql/queries/product.sql`)

```sql
-- name: GetProductByID :one
SELECT id, name, description, price_original, price_discount, stock, status, version, created_at, updated_at
FROM pre_go_product
WHERE id = $1;

-- name: ListProducts :many
SELECT id, name, description, price_original, price_discount, stock, status, version, created_at, updated_at
FROM pre_go_product
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetNextProductID :one
SELECT nextval('pre_go_product_id_seq')::bigint;

-- name: UpsertProduct :exec
INSERT INTO pre_go_product (id, name, description, price_original, price_discount, stock, status, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    price_original = EXCLUDED.price_original,
    price_discount = EXCLUDED.price_discount,
    stock = EXCLUDED.stock,
    status = EXCLUDED.status,
    version = EXCLUDED.version,
    updated_at = NOW();
```

Chạy `make generate` để sqlc tạo Go code.

### 3.3 Repository Implementation (`internal/infrastructure/persistence/postgres/product_repository.go`)

Repository **transaction-aware** qua `queriesFromContext()`. Khi chạy trong UnitOfWork, tự động dùng `*sql.Tx` từ context.

```go
package postgres

import (
    "context"

    "github.com/gunk2/go-base/internal/database"
    "github.com/gunk2/go-base/internal/domain/product"
)

type ProductRepository struct {
    queries *database.Queries
}

func NewProductRepository(queries *database.Queries) *ProductRepository {
    return &ProductRepository{queries: queries}
}

// queriesFromContext returns queries bound to current UoW transaction (if any)
func (r *ProductRepository) queriesFromContext(ctx context.Context) *database.Queries {
    if tx, ok := TxFromContext(ctx); ok {
        return r.queries.WithTx(tx)
    }
    return r.queries
}

func (r *ProductRepository) FindByID(ctx context.Context, id product.ProductID) (*product.Product, error) {
    q := r.queriesFromContext(ctx)
    row, err := q.GetProductByID(ctx, id.Value())
    if err != nil {
        return nil, product.ErrProductNotFound
    }
    return r.mapToProduct(row), nil
}

func (r *ProductRepository) Save(ctx context.Context, p *product.Product) error {
    q := r.queriesFromContext(ctx)
    return q.UpsertProduct(ctx, database.UpsertProductParams{
        ID:            p.ID().Value(),
        Name:          p.Name(),
        Description:   p.Description(),
        PriceOriginal: p.Price().Original(),
        PriceDiscount: p.Price().Discount(),
        Stock:         int32(p.Stock()),
        Status:        int32(p.Status()),
        Version:       p.Version(),
    })
}

func (r *ProductRepository) NextID(ctx context.Context) (product.ProductID, error) {
    q := r.queriesFromContext(ctx)
    id, err := q.GetNextProductID(ctx)
    if err != nil {
        return product.ProductID{}, err
    }
    return product.NewProductID(id)
}

func (r *ProductRepository) FindAll(ctx context.Context, limit, offset int) ([]*product.Product, error) {
    q := r.queriesFromContext(ctx)
    rows, err := q.ListProducts(ctx, database.ListProductsParams{
        Limit:  int32(limit),
        Offset: int32(offset),
    })
    if err != nil {
        return nil, err
    }

    products := make([]*product.Product, 0, len(rows))
    for _, row := range rows {
        products = append(products, r.mapToProduct(row))
    }
    return products, nil
}

// mapToProduct dùng Reconstitute — KHÔNG validate lại data từ DB
func (r *ProductRepository) mapToProduct(row database.PreGoProduct) *product.Product {
    id, _ := product.NewProductID(row.ID)
    price, _ := product.NewPrice(row.PriceOriginal, row.PriceDiscount)

    return product.Reconstitute(
        id,
        row.Name,
        row.Description,
        price,
        int(row.Stock),
        product.ProductStatus(row.Status),
        row.Version,
        row.CreatedAt,
        row.UpdatedAt,
    )
}

// Compile-time interface check
var _ product.Repository = (*ProductRepository)(nil)
```

### 3.4 DTO (`internal/application/dto/product_dto.go`)

```go
package dto

// ProductResponse — read response DTO
type ProductResponse struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
    Price       int64  `json:"price"`
    Stock       int    `json:"stock"`
    Status      string `json:"status"`
}

// CreateProductRequest — write request DTO
type CreateProductRequest struct {
    Name        string `json:"name" binding:"required,min=1,max=255"`
    Description string `json:"description" binding:"max=1000"`
    Price       int64  `json:"price" binding:"required,min=0"`
    Stock       int    `json:"stock" binding:"min=0"`
}
```

### 3.5 Query Handler (`internal/application/query/product/get_product.go`)

Query handlers chỉ đọc dữ liệu, không cần transaction.

```go
package product

import (
    "context"

    "github.com/gunk2/go-base/internal/application/dto"
    "github.com/gunk2/go-base/internal/domain/product"
)

// GetProductQuery handles getting product by ID
type GetProductQuery struct {
    productService *product.Service
}

func NewGetProductQuery(productService *product.Service) *GetProductQuery {
    return &GetProductQuery{productService: productService}
}

func (q *GetProductQuery) Execute(ctx context.Context, productID int64) (*dto.ProductResponse, error) {
    id, err := product.NewProductID(productID)
    if err != nil {
        return nil, err
    }

    p, err := q.productService.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    return &dto.ProductResponse{
        ID:          p.ID().Value(),
        Name:        p.Name(),
        Description: p.Description(),
        Price:       p.Price().Original(),
        Stock:       p.Stock(),
        Status:      statusToString(p.Status()),
    }, nil
}

func statusToString(s product.ProductStatus) string {
    switch s {
    case product.ProductStatusActive:
        return "active"
    case product.ProductStatusInactive:
        return "inactive"
    default:
        return "draft"
    }
}
```

### 3.6 Controller (`internal/interfaces/http/controller/product_controller.go`)

Controller parse HTTP request, gọi handler, trả response. Dùng `response.HandleDomainError()` cho error mapping.

```go
package controller

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    productquery "github.com/gunk2/go-base/internal/application/query/product"
    "github.com/gunk2/go-base/pkg/response"
)

type ProductController struct {
    getProductQuery *productquery.GetProductQuery
}

func NewProductController(
    getProductQuery *productquery.GetProductQuery,
) *ProductController {
    return &ProductController{
        getProductQuery: getProductQuery,
    }
}

// GetProduct godoc
// @Summary Get product by ID
// @Description Get a product's details by ID
// @Tags Product
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.ResponseData{data=dto.ProductResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Router /products/{id} [get]
func (c *ProductController) GetProduct(ctx *gin.Context) {
    idStr := ctx.Param("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid product ID")
        return
    }

    result, err := c.getProductQuery.Execute(ctx.Request.Context(), id)
    if err != nil {
        response.HandleDomainError(ctx, err) // Auto-maps domain errors to HTTP status
        return
    }

    response.SuccessResponse(ctx, http.StatusOK, result)
}
```

### 3.7 Route Registration (`internal/interfaces/http/router/product_routes.go`)

Mỗi domain có file route riêng.

```go
package router

import "github.com/gin-gonic/gin"

// registerProductRoutes configures product-related routes
func (r *Router) registerProductRoutes(public *gin.RouterGroup) {
    products := public.Group("/products")
    {
        products.GET("/:id", r.productController.GetProduct)
    }
}
```

Thêm vào `router.go`:

```go
// Trong Router struct, thêm field:
productController *controller.ProductController

// Trong NewRouter(), thêm parameter + assignment

// Trong Setup(), thêm:
r.registerProductRoutes(public)
```

---

## 4. Ví Dụ: Command API (Write)

Tạo API `POST /api/v1/products` — ghi dữ liệu, cần transaction + domain events.

### 4.1 Command Handler (`internal/application/command/product/create_product.go`)

Command handler chạy trong middleware chain: **Logging → Transaction (UoW)**.
Events được publish qua `EventPublisher` (TransactionalOutbox) — save vào outbox table trong cùng transaction.

```go
package product

import (
    "context"

    "github.com/gunk2/go-base/internal/application/dto"
    "github.com/gunk2/go-base/internal/domain/product"
    "github.com/gunk2/go-base/internal/domain/shared"
)

// CreateProductCommand handles product creation
type CreateProductCommand struct {
    productService *product.Service
    productRepo    product.Repository
    eventPublisher shared.EventPublisher
}

func NewCreateProductCommand(
    productService *product.Service,
    productRepo product.Repository,
    eventPublisher shared.EventPublisher,
) *CreateProductCommand {
    return &CreateProductCommand{
        productService: productService,
        productRepo:    productRepo,
        eventPublisher: eventPublisher,
    }
}

func (c *CreateProductCommand) Execute(ctx context.Context, req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
    // 1. Generate ID from DB sequence
    id, err := c.productRepo.NextID(ctx)
    if err != nil {
        return nil, err
    }

    // 2. Create value objects
    price, err := product.NewPrice(req.Price, 0)
    if err != nil {
        return nil, err
    }

    // 3. Create entity (validates + emits domain event)
    p, err := product.NewProduct(id, req.Name, req.Description, price, req.Stock)
    if err != nil {
        return nil, err
    }

    // 4. Persist via repository (transaction-aware via UoW context)
    if err := c.productService.Create(ctx, p); err != nil {
        return nil, err
    }

    // 5. Publish domain events (in same transaction via TransactionalOutbox)
    _ = c.eventPublisher.PublishAll(ctx, p.DomainEvents())
    p.ClearEvents()

    // 6. Return response
    return &dto.ProductResponse{
        ID:          p.ID().Value(),
        Name:        p.Name(),
        Description: p.Description(),
        Price:       p.Price().Original(),
        Stock:       p.Stock(),
        Status:      "draft",
    }, nil
}
```

### 4.2 Controller method (dùng Bus.Dispatch)

```go
// CreateProduct godoc
// @Summary Create a new product
// @Tags Product
// @Accept json
// @Produce json
// @Param request body dto.CreateProductRequest true "Product data"
// @Success 201 {object} response.ResponseData{data=dto.ProductResponse}
// @Failure 400 {object} response.ResponseData
// @Router /products [post]
func (c *ProductController) CreateProduct(ctx *gin.Context) {
    var req dto.CreateProductRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.ErrorResponse(ctx, http.StatusBadRequest, err.Error())
        return
    }

    // Dispatch qua Bus (middleware chain: Logging → Transaction)
    result, err := application.Dispatch[*dto.ProductResponse](
        c.bus,
        ctx.Request.Context(),
        &req,
        func(txCtx context.Context) (*dto.ProductResponse, error) {
            return c.createProductCommand.Execute(txCtx, &req)
        },
    )
    if err != nil {
        response.HandleDomainError(ctx, err)
        return
    }

    response.SuccessResponse(ctx, http.StatusCreated, result)
}
```

### 4.3 Transaction flow (tự động qua middleware)

```
Request → Controller → Bus.Dispatch() →
    LoggingMiddleware (start timer) →
        TransactionMiddleware:
            UoW.Begin(ctx) → txCtx
            ↓
            Command.Execute(txCtx):
                repo.NextID(txCtx)        ← uses sql.Tx from txCtx
                repo.Save(txCtx, product) ← uses sql.Tx from txCtx
                eventPublisher.PublishAll(txCtx, events) ← writes outbox in same tx
            ↓
            UoW.Commit(txCtx)  ← commit all (product + outbox) atomically
    LoggingMiddleware (log duration) →
Response
```

**OutboxProcessor** chạy background: poll outbox table → publish lên Kafka → mark as processed.

### 4.4 Route registration

```go
products := public.Group("/products")
{
    products.GET("/:id", r.productController.GetProduct)
    products.POST("", r.productController.CreateProduct)
}
```

---

## 5. Wire Dependency Injection

Tất cả DI wiring trong `internal/wire/ddd_wire.go`.

### 5.1 Thêm imports

```go
import (
    productdomain "github.com/gunk2/go-base/internal/domain/product"
    productcommand "github.com/gunk2/go-base/internal/application/command/product"
    productquery "github.com/gunk2/go-base/internal/application/query/product"
)
```

### 5.2 Thêm vào Wire Sets

```go
// infrastructureSet — Repository implementation + interface binding
var infrastructureSet = wire.NewSet(
    // ... existing ...

    postgres.NewProductRepository,
    wire.Bind(new(productdomain.Repository), new(*postgres.ProductRepository)),
)

// domainServiceSet
var domainServiceSet = wire.NewSet(
    // ... existing ...
    productdomain.NewService,
)

// commandHandlerSet
var commandHandlerSet = wire.NewSet(
    // ... existing ...
    productcommand.NewCreateProductCommand,
)

// queryHandlerSet
var queryHandlerSet = wire.NewSet(
    // ... existing ...
    productquery.NewGetProductQuery,
)

// interfaceSet
var interfaceSet = wire.NewSet(
    // ... existing ...
    controller.NewProductController,
)
```

### 5.3 Cập nhật Router

```go
// Trong Router struct + NewRouter, thêm productController
// Trong Setup(), gọi r.registerProductRoutes(public)
```

### 5.4 Generate

```bash
make generate  # Regenerates wire_gen.go, sqlc, swagger
go build ./...
```

> **Lưu ý**: Nếu `wire generate` bị lỗi (panic với Go generics), cập nhật `wire_gen.go` thủ công theo pattern existing code.

---

## 6. Error Handling

### 6.1 Đăng ký domain errors

Thêm errors mới vào `pkg/response/error_mapper.go`:

```go
var domainErrorMap = map[error]struct {
    Status  int
    Message string
}{
    // ... existing errors ...

    // Product domain
    product.ErrProductNotFound:   {http.StatusNotFound, "Product not found"},
    product.ErrProductInactive:   {http.StatusBadRequest, "Product is not active"},
    product.ErrInsufficientStock: {http.StatusBadRequest, "Insufficient stock"},
    product.ErrInvalidPrice:      {http.StatusBadRequest, "Invalid price"},
}
```

### 6.2 Cách dùng trong controller

```go
// GOOD — auto-map domain errors to HTTP status
result, err := handler.Execute(ctx.Request.Context(), id)
if err != nil {
    response.HandleDomainError(ctx, err)
    return
}

// BAD — manual switch case
switch err {
case product.ErrProductNotFound:
    response.ErrorResponse(ctx, http.StatusNotFound, "...")
}
```

`HandleDomainError` dùng `errors.Is()` nên hoạt động với wrapped errors.

---

## 7. Checklist

### Query (Read) API

- [ ] **Domain**: `errors.go` — per-aggregate errors
- [ ] **Domain**: `value_objects.go` — ID, business primitives
- [ ] **Domain**: `entity.go` — embed `shared.AggregateRoot`, `Reconstitute()`, getters
- [ ] **Domain**: `repository.go` — `ReadRepository` interface
- [ ] **Domain**: `service.go` — orchestration
- [ ] **Infra**: SQL migration (`sql/schema/`)
- [ ] **Infra**: SQL queries (`sql/queries/`) + `make generate`
- [ ] **Infra**: Repository implementation with `queriesFromContext()` + `Reconstitute()`
- [ ] **App**: DTO response struct
- [ ] **App**: Query handler
- [ ] **Interface**: Controller with `HandleDomainError`
- [ ] **Interface**: Route registration (separate `_routes.go` file)
- [ ] **Wire**: Add to all wire sets in `ddd_wire.go`
- [ ] **Error Mapper**: Register new domain errors in `error_mapper.go`
- [ ] **Build**: `make generate && go build ./...`

### Command (Write) API

Tất cả bước Query API, plus:

- [ ] **Domain**: `events.go` — domain events cho mutations
- [ ] **Domain**: Entity business methods emit events via `AddEvent()`
- [ ] **Domain**: `WriteRepository` interface with `Save()`, `NextID()`
- [ ] **App**: DTO request struct with `binding` tags
- [ ] **App**: Command handler with `EventPublisher.PublishAll(ctx, events)`
- [ ] **Interface**: Controller dùng `Bus.Dispatch()` (triggers UoW transaction)

### With Caching (Optional)

- [ ] **Domain**: `CacheRepository` interface
- [ ] **Infra**: Cache implementation (Ristretto + Redis)
- [ ] **Domain Service**: Integrate cache with `GetWithLock` pattern
- [ ] **Wire**: Add cache to DI

---

## Quick Reference

| Concept | Pattern | Location |
|---------|---------|----------|
| ID generation | DB sequence (`nextval`) | `Repository.NextID()` |
| Entity from DB | `Reconstitute()` (no validation) | `entity.go` |
| Entity new | `NewXxx()` (validate + emit events) | `entity.go` |
| Transaction | `queriesFromContext(ctx)` → `WithTx(tx)` | postgres repository |
| Events | `entity.AddEvent()` → `publisher.PublishAll(ctx, ...)` | command handler |
| Error mapping | `response.HandleDomainError(ctx, err)` | controller |
| Middleware | Logging → Transaction (UoW) | via `Bus.Dispatch()` |
| Outbox | Same-TX write → async Kafka publish | `TransactionalOutbox` |
| Optimistic lock | `shared.AggregateRoot.Version()` | entity + repository |
