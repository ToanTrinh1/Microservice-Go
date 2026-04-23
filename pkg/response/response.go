package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/pkg/validator"
)

// ResponseData represents the standard API response structure
type ResponseData struct {
	Code    int         `json:"code"`    // Business error code
	Message string      `json:"message"` // Human-readable message
	Data    interface{} `json:"data"`    // Response payload
}

type ErrorResponseData struct {
	Code int         `json:"code"`
	Err  string      `json:"error"`
	Data interface{} `json:"data"`
}

// SuccessResponse sends a successful response with appropriate HTTP status code
// For success cases, it will use HTTP 200 OK or 201 Created based on the code
func SuccessResponse(c *gin.Context, code int, data interface{}) {
	httpStatus := getHTTPStatusForSuccess(code)
	c.JSON(httpStatus, ResponseData{
		Code:    code,
		Message: msg[code],
		Data:    data,
	})
}

// ErrorResponse sends an error response with appropriate HTTP status code
// HTTP status is automatically determined based on the business error code
func ErrorResponse(c *gin.Context, code int, message string) {
	httpStatus := getHTTPStatusForError(code)

	// Use custom message if provided, otherwise use default from msg map
	responseMessage := msg[code]
	if message != "" {
		responseMessage = message
	}

	c.JSON(httpStatus, ResponseData{
		Code:    code,
		Message: responseMessage,
		Data:    nil,
	})
}

// ErrorReponse is deprecated, use ErrorResponse instead
// Kept for backward compatibility
func ErrorReponse(c *gin.Context, code int, message string) {
	ErrorResponse(c, code, message)
}

// ValidationErrorResponse sends a validation error response with detailed field errors
// HTTP 400 Bad Request with structured validation errors
func ValidationErrorResponse(c *gin.Context, validationErrors validator.ValidationErrors) {
	c.JSON(http.StatusBadRequest, ResponseData{
		Code:    ErrCodeParamInvalid,
		Message: validationErrors.FirstError(),
		Data: gin.H{
			"errors": validationErrors.Errors,
		},
	})
}

// ValidationErrorResponseWithMessage sends a validation error with custom message
func ValidationErrorResponseWithMessage(c *gin.Context, message string, validationErrors validator.ValidationErrors) {
	c.JSON(http.StatusBadRequest, ResponseData{
		Code:    ErrCodeParamInvalid,
		Message: message,
		Data: gin.H{
			"errors": validationErrors.Errors,
		},
	})
}

// getHTTPStatusForSuccess maps business success codes to HTTP status codes
func getHTTPStatusForSuccess(code int) int {
	// For now, all success codes return 200 OK
	// Can be extended to support 201 Created, 202 Accepted, etc.
	return http.StatusOK
}

// getHTTPStatusForError maps business error codes to appropriate HTTP status codes
// This follows RESTful API best practices for HTTP status codes
func getHTTPStatusForError(code int) int {
	// Specific error code mapping takes precedence
	switch code {
	// 401 Unauthorized - Authentication failures
	case ErrInvalidToken, ErrExpiredToken, ErrInvalidPassword:
		return http.StatusUnauthorized

	// 403 Forbidden - Authorization failures
	case ErrAccountLocked, ErrInsufficientPerm:
		return http.StatusForbidden

	// 404 Not Found - Resource not found
	case ErrUserNotFound, ErrResourceNotFound, ErrProductNotFound:
		return http.StatusNotFound

	// 409 Conflict - Resource conflicts
	case ErrCodeUserHasExists, ErrDuplicateEmail, ErrDuplicatePhone:
		return http.StatusConflict

	// 429 Too Many Requests - Rate limiting
	case ErrQuotaExceeded, ErrTooManyRequests:
		return http.StatusTooManyRequests

	// 503 Service Unavailable - External service issues
	case ErrExternalService:
		return http.StatusServiceUnavailable
	}

	// Category-based mapping for codes not explicitly handled
	switch {
	// 2xxxx - Client input errors → 400 Bad Request
	case code >= 20000 && code < 30000:
		return http.StatusBadRequest

	// 3xxxx - Authentication/Authorization errors
	case code >= 30000 && code < 40000:
		// Most auth errors default to 401, specific ones handled above
		if code == ErrSendEmailOtp {
			return http.StatusInternalServerError // Email sending is a server issue
		}
		return http.StatusBadRequest // OTP validation failures are bad requests

	// 4xxxx - Resource errors → 404 Not Found
	case code >= 40000 && code < 50000:
		return http.StatusNotFound

	// 5xxxx - Business logic errors → 400 Bad Request (except conflicts)
	case code >= 50000 && code < 60000:
		return http.StatusBadRequest

	// 9xxxx - Internal server errors → 500 Internal Server Error
	case code >= 90000 && code < 100000:
		return http.StatusInternalServerError

	// Unknown error codes default to 500
	default:
		return http.StatusInternalServerError
	}
}
