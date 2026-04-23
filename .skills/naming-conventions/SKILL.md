---
name: naming-conventions
description: Naming conventions and coding style rules for go-base project. Use when creating new files, packages, variables, functions, types, database tables, SQL queries, or API endpoints. Ensures consistency across the entire DDD/CQRS codebase.
metadata:
  author: go-base-team
  version: "1.0"
---

# Naming Conventions

## Package Names

| Layer | Package Path | Style |
|-------|-------------|-------|
| Domain entity | `internal/domain/{aggregate}/` | Singular lowercase: `user`, `ticket`, `auth` |
| Domain shared | `internal/domain/shared/` | Always `shared` |
| Repository impl | `internal/infrastructure/persistence/postgres/` | Always `postgres` |
| Redis store | `internal/infrastructure/persistence/redis/` | Always `redisstore` (import alias) |
| Cache | `internal/infrastructure/cache/` | Always `cache` |
| Security | `internal/infrastructure/security/` | Always `security` |
| Messaging | `internal/infrastructure/messaging/` | Always `messaging` |
| Command handler | `internal/application/command/{aggregate}/` | Singular lowercase |
| Query handler | `internal/application/query/{aggregate}/` | Singular lowercase |
| DTO | `internal/application/dto/` | Always `dto` |
| Controller | `internal/interfaces/http/controller/` | Always `controller` |
| Middleware | `internal/interfaces/http/middleware/` | Always `middleware` |
| Router | `internal/interfaces/http/router/` | Always `router` |

## Types & Structs

### Entities (Aggregate Roots)
```go
// PascalCase, noun, embed shared.AggregateRoot
type User struct {
    shared.AggregateRoot
    id    UserID    // private fields, camelCase
    email Email
}

type TicketItem struct {
    shared.AggregateRoot
    id          TicketID
    name        string
    description string
}
```

### Value Objects
```go
// PascalCase, noun, private "value" field
type Email struct{ value string }
type UserID struct{ value int64 }
type Password struct{ hash string; salt string }
type Price struct{ original int64; flash int64 }
type Stock struct{ initial int; available int; prepared bool }

// Enum-style value objects: Type + const block
type UserState int
const (
    UserStateLocked      UserState = 0
    UserStateActivated   UserState = 1
    UserStateNotActivated UserState = 2
)

type TicketStatus string
const (
    TicketStatusActive   TicketStatus = "active"
    TicketStatusSoldOut  TicketStatus = "sold_out"
    TicketStatusInactive TicketStatus = "inactive"
)
```

### Interfaces
```go
// PascalCase, noun or verb-er suffix
type Repository interface { ... }
type ReadRepository interface { ... }
type CacheRepository interface { ... }
type PasswordHasher interface { ... }
type TokenManager interface { ... }
type EventPublisher interface { ... }
type HashService interface { ... }
type OTPStore interface { ... }
```

## Functions & Methods

### Constructors
```go
// NewXxx - creates with validation, returns pointer
func NewUser(id UserID, email Email, password Password) *User

// NewXxx - value objects return (Type, error)
func NewEmail(value string) (Email, error)
func NewUserID(value int64) (UserID, error)
func NewStock(initial, available int, prepared bool) (Stock, error)

// NewHashedPassword - special case, no validation needed
func NewHashedPassword(hash, salt string) Password
```

### Reconstitute (DB loading)
```go
// Reconstitute - load from DB, NO validation, NO events, returns pointer
func Reconstitute(
    id UserID,
    email Email,
    password Password,
    // ... all fields
) *User
```

### Getters
```go
// Simple field name, no "Get" prefix
func (u *User) ID() UserID         { return u.id }
func (u *User) Email() Email       { return u.email }
func (e Email) Value() string      { return e.value }
func (e Email) String() string     { return e.value }
func (id UserID) Int64() int64     { return id.value }
func (s Stock) Available() int     { return s.available }
```

### Boolean Methods
```go
// Is/Has/Can prefix
func (e Email) IsEmpty() bool
func (s Stock) HasStock() bool
func (s UserState) IsLocked() bool
func (s UserState) IsActivated() bool
func (s UserState) CanLogin() bool
func (t *TicketItem) CanPurchase() error  // returns error if cannot
```

### Business Methods
```go
// Verb prefix - action methods
func (u *User) RecordLogin()
func (u *User) RecordLogout()
func (u *User) UpdateProfile(nickname Nickname, avatar Avatar) error
func (u *User) UpdatePassword(password Password)
func (u *User) Activate() error
func (u *User) Lock()
func (u *User) Unlock()
func (s Stock) Reserve(quantity int) (Stock, error)  // immutable, returns new
func (s Stock) Release(quantity int) (Stock, error)
```

### Immutable Operations (Value Objects)
```go
// Return new value object, never mutate
func (s Stock) Reserve(quantity int) (Stock, error) {
    return Stock{initial: s.initial, available: s.available - quantity, prepared: s.prepared}, nil
}
func (e Email) Equals(other Email) bool { return e.value == other.value }
```

## CQRS Handlers

### Command Handlers (Write)
```go
// {Action}{Resource}Command
type RegisterCommand struct { ... }
type LoginCommand struct { ... }
type LogoutCommand struct { ... }
type VerifyOTPCommand struct { ... }
type SetPasswordCommand struct { ... }
type UpdateProfileCommand struct { ... }

// Constructor: NewXxxCommand
func NewRegisterCommand(authService *auth.Service, userRepo user.Repository) *RegisterCommand

// Method: always Execute()
func (c *RegisterCommand) Execute(ctx context.Context, req *dto.RegisterRequest) error
func (c *LoginCommand) Execute(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
```

### Query Handlers (Read)
```go
// Get{Resource}Query
type GetCurrentUserQuery struct { ... }
type GetTicketItemQuery struct { ... }

// Constructor: NewGetXxxQuery
func NewGetTicketItemQuery(service *ticket.Service) *GetTicketItemQuery

// Method: always Execute()
func (q *GetTicketItemQuery) Execute(ctx context.Context, id int64) (*dto.TicketItemDetailResponse, error)
```

## DTOs

### Request DTOs
```go
// {Action}{Resource}Request - with binding tags
type RegisterRequest struct {
    Email      string `json:"verifyKey" binding:"required,email,max=255"`
    VerifyType int    `json:"verifyType" binding:"required,min=1,max=2"`
}

type LoginRequest struct {
    Email    string `json:"account" binding:"required,email,max=255"`
    Password string `json:"password" binding:"required,min=8,max=128"`
}

// URI params
type TicketItemIDRequest struct {
    ID int64 `uri:"id" binding:"required,min=1"`
}
```

### Response DTOs
```go
// {Resource}Response or {Action}Response - json tags, camelCase
type LoginResponse struct {
    AccessToken  string `json:"accessToken"`
    RefreshToken string `json:"refreshToken"`
    UserID       int64  `json:"userId"`
}

type UserResponse struct {
    UserID   int64  `json:"userId"`
    Email    string `json:"userAccount"`
    Nickname string `json:"nickname"`
}
```

## Controllers
```go
// {Resource}Controller
type AuthController struct { ... }
type UserController struct { ... }
type TicketController struct { ... }

// NewXxxController
func NewAuthController(registerCmd *auth.RegisterCommand, ...) *AuthController

// Handler methods: camelCase verb
func (c *AuthController) register(ctx *gin.Context)
func (c *AuthController) login(ctx *gin.Context)
func (c *UserController) getProfile(ctx *gin.Context)
func (c *UserController) updateProfile(ctx *gin.Context)

// Route registration: RegisterRoutes
func (c *AuthController) RegisterRoutes(group *gin.RouterGroup)
```

## Database

### Table Names
```
pre_go_{module}_{entity}
```
Examples: `pre_go_acc_user_base`, `pre_go_acc_user_info`, `pre_go_acc_user_verify`, `pre_go_ticket_item`

### Column Names
```
{entity}_{field} (snake_case)
```
Examples: `user_id`, `user_account`, `user_nickname`, `user_password`, `verify_otp`, `stock_available`

### Migration Files
```
{YYYYMMDDHHMMSS}_{NNNNNN}_{table_name}.sql
```
Example: `20260107072044_000001_pre_go_acc_user_verify.sql`

### sqlc Query Names
```go
// {Action}{Entity}{Suffix} - PascalCase
// :one for single row, :many for list, :exec for no return
GetUserInfoById         // :one
GetUserInfoByAccount    // :one
GetUserInfoList         // :many
AddUserBase             // :one (with RETURNING)
AddUserInfoWithId       // :exec
UpdateUserProfile       // :exec
DeleteUserInfo          // :exec
CheckUserBaseExists     // :one
DecrementStock          // :one (with RETURNING)
```

### sqlc Query Files
```
sql/queries/{NNNNNN}_{table_name}.sql
```
Example: `000001_pre_go_acc_user_verify.sql`

## API Routes
```
/api/v1/{resource}/{action}
```
Examples:
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/verify-otp`
- `GET  /api/v1/user/profile`
- `PUT  /api/v1/user/profile`
- `GET  /api/v1/tickets/:id`

## Domain Events
```go
// Event type constants: "{aggregate}.{past_tense}"
EventUserCreated         = "user.created"
EventUserLoggedIn        = "user.logged_in"
EventUserProfileUpdated  = "user.profile_updated"
EventTicketReserved      = "ticket.reserved"

// Event struct: {Resource}{Action}Event
type UserCreatedEvent struct { ... }
type TicketReservedEvent struct { ... }

// Event data: {Resource}{Action}EventData
type TicketReservedEventData struct { ... }

// Constructor: New{Resource}{Action}Event
func NewUserCreatedEvent(user *User) *UserCreatedEvent
```

## Wire DI
```go
// Wire set names: {layer}Set
var infrastructureSet = wire.NewSet(...)
var domainServiceSet  = wire.NewSet(...)
var commandHandlerSet = wire.NewSet(...)
var queryHandlerSet   = wire.NewSet(...)
var interfaceSet      = wire.NewSet(...)

// Master set
var DDDSet = wire.NewSet(
    infrastructureSet,
    domainServiceSet,
    commandHandlerSet,
    queryHandlerSet,
    interfaceSet,
)
```

## Config Keys (YAML)
```yaml
# snake_case for YAML keys
server:
  port: 8002
  mode: "dev"
  log_requests: true

# mapstructure tags match YAML keys
type ServerSetting struct {
    Port        int    `mapstructure:"port"`
    Mode        string `mapstructure:"mode"`
    LogRequests bool   `mapstructure:"log_requests"`
}
```

## Import Aliases
```go
// Use when package names conflict
import (
    userdomain   "github.com/gunk2/go-base/internal/domain/user"
    authdomain   "github.com/gunk2/go-base/internal/domain/auth"
    ticketdomain "github.com/gunk2/go-base/internal/domain/ticket"
    authcmd      "github.com/gunk2/go-base/internal/application/command/auth"
    usercmd      "github.com/gunk2/go-base/internal/application/command/user"
    redisstore   "github.com/gunk2/go-base/internal/infrastructure/persistence/redis"
)
```
