package auth

import (
	"context"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/auth"
)

// LogoutCommand handles user logout
type LogoutCommand struct {
	authService *auth.Service
}

// NewLogoutCommand creates a new logout command handler
func NewLogoutCommand(authService *auth.Service) *LogoutCommand {
	return &LogoutCommand{
		authService: authService,
	}
}

// Execute handles the logout request
func (c *LogoutCommand) Execute(ctx context.Context, token string) (*dto.LogoutResponse, error) {
	if err := c.authService.Logout(ctx, token); err != nil {
		return nil, err
	}

	return &dto.LogoutResponse{
		Message: "Logged out successfully",
	}, nil
}

// LogoutAllCommand handles logout from all devices
type LogoutAllCommand struct {
	authService *auth.Service
}

// NewLogoutAllCommand creates a new logout all command handler
func NewLogoutAllCommand(authService *auth.Service) *LogoutAllCommand {
	return &LogoutAllCommand{
		authService: authService,
	}
}

// Execute handles the logout all request
func (c *LogoutAllCommand) Execute(ctx context.Context, userID int64) (*dto.LogoutResponse, error) {
	if err := c.authService.LogoutAll(ctx, userID); err != nil {
		return nil, err
	}

	return &dto.LogoutResponse{
		Message: "Logged out from all devices successfully",
	}, nil
}

// RefreshTokenCommand handles token refresh
type RefreshTokenCommand struct {
	authService *auth.Service
}

// NewRefreshTokenCommand creates a new refresh token command handler
func NewRefreshTokenCommand(authService *auth.Service) *RefreshTokenCommand {
	return &RefreshTokenCommand{
		authService: authService,
	}
}

// Execute handles the refresh token request
func (c *RefreshTokenCommand) Execute(ctx context.Context, req *dto.RefreshTokenRequest) (*dto.LoginResponse, error) {
	tokenPair, err := c.authService.RefreshTokens(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}, nil
}
