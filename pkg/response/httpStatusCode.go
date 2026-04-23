package response

// Business Error Code Categories:
// 2xxxx: Success & Client Input Errors (Bad Request)
// 3xxxx: Authentication & Authorization Errors
// 4xxxx: Resource & Permission Errors
// 5xxxx: Business Logic & Conflict Errors
// 9xxxx: Internal Server Errors

const (
	// 2xxxx - Success & Client Errors
	ErrCodeSuccess      = 20001 // HTTP 200
	ErrCodeParamInvalid = 20003 // HTTP 400 - Invalid parameters

	// 3xxxx - Authentication & Authorization Errors
	ErrInvalidToken     = 30001 // HTTP 401 - Unauthorized
	ErrInvalidOTP       = 30002 // HTTP 400 - Invalid OTP code
	ErrSendEmailOtp     = 30003 // HTTP 500 - Email service failure
	ErrExpiredToken     = 30004 // HTTP 401 - Token expired
	ErrExpiredOTP       = 30005 // HTTP 400 - OTP expired
	ErrInvalidPassword  = 30006 // HTTP 401 - Wrong password
	ErrAccountLocked    = 30007 // HTTP 403 - Account locked
	ErrInsufficientPerm = 30008 // HTTP 403 - Insufficient permissions

	// 4xxxx - Resource & Not Found Errors
	ErrUserNotFound     = 40001 // HTTP 404 - User not found
	ErrResourceNotFound = 40002 // HTTP 404 - Generic resource not found
	ErrProductNotFound  = 40003 // HTTP 404 - Product not found

	// 5xxxx - Business Logic & Conflict Errors
	ErrCodeUserHasExists = 50001 // HTTP 409 - User already exists
	ErrDuplicateEmail    = 50002 // HTTP 409 - Email already registered
	ErrDuplicatePhone    = 50003 // HTTP 409 - Phone already registered
	ErrInvalidOperation  = 50004 // HTTP 400 - Invalid business operation
	ErrQuotaExceeded     = 50005 // HTTP 429 - Rate limit exceeded
	ErrTooManyRequests   = 50006 // HTTP 429 - Too many requests

	// 9xxxx - Internal Server Errors
	ErrInternalServer  = 90001 // HTTP 500 - Internal server error
	ErrDatabaseError   = 90002 // HTTP 500 - Database error
	ErrCacheError      = 90003 // HTTP 500 - Cache/Redis error
	ErrExternalService = 90004 // HTTP 503 - External service unavailable
)

var msg = map[int]string{
	// Success
	ErrCodeSuccess: "Success",

	// Client Errors
	ErrCodeParamInvalid: "Invalid parameters",

	// Authentication Errors
	ErrInvalidToken:     "Invalid or malformed token",
	ErrExpiredToken:     "Token has expired",
	ErrInvalidPassword:  "Invalid email or password",
	ErrAccountLocked:    "Account has been locked",
	ErrInsufficientPerm: "Insufficient permissions",

	// OTP Errors
	ErrInvalidOTP:   "Invalid OTP code",
	ErrExpiredOTP:   "OTP has expired",
	ErrSendEmailOtp: "Failed to send OTP email",

	// Resource Not Found
	ErrUserNotFound:     "User not found",
	ErrResourceNotFound: "Resource not found",
	ErrProductNotFound:  "Product not found",

	// Business Logic Errors
	ErrCodeUserHasExists: "User already exists",
	ErrDuplicateEmail:    "Email already registered",
	ErrDuplicatePhone:    "Phone number already registered",
	ErrInvalidOperation:  "Invalid operation",
	ErrQuotaExceeded:     "Rate limit exceeded, please try again later",
	ErrTooManyRequests:   "Too many requests, please try again later",

	// Internal Server Errors
	ErrInternalServer:  "Internal server error",
	ErrDatabaseError:   "Database error occurred",
	ErrCacheError:      "Cache service error",
	ErrExternalService: "External service unavailable",
}
