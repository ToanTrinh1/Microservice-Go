package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/gunk2/go-base/internal/domain/ticket"
	"github.com/gunk2/go-base/internal/domain/user"
)

// domainErrorMap maps domain errors to HTTP status code and message
var domainErrorMap = map[error]struct {
	Status  int
	Message string
}{
	// User domain
	user.ErrUserNotFound:      {http.StatusNotFound, "User not found"},
	user.ErrUserAlreadyExists: {http.StatusConflict, "User already exists"},
	user.ErrAccountLocked:     {http.StatusForbidden, "User account is locked"},
	user.ErrAccountNotActive:  {http.StatusForbidden, "User account is not activated"},
	user.ErrInvalidEmail:      {http.StatusBadRequest, "Invalid email format"},
	user.ErrInvalidPassword:   {http.StatusUnauthorized, "Invalid password"},
	user.ErrWeakPassword:      {http.StatusBadRequest, "Password does not meet security requirements"},
	user.ErrPasswordMismatch:  {http.StatusBadRequest, "Passwords do not match"},

	// Auth domain
	auth.ErrInvalidOTP:         {http.StatusBadRequest, "Invalid OTP"},
	auth.ErrOTPExpired:         {http.StatusBadRequest, "OTP has expired"},
	auth.ErrOTPNotFound:        {http.StatusBadRequest, "OTP not found"},
	auth.ErrInvalidToken:       {http.StatusUnauthorized, "Invalid token"},
	auth.ErrTokenExpired:       {http.StatusUnauthorized, "Token has expired"},
	auth.ErrTokenBlacklisted:   {http.StatusUnauthorized, "Token has been revoked"},
	auth.ErrVerificationFailed: {http.StatusBadRequest, "Verification failed"},
	auth.ErrInvalidCredentials: {http.StatusBadRequest, "InvalidCredentials"},
	auth.ErrUserInactive:       {http.StatusBadRequest, "UserInactive"},
	auth.ErrUserNotFound:       {http.StatusBadRequest, "UserNotFound"},
	auth.ErrLicenceNotIssued:   {http.StatusBadRequest, "LicenceNotIssued"},
	auth.ErrLicenceCancelled:   {http.StatusBadRequest, "LicenceCancelled"},
	auth.ErrLicenceExpired:     {http.StatusBadRequest, "LicenceExpired"},
	auth.ErrLicenceKeyNotFound: {http.StatusBadRequest, "LicenceKeyNotFound"},
	auth.ErrLicenceIsUsed:      {http.StatusBadRequest, "LicenceIsUsed"},

	// Ticket domain
	ticket.ErrTicketNotFound:     {http.StatusNotFound, "Ticket not found"},
	ticket.ErrTicketNotAvailable: {http.StatusBadRequest, "Ticket is not available"},
	ticket.ErrTicketSoldOut:      {http.StatusBadRequest, "Ticket is sold out"},
	ticket.ErrInsufficientStock:  {http.StatusBadRequest, "Insufficient stock"},
	ticket.ErrSaleNotStarted:     {http.StatusBadRequest, "Sale has not started yet"},
	ticket.ErrSaleEnded:          {http.StatusBadRequest, "Sale has ended"},

	// General
	shared.ErrInvalidArgument:     {http.StatusBadRequest, "Invalid argument"},
	shared.ErrConcurrencyConflict: {http.StatusConflict, "Concurrency conflict, please retry"},
}

// HandleDomainError maps a domain error to the appropriate HTTP response.
func HandleDomainError(ctx *gin.Context, err error) {
	for sentinel, mapping := range domainErrorMap {
		if errors.Is(err, sentinel) {
			ErrorResponse(ctx, mapping.Status, mapping.Message)
			return
		}
	}
	ErrorResponse(ctx, http.StatusInternalServerError, "Internal server error")
}
