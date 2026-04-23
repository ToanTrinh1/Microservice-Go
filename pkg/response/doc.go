// Package response provides standardized HTTP response handling for the API.
//
// # Response Structure
//
// All API responses follow this JSON structure:
//
//	{
//	    "code": 20001,              // Business error code
//	    "message": "Success",       // Human-readable message
//	    "data": {...}               // Response payload (null for errors)
//	}
//
// # Error Code Categories
//
// Error codes are organized into categories based on their first digit:
//
//   - 2xxxx: Success & Client Input Errors (Bad Request)
//   - 3xxxx: Authentication & Authorization Errors
//   - 4xxxx: Resource & Permission Errors (Not Found)
//   - 5xxxx: Business Logic & Conflict Errors
//   - 9xxxx: Internal Server Errors
//
// # HTTP Status Code Mapping
//
// Business error codes are automatically mapped to appropriate HTTP status codes:
//
//	Business Code     → HTTP Status → Use Case
//	─────────────────────────────────────────────────────────
//	ErrCodeSuccess    → 200 OK      → Successful operation
//	ErrCodeParamInvalid → 400       → Invalid request parameters
//	ErrInvalidToken   → 401         → Authentication failed
//	ErrAccountLocked  → 403         → Authorization denied
//	ErrUserNotFound   → 404         → Resource not found
//	ErrUserHasExists  → 409         → Resource conflict
//	ErrQuotaExceeded  → 429         → Rate limit exceeded
//	ErrInternalServer → 500         → Server error
//	ErrExternalService → 503        → Service unavailable
//
// # Usage Examples
//
// Success Response:
//
//	response.SuccessResponse(c, response.ErrCodeSuccess, gin.H{
//	    "user_id": 123,
//	    "email": "user@example.com",
//	})
//	// Returns: HTTP 200 OK with data payload
//
// Error Response with Default Message:
//
//	response.ErrorResponse(c, response.ErrInvalidToken, "")
//	// Returns: HTTP 401 with message "Invalid or malformed token"
//
// Error Response with Custom Message:
//
//	response.ErrorResponse(c, response.ErrCodeParamInvalid, "Email format is invalid")
//	// Returns: HTTP 400 with custom message
//
// # Adding New Error Codes
//
// To add a new error code:
//
// 1. Add the constant in httpStatusCode.go following the category convention:
//
//	const (
//	    ErrCustomError = 50006  // Business error in 5xxxx range
//	)
//
// 2. Add the message to the msg map:
//
//	var msg = map[int]string{
//	    ErrCustomError: "Custom error occurred",
//	}
//
// 3. (Optional) Add explicit HTTP status mapping in response.go if needed:
//
//	case ErrCustomError:
//	    return http.StatusTeapot  // 418 I'm a teapot
//
// Otherwise, the category-based mapping will apply automatically.
//
// # Best Practices
//
//   - Use specific error codes for common scenarios (authentication, validation, etc.)
//   - Return custom messages only when the default message is insufficient
//   - Follow RESTful conventions for HTTP status codes
//   - Keep error messages user-friendly and actionable
//   - Log detailed error information server-side, don't expose internals to clients
//
// # Migration Guide
//
// Old code:
//
//	response.ErrorReponse(c, response.ErrInvalidToken, "")
//	// Always returned HTTP 200, which is incorrect
//
// New code:
//
//	response.ErrorResponse(c, response.ErrInvalidToken, "")
//	// Returns HTTP 401 Unauthorized (correct)
//
// Note: ErrorReponse (with typo) is kept for backward compatibility but deprecated.
// Use ErrorResponse (correct spelling) in new code.
package response
