package user

import (
	"context"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/user"
)

// GetCurrentUserQuery handles getting current user information
type GetCurrentUserQuery struct {
	userService *user.Service
}

// NewGetCurrentUserQuery creates a new get current user query handler
func NewGetCurrentUserQuery(userService *user.Service) *GetCurrentUserQuery {
	return &GetCurrentUserQuery{
		userService: userService,
	}
}

// Execute handles the get current user request
func (q *GetCurrentUserQuery) Execute(ctx context.Context, userID int64) (*dto.UserResponse, error) {
	id, err := user.NewUserID(userID)
	if err != nil {
		return nil, err
	}

	u, err := q.userService.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		UserID:   u.ID().Value(),
		Email:    u.Email().Value(),
		Nickname: u.Nickname().Value(),
		Avatar:   u.Avatar().URL(),
	}, nil
}
