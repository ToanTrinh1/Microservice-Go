package user

import (
	"context"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/gunk2/go-base/internal/domain/user"
)

// UpdateProfileCommand handles profile updates
type UpdateProfileCommand struct {
	userService    *user.Service
	eventPublisher shared.EventPublisher
}

// NewUpdateProfileCommand creates a new update profile command handler
func NewUpdateProfileCommand(userService *user.Service, eventPublisher shared.EventPublisher) *UpdateProfileCommand {
	return &UpdateProfileCommand{
		userService:    userService,
		eventPublisher: eventPublisher,
	}
}

// Execute handles the profile update request
func (c *UpdateProfileCommand) Execute(ctx context.Context, userID int64, req *dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	// Create value objects
	id, err := user.NewUserID(userID)
	if err != nil {
		return nil, err
	}

	nickname, err := user.NewNickname(req.Nickname)
	if err != nil {
		return nil, err
	}

	avatar, err := user.NewAvatar(req.Avatar)
	if err != nil {
		return nil, err
	}

	// Update profile
	u, err := c.userService.UpdateUserProfile(ctx, id, nickname, avatar)
	if err != nil {
		return nil, err
	}

	// Publish domain events (best-effort)
	_ = c.eventPublisher.PublishAll(ctx, u.DomainEvents())
	u.ClearEvents()

	return &dto.UpdateProfileResponse{
		Message: "Profile updated successfully",
	}, nil
}
