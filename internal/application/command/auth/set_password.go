package auth

import (
	"context"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/gunk2/go-base/internal/domain/user"
)

// SetPasswordCommand handles setting password after OTP verification
type SetPasswordCommand struct {
	authService    *auth.Service
	userService    *user.Service
	eventPublisher shared.EventPublisher
}

// NewSetPasswordCommand creates a new set password command handler
func NewSetPasswordCommand(authService *auth.Service, userService *user.Service, eventPublisher shared.EventPublisher) *SetPasswordCommand {
	return &SetPasswordCommand{
		authService:    authService,
		userService:    userService,
		eventPublisher: eventPublisher,
	}
}

// Execute handles the password setup request
func (c *SetPasswordCommand) Execute(ctx context.Context, req *dto.SetPasswordRequest) (*dto.SetPasswordResponse, error) {
	// Get verification by key hash (token is the key hash)
	verification, err := c.authService.GetVerificationByKeyHash(ctx, req.Token)
	if err != nil {
		return nil, auth.ErrVerificationFailed
	}

	// Check if verification can create user
	if !verification.CanCreateUser() {
		return nil, auth.ErrVerificationFailed
	}

	// Create email value object
	email, err := user.NewEmail(verification.Key().Value())
	if err != nil {
		return nil, err
	}

	// Create user with password
	u, err := c.userService.CreateUser(ctx, email, req.NewPassword)
	if err != nil {
		return nil, err
	}

	// Publish domain events (best-effort)
	_ = c.eventPublisher.PublishAll(ctx, u.DomainEvents())
	u.ClearEvents()

	// Mark verification as used
	if err := c.authService.MarkVerificationUsed(ctx, verification.Key().Hash()); err != nil {
		return nil, err
	}

	return &dto.SetPasswordResponse{
		UserID:  u.ID().Value(),
		Message: "Password set successfully",
	}, nil
}
