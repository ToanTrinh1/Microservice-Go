---
name: domain-modeling
description: Create domain entities, value objects, aggregate roots, domain services, and domain events following DDD patterns in go-base. Use when designing new business domains, aggregates, or modifying existing domain logic.
metadata:
  author: go-base-team
  version: "1.0"
---

# Domain Modeling (DDD)

## Domain Layer Rules

1. Domain package has **ZERO external dependencies** (no Gin, no database, no Redis)
2. Only standard library + `github.com/google/uuid` + `internal/domain/shared`
3. All fields are **private** - expose via getter methods
4. Validation happens in constructors (`NewXxx`)
5. DB loading uses `Reconstitute()` - no validation, no events

## Directory Structure

```
internal/domain/{aggregate}/
├── entity.go           # Aggregate root entity
├── value_objects.go    # All value objects for this aggregate
├── repository.go       # Repository interface
├── service.go          # Domain service
└── events.go           # Domain events (optional)
```

## Value Objects

Immutable types that represent domain concepts:

### Simple Value Object (single field)

```go
type Email struct {
    value string
}

func NewEmail(value string) (Email, error) {
    value = strings.TrimSpace(strings.ToLower(value))
    if value == "" {
        return Email{}, shared.ErrInvalidEmail
    }
    if !emailRegex.MatchString(value) {
        return Email{}, shared.ErrInvalidEmail
    }
    return Email{value: value}, nil
}

func (e Email) Value() string  { return e.value }
func (e Email) String() string { return e.value }
func (e Email) IsEmpty() bool  { return e.value == "" }
func (e Email) Equals(other Email) bool { return e.value == other.value }
```

### ID Value Object (int64)

```go
type UserID struct {
    value int64
}

func NewUserID(value int64) (UserID, error) {
    if value <= 0 {
        return UserID{}, shared.ErrInvalidArgument
    }
    return UserID{value: value}, nil
}

func (id UserID) Value() int64  { return id.value }
func (id UserID) Int64() int64  { return id.value }
func (id UserID) IsEmpty() bool { return id.value == 0 }
```

### Composite Value Object (multiple fields)

```go
type Stock struct {
    initial   int
    available int
    prepared  bool
}

func NewStock(initial, available int, prepared bool) (Stock, error) {
    if initial < 0 || available < 0 {
        return Stock{}, shared.ErrInvalidArgument
    }
    if available > initial {
        return Stock{}, shared.ErrInvalidArgument
    }
    return Stock{initial: initial, available: available, prepared: prepared}, nil
}

func (s Stock) Initial() int     { return s.initial }
func (s Stock) Available() int   { return s.available }
func (s Stock) IsPrepared() bool { return s.prepared }
func (s Stock) HasStock() bool   { return s.available > 0 }

// Immutable operation - returns NEW value object
func (s Stock) Reserve(quantity int) (Stock, error) {
    if !s.CanReserve(quantity) {
        return Stock{}, shared.ErrInsufficientStock
    }
    return Stock{
        initial:   s.initial,
        available: s.available - quantity,
        prepared:  s.prepared,
    }, nil
}
```

### Enum Value Object

```go
type UserState int

const (
    UserStateLocked      UserState = 0
    UserStateActivated   UserState = 1
    UserStateNotActivated UserState = 2
)

func (s UserState) IsLocked() bool    { return s == UserStateLocked }
func (s UserState) IsActivated() bool { return s == UserStateActivated }
func (s UserState) CanLogin() bool    { return s == UserStateActivated }

func (s UserState) String() string {
    switch s {
    case UserStateLocked:
        return "locked"
    case UserStateActivated:
        return "activated"
    case UserStateNotActivated:
        return "not_activated"
    default:
        return "unknown"
    }
}
```

## Entities (Aggregate Roots)

```go
type User struct {
    shared.AggregateRoot  // Embed for domain event support

    id         UserID     // Private fields only
    email      Email
    password   Password
    nickname   Nickname
    state      UserState
    createdAt  time.Time
    updatedAt  time.Time
}

// NewUser - Constructor for CREATING new entities
// Validates business rules, fires domain events
func NewUser(id UserID, email Email, password Password) *User {
    now := time.Now().UTC()
    user := &User{
        id:        id,
        email:     email,
        password:  password,
        state:     UserStateActivated,
        createdAt: now,
        updatedAt: now,
    }
    user.AddEvent(NewUserCreatedEvent(user))  // Fire event
    return user
}

// Reconstitute - Load from DB, NO validation, NO events
func Reconstitute(
    id UserID, email Email, password Password,
    nickname Nickname, state UserState,
    createdAt, updatedAt time.Time,
) *User {
    return &User{
        id: id, email: email, password: password,
        nickname: nickname, state: state,
        createdAt: createdAt, updatedAt: updatedAt,
    }
}

// Getters - simple, no "Get" prefix
func (u *User) ID() UserID        { return u.id }
func (u *User) Email() Email      { return u.email }
func (u *User) State() UserState  { return u.state }
func (u *User) CreatedAt() time.Time { return u.createdAt }

// Business methods - enforce invariants
func (u *User) CanLogin() error {
    if u.state.IsLocked() {
        return shared.ErrAccountLocked
    }
    if !u.state.IsActivated() {
        return shared.ErrAccountNotActive
    }
    return nil
}

func (u *User) UpdateProfile(nickname Nickname, avatar Avatar) error {
    u.nickname = nickname
    u.avatar = avatar
    u.updatedAt = time.Now().UTC()
    u.AddEvent(NewUserProfileUpdatedEvent(u))
    return nil
}
```

## Repository Interface

```go
// Defined in domain layer - implementations in infrastructure
type Repository interface {
    Save(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id UserID) (*User, error)
    FindByEmail(ctx context.Context, email Email) (*User, error)
    Exists(ctx context.Context, email Email) (bool, error)
    Delete(ctx context.Context, id UserID) error
    UpdateProfile(ctx context.Context, id UserID, nickname Nickname, avatar Avatar) error
    NextID(ctx context.Context) (UserID, error)
}

// Optional: separate read repository for CQRS
type ReadRepository interface {
    FindByID(ctx context.Context, id UserID) (*User, error)
    FindByEmail(ctx context.Context, email Email) (*User, error)
    Exists(ctx context.Context, email Email) (bool, error)
}

// Optional: cache repository for high-read entities
type CacheRepository interface {
    Get(ctx context.Context, id TicketID) (*TicketItem, error)
    Set(ctx context.Context, item *TicketItem) error
    Delete(ctx context.Context, id TicketID) error
}
```

## Domain Service

```go
type Service struct {
    repo           Repository
    passwordHasher PasswordHasher       // Domain interface
    eventPublisher shared.EventPublisher // From shared
}

func NewService(
    repo Repository,
    passwordHasher PasswordHasher,
    eventPublisher shared.EventPublisher,
) *Service {
    return &Service{
        repo:           repo,
        passwordHasher: passwordHasher,
        eventPublisher: eventPublisher,
    }
}

func (s *Service) CreateUser(ctx context.Context, email Email, rawPassword string) (*User, error) {
    // 1. Check business rules
    exists, err := s.repo.Exists(ctx, email)
    if err != nil { return nil, err }
    if exists { return nil, shared.ErrUserAlreadyExists }

    // 2. Generate ID
    id, err := s.repo.NextID(ctx)
    if err != nil { return nil, err }

    // 3. Create aggregate (fires events)
    hash, salt, _ := s.passwordHasher.Hash(rawPassword)
    password := NewHashedPassword(hash, salt)
    user := NewUser(id, email, password)

    // 4. Persist
    if err := s.repo.Save(ctx, user); err != nil { return nil, err }

    // 5. Publish events
    if s.eventPublisher != nil {
        s.eventPublisher.PublishAll(user.GetEvents())
    }
    user.ClearEvents()

    return user, nil
}
```

## Domain Events

```go
// events.go in aggregate package

const (
    AggregateType = "User"

    EventUserCreated        = "user.created"
    EventUserLoggedIn       = "user.logged_in"
    EventUserProfileUpdated = "user.profile_updated"
)

type UserCreatedEvent struct {
    shared.BaseEvent
    UserID int64  `json:"userId"`
    Email  string `json:"email"`
}

func NewUserCreatedEvent(user *User) *UserCreatedEvent {
    return &UserCreatedEvent{
        BaseEvent: shared.NewBaseEvent(
            EventUserCreated,
            fmt.Sprintf("%d", user.ID().Value()),
            AggregateType,
            nil,
        ),
        UserID: user.ID().Value(),
        Email:  user.Email().Value(),
    }
}
```

## Domain Interfaces (for Infrastructure)

```go
// Define in domain, implement in infrastructure
type PasswordHasher interface {
    Hash(password string) (hash, salt string, err error)
    Verify(password, hash, salt string) bool
}

type TokenManager interface {
    GenerateTokenPair(userID int64, email string) (*TokenPair, error)
    ValidateToken(ctx context.Context, token string) (*Claims, error)
    BlacklistToken(ctx context.Context, token string) error
}
```

## Checklist for New Aggregate

- [ ] Create directory: `internal/domain/{aggregate}/`
- [ ] Define value objects with validation in `value_objects.go`
- [ ] Create entity with private fields in `entity.go`
- [ ] Add `NewXxx()` constructor (with validation + events)
- [ ] Add `Reconstitute()` function (no validation, no events)
- [ ] Add getter methods (no "Get" prefix)
- [ ] Add business methods (verb prefix)
- [ ] Define repository interface in `repository.go`
- [ ] Create domain service in `service.go`
- [ ] Add domain events in `events.go` (optional)
- [ ] Add sentinel errors to `shared/errors.go`
