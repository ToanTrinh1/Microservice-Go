---
name: error-handling
description: Error handling patterns for go-base project. Use when defining new domain errors, mapping errors to HTTP responses, creating business error codes, or handling errors in controllers and services.
metadata:
  author: go-base-team
  version: "1.0"
---

# Error Handling

## 3-Layer Error System

```
Domain Errors (sentinel) → Controller mapping → HTTP Response (business code + message)
```

## Layer 1: Domain Errors

Defined in `internal/domain/shared/errors.go` as sentinel errors:

```go
// Pattern: Err{Entity}{Problem}
var (
    // User
    ErrUserNotFound      = errors.New("user not found")
    ErrUserAlreadyExists = errors.New("user already exists")
    ErrAccountLocked     = errors.New("account is locked")
    ErrAccountNotActive  = errors.New("account is not activated")
    ErrInvalidEmail      = errors.New("invalid email format")
    ErrInvalidPassword   = errors.New("invalid password")
    ErrWeakPassword      = errors.New("password does not meet security requirements")

    // Auth
    ErrInvalidOTP         = errors.New("invalid OTP code")
    ErrOTPExpired         = errors.New("OTP has expired")
    ErrInvalidToken       = errors.New("invalid or malformed token")
    ErrTokenExpired       = errors.New("token has expired")
    ErrVerificationFailed = errors.New("verification failed")

    // Ticket
    ErrTicketNotFound    = errors.New("ticket item not found")
    ErrInsufficientStock = errors.New("insufficient stock available")
    ErrSaleNotStarted    = errors.New("flash sale has not started")
    ErrSaleEnded         = errors.New("flash sale has ended")

    // General
    ErrInvalidArgument     = errors.New("invalid argument")
    ErrOperationFailed     = errors.New("operation failed")
    ErrConcurrencyConflict = errors.New("concurrency conflict detected")
)
```

### Adding New Domain Errors

```go
// In shared/errors.go - add to the appropriate group
var (
    ErrProductNotFound  = errors.New("product not found")
    ErrProductOutOfStock = errors.New("product out of stock")
)
```

### DomainError Wrapper (for context)

```go
// Use when you need to add context to a sentinel error
err := shared.NewDomainError(
    shared.ErrInvalidArgument,
    "quantity must be between 1 and 100",
    "INVALID_QUANTITY",
)
```

## Layer 2: Controller Error Mapping

Each controller has a `handleError` method that maps domain errors to HTTP:

```go
func (c *XxxController) handleError(ctx *gin.Context, err error) {
    switch err {
    case shared.ErrUserNotFound:
        response.ErrorResponse(ctx, http.StatusNotFound, "User not found")
    case shared.ErrUserAlreadyExists:
        response.ErrorResponse(ctx, http.StatusConflict, "User already exists")
    case shared.ErrInvalidCredentials:
        response.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid credentials")
    case shared.ErrAccountLocked:
        response.ErrorResponse(ctx, http.StatusForbidden, "Account is locked")
    case shared.ErrInvalidOTP:
        response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid OTP")
    case shared.ErrTicketNotFound:
        response.ErrorResponse(ctx, http.StatusNotFound, "Ticket not found")
    case shared.ErrInsufficientStock:
        response.ErrorResponse(ctx, http.StatusConflict, "Insufficient stock")
    default:
        response.ErrorResponse(ctx, http.StatusInternalServerError, "Internal server error")
    }
}
```

### Error-to-HTTP Mapping Rules

| Domain Error | HTTP Status | When |
|-------------|-------------|------|
| `ErrXxxNotFound` | 404 | Resource doesn't exist |
| `ErrXxxAlreadyExists` | 409 | Duplicate resource |
| `ErrInvalidCredentials` | 401 | Wrong password/token |
| `ErrTokenExpired` | 401 | Expired auth token |
| `ErrAccountLocked` | 403 | Forbidden access |
| `ErrAccountNotActive` | 403 | Account not activated |
| `ErrInvalidXxx` | 400 | Bad input data |
| `ErrInsufficientXxx` | 409 | Business conflict |
| Unknown errors | 500 | Internal server error |

## Layer 3: HTTP Response Format

Defined in `pkg/response/response.go`:

```go
// All responses follow this structure
type ResponseData struct {
    Code    int         `json:"code"`    // Business error code
    Message string      `json:"message"` // Human-readable message
    Data    interface{} `json:"data"`    // Payload (null on error)
}
```

### Business Error Codes

```go
const (
    // 2xxxx - Success & Client
    ErrCodeSuccess      = 20001  // HTTP 200
    ErrCodeCreated      = 20002  // HTTP 201
    ErrCodeParamInvalid = 20003  // HTTP 400

    // 3xxxx - Authentication
    ErrInvalidToken     = 30001  // HTTP 401
    ErrInvalidOTP       = 30002  // HTTP 400
    ErrExpiredToken     = 30004  // HTTP 401

    // 4xxxx - Resource
    ErrUserNotFound     = 40001  // HTTP 404

    // 5xxxx - Business Logic
    ErrCodeUserHasExists = 50001  // HTTP 409
    ErrTooManyRequests   = 50006  // HTTP 429

    // 9xxxx - Internal
    ErrInternalServer   = 90001  // HTTP 500
)
```

## Usage in Controller Handler

```go
func (c *XxxController) getItem(ctx *gin.Context) {
    // 1. Parse & validate request
    var req dto.ItemIDRequest
    if err := ctx.ShouldBindUri(&req); err != nil {
        response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request")
        return
    }

    // 2. Execute query/command
    result, err := c.getItemQuery.Execute(ctx, req.ID)
    if err != nil {
        c.handleError(ctx, err)  // Domain error → HTTP mapping
        return
    }

    // 3. Success response
    response.SuccessResponse(ctx, response.ErrCodeSuccess, result)
}
```

## Validation Errors

Use `pkg/validator` for request validation:

```go
if err := ctx.ShouldBindJSON(&req); err != nil {
    if validationErrors, ok := validator.TranslateError(err); ok {
        response.ValidationErrorResponse(ctx, validationErrors)
        return
    }
    response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request")
    return
}
```

Response format for validation errors:
```json
{
    "code": 20003,
    "message": "Email is required",
    "data": {
        "errors": [
            {"field": "email", "message": "Email is required"}
        ]
    }
}
```

## Rules

1. Domain layer returns domain sentinel errors only - NEVER HTTP codes
2. Infrastructure layer wraps DB errors into domain errors
3. Controller is the ONLY place that maps to HTTP status codes
4. Always log the original error at service/infrastructure level
5. Never expose internal errors to the client (use generic "Internal server error")
6. Use `errors.Is()` for wrapped errors when using `DomainError`
