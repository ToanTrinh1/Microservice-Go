package user

import "errors"

// User domain errors - Business rule violations
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrAccountLocked      = errors.New("account is locked")
	ErrAccountNotActive   = errors.New("account is not activated")
	ErrInvalidEmail       = errors.New("invalid email format")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrWeakPassword       = errors.New("password does not meet security requirements")
	ErrPasswordMismatch   = errors.New("passwords do not match")
	ErrInvalidCredentials = ErrInvalidPassword // Alias for consistency
	ErrInvalidArgument    = errors.New("invalid argument")
)
