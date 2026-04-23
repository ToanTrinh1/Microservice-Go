---
name: testing
description: Testing patterns and conventions for go-base project. Use when writing unit tests, integration tests, or test utilities. Covers domain layer testing, mock patterns, table-driven tests, and test commands.
metadata:
  author: go-base-team
  version: "1.0"
---

# Testing

## Commands

```bash
make test              # Run all tests
make test-coverage     # Run with coverage report
go test ./internal/domain/...           # Domain layer only
go test ./internal/application/...      # Application layer only
go test ./internal/infrastructure/...   # Infrastructure layer only
go test -v -run TestFunctionName ./...  # Specific test
```

## Test File Conventions

- File: `{file}_test.go` in same package
- Function: `Test{FunctionName}_{Scenario}(t *testing.T)`
- Use `testify/assert` and `testify/require`

## Domain Layer Tests (Pure Unit Tests)

Domain tests are the most valuable - no mocks needed for value objects and entities:

### Value Object Tests

```go
package user_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/gunk2/go-base/internal/domain/user"
)

func TestNewEmail_ValidEmail(t *testing.T) {
    email, err := user.NewEmail("test@example.com")
    assert.NoError(t, err)
    assert.Equal(t, "test@example.com", email.Value())
}

func TestNewEmail_InvalidEmail(t *testing.T) {
    _, err := user.NewEmail("invalid-email")
    assert.Error(t, err)
}

func TestNewEmail_EmptyEmail(t *testing.T) {
    _, err := user.NewEmail("")
    assert.Error(t, err)
}

func TestEmail_Equals(t *testing.T) {
    email1, _ := user.NewEmail("test@example.com")
    email2, _ := user.NewEmail("test@example.com")
    assert.True(t, email1.Equals(email2))
}
```

### Table-Driven Tests

```go
func TestNewEmail(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        wantErr bool
    }{
        {"valid email", "user@example.com", false},
        {"uppercase normalized", "USER@EXAMPLE.COM", false},
        {"empty string", "", true},
        {"no at sign", "userexample.com", true},
        {"no domain", "user@", true},
        {"spaces trimmed", " user@example.com ", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := user.NewEmail(tt.input)
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

### Entity Tests

```go
func TestNewUser_CreatesWithCorrectState(t *testing.T) {
    id, _ := user.NewUserID(1)
    email, _ := user.NewEmail("test@example.com")
    password := user.NewHashedPassword("hash", "salt")

    u := user.NewUser(id, email, password)

    assert.Equal(t, id, u.ID())
    assert.Equal(t, email, u.Email())
    assert.True(t, u.State().IsActivated())
    assert.NotEmpty(t, u.GetEvents()) // Should fire UserCreatedEvent
}

func TestUser_CanLogin_LockedAccount(t *testing.T) {
    u := createLockedUser()
    err := u.CanLogin()
    assert.ErrorIs(t, err, shared.ErrAccountLocked)
}

func TestStock_Reserve_Success(t *testing.T) {
    stock, _ := ticket.NewStock(100, 50, true)
    newStock, err := stock.Reserve(5)

    assert.NoError(t, err)
    assert.Equal(t, 45, newStock.Available())
    assert.Equal(t, 100, newStock.Initial()) // Initial unchanged
}

func TestStock_Reserve_InsufficientStock(t *testing.T) {
    stock, _ := ticket.NewStock(100, 2, true)
    _, err := stock.Reserve(5)

    assert.ErrorIs(t, err, shared.ErrInsufficientStock)
}
```

## Infrastructure Tests (with Mocks)

### Circuit Breaker Test Example

```go
func TestCircuitBreaker_Execute_Success(t *testing.T) {
    cb := NewCircuitBreaker(CircuitBreakerConfig{
        Name:        "test-cb",
        MaxRequests: 5,
        Interval:    10 * time.Second,
        Timeout:     5 * time.Second,
        ReadyToTrip: func(counts gobreaker.Counts) bool {
            return counts.ConsecutiveFailures >= 3
        },
    })

    result, err := cb.Execute(func() (any, error) {
        return "success", nil
    })

    assert.NoError(t, err)
    assert.Equal(t, "success", result)
    assert.Equal(t, gobreaker.StateClosed, cb.State())
}
```

### Retry Test Example

```go
func TestRetry_RetriesOnFailure(t *testing.T) {
    ctx := context.Background()
    config := RetryConfig{
        MaxAttempts:  3,
        InitialDelay: 10 * time.Millisecond,
        MaxDelay:     100 * time.Millisecond,
        Multiplier:   2.0,
    }

    attempts := 0
    err := Retry(ctx, config, func() error {
        attempts++
        if attempts < 3 {
            return errors.New("temporary error")
        }
        return nil
    })

    assert.NoError(t, err)
    assert.Equal(t, 3, attempts)
}
```

## Test Helpers

### Create test entities without validation

```go
// test_helpers.go (in test package)
func createTestUser() *user.User {
    id, _ := user.NewUserID(1)
    email, _ := user.NewEmail("test@example.com")
    password := user.NewHashedPassword("hashed", "salt")
    nickname, _ := user.NewNickname("TestUser")
    avatar, _ := user.NewAvatar("https://example.com/avatar.png")

    return user.Reconstitute(
        id, email, password, nickname, avatar,
        user.UserStateActivated,
        user.AuthStatusNotAuthenticated,
        time.Now(), time.Time{},
        time.Now(), time.Now(),
    )
}

func createLockedUser() *user.User {
    id, _ := user.NewUserID(2)
    email, _ := user.NewEmail("locked@example.com")
    password := user.NewHashedPassword("hashed", "salt")
    nickname, _ := user.NewNickname("Locked")
    avatar, _ := user.NewAvatar("")

    return user.Reconstitute(
        id, email, password, nickname, avatar,
        user.UserStateLocked,  // Locked state
        user.AuthStatusNotAuthenticated,
        time.Now(), time.Time{},
        time.Now(), time.Now(),
    )
}
```

## Test Priority

1. **Domain Value Objects** - Most important, pure logic, easy to test
2. **Domain Entities** - Business rules and invariants
3. **Domain Services** - Orchestration logic (may need mocks)
4. **Infrastructure** - Circuit breaker, retry, cache logic
5. **Application Handlers** - Integration between layers
6. **Controllers** - HTTP request/response handling (integration tests)

## Rules

- Domain tests must have ZERO external dependencies
- Use `Reconstitute()` in test helpers to create entities
- Prefer table-driven tests for multiple scenarios
- Test both happy path and error cases
- Test business invariants (what should NOT be allowed)
- Use `assert.ErrorIs()` for sentinel error checking
