package auth

import (
	"context"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/internal/domain/shared"
)

// VerifyOTPCommand handles OTP verification
type VerifyOTPCommand struct {
	authService    *auth.Service
	eventPublisher shared.EventPublisher
}

// NewVerifyOTPCommand creates a new verify OTP command handler
func NewVerifyOTPCommand(authService *auth.Service, eventPublisher shared.EventPublisher) *VerifyOTPCommand {
	return &VerifyOTPCommand{
		authService:    authService,
		eventPublisher: eventPublisher,
	}
}

// Execute handles the OTP verification request
func (c *VerifyOTPCommand) Execute(ctx context.Context, req *dto.VerifyOTPRequest) (*dto.VerifyOTPResponse, error) {
	// Verify OTP
	verification, err := c.authService.VerifyOTP(ctx, req.Email, req.Code)
	if err != nil {
		return nil, err
	}

	// Publish domain events (best-effort)
	_ = c.eventPublisher.PublishAll(ctx, verification.DomainEvents())
	verification.ClearEvents()

	// Return the key hash as token for password setup
	return &dto.VerifyOTPResponse{
		Token:   verification.Key().Hash(),
		Message: "OTP verified successfully",
	}, nil
}
