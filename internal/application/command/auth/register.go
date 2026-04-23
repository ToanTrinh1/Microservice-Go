package auth

import (
	"context"
	"regexp"
	"strings"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/gunk2/go-base/internal/domain/user"
)

var licenceKeyPattern = regexp.MustCompile(`^[A-Za-z0-9-]{6,128}$`)
var phonePattern = regexp.MustCompile(`^\+?[0-9]{8,20}$`)

// RegisterCommand handles user registration
type RegisterCommand struct {
	authService    *auth.Service
	userRepo       user.Repository
	eventPublisher shared.EventPublisher
}

// NewRegisterCommand creates a new register command handler
func NewRegisterCommand(authService *auth.Service, userRepo user.Repository, eventPublisher shared.EventPublisher) *RegisterCommand {
	return &RegisterCommand{
		authService:    authService,
		userRepo:       userRepo,
		eventPublisher: eventPublisher,
	}
}

// Execute handles the registration request
func (c *RegisterCommand) Execute(ctx context.Context, req *dto.RegisterRequest) error {
	licenceKey := strings.TrimSpace(req.LicenceKey)

	// Cloud-door compatibility: licence key is mandatory in register-otp.
	if licenceKey == "" {
		return auth.ErrLicenceNotIssued
	}
	// Without a dedicated licence table in this service, we still reject malformed keys
	// and map them to the cloud-door style "key not found" error.
	if !licenceKeyPattern.MatchString(licenceKey) {
		return auth.ErrLicenceKeyNotFound
	}

	// Determine verification type
	verifyTypeValue := req.VerifyType
	if verifyTypeValue == 0 {
		verifyTypeValue = req.Method
		if verifyTypeValue == 0 {
			verifyTypeValue = int(auth.VerificationTypeEmail)
		}
	}

	verifyType := auth.VerificationType(verifyTypeValue)
	if !verifyType.IsValid() {
		return shared.ErrInvalidArgument
	}

	// Resolve verification key based on method (email/sms) with legacy fallback.
	verifyKey := strings.TrimSpace(req.VerifyKey)
	switch verifyType {
	case auth.VerificationTypeSMS:
		if verifyKey == "" {
			verifyKey = strings.TrimSpace(req.PhoneNumber)
		}
		if verifyKey == "" || !phonePattern.MatchString(verifyKey) {
			return shared.ErrInvalidArgument
		}
	default:
		if verifyKey == "" {
			verifyKey = strings.TrimSpace(req.Email)
		}
		if verifyKey == "" {
			return shared.ErrInvalidArgument
		}
		// Validate email format and check existing users by account.
		email, err := user.NewEmail(verifyKey)
		if err != nil {
			return err
		}
		exists, err := c.userRepo.Exists(ctx, email)
		if err != nil {
			return err
		}
		if exists {
			return user.ErrUserAlreadyExists
		}
	}

	// Determine purpose
	purpose := auth.PurposeRegistration
	if req.Purpose != "" {
		purpose = auth.VerificationPurpose(req.Purpose)
	}

	// Initiate verification (generates OTP)
	verification, err := c.authService.InitiateVerification(ctx, verifyKey, verifyType, purpose)
	if err != nil {
		return err
	}

	// Publish domain events (best-effort; don't fail the command on event delivery failure)
	_ = c.eventPublisher.PublishAll(ctx, verification.DomainEvents())
	verification.ClearEvents()

	return nil
}
