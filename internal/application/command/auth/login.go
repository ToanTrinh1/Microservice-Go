package auth

import (
	"context"
	"errors"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/gunk2/go-base/internal/domain/user"
)

// LoginCommand handles user login
type LoginCommand struct {
	userService    *user.Service
	authService    *auth.Service
	eventPublisher shared.EventPublisher
}

// NewLoginCommand creates a new login command handler
func NewLoginCommand(userService *user.Service, authService *auth.Service, eventPublisher shared.EventPublisher) *LoginCommand {
	return &LoginCommand{
		userService:    userService,
		authService:    authService,
		eventPublisher: eventPublisher,
	}
}

// Execute handles the login request
func (c *LoginCommand) Execute(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	// Validate email format
	email, err := user.NewEmail(req.Email)
	if err != nil {
		return nil, err
	}

	// Authenticate user (validates password and records login)
	u, err := c.userService.AuthenticateUser(ctx, email, req.Password)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, auth.ErrUserNotFound
		}
		if errors.Is(err, user.ErrAccountLocked) || errors.Is(err, user.ErrAccountNotActive) {
			return nil, auth.ErrUserInactive
		}
		if errors.Is(err, user.ErrInvalidPassword) || errors.Is(err, user.ErrInvalidCredentials) {
			return nil, auth.ErrInvalidCredentials
		}
		return nil, err
	}

	// Publish domain events (best-effort)
	_ = c.eventPublisher.PublishAll(ctx, u.DomainEvents())
	u.ClearEvents()

	// Generate token pair
	tokenPair, err := c.authService.GenerateTokens(ctx, u.ID().Value(), u.Email().Value())
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}, nil
}
