package auth

import "errors"

// Auth domain errors - Business rule violations
var (
	ErrInvalidOTP         = errors.New("invalid OTP code")
	ErrOTPExpired         = errors.New("OTP has expired")
	ErrOTPNotFound        = errors.New("OTP not found")
	ErrInvalidToken       = errors.New("invalid or malformed token")
	ErrTokenExpired       = errors.New("token has expired")
	ErrTokenBlacklisted   = errors.New("token has been revoked")
	ErrVerificationFailed = errors.New("verification failed")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user inactive")
	ErrUserNotFound       = errors.New("user not found")
	ErrLicenceNotIssued   = errors.New("licence not issued")
	ErrLicenceCancelled   = errors.New("licence cancelled")
	ErrLicenceExpired     = errors.New("licence expired")
	ErrLicenceKeyNotFound = errors.New("licence key not found")
	ErrLicenceIsUsed      = errors.New("licence is used")
)
