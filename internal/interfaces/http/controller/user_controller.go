package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	usercommand "github.com/gunk2/go-base/internal/application/command/user"
	"github.com/gunk2/go-base/internal/application/dto"
	userquery "github.com/gunk2/go-base/internal/application/query/user"
	"github.com/gunk2/go-base/pkg/response"
	"github.com/gunk2/go-base/pkg/validator"
)

// UserController handles user HTTP requests
type UserController struct {
	getUserQuery         *userquery.GetCurrentUserQuery
	updateProfileCommand *usercommand.UpdateProfileCommand
}

// NewUserController creates a new user controller
func NewUserController(
	getUserQuery *userquery.GetCurrentUserQuery,
	updateProfileCommand *usercommand.UpdateProfileCommand,
) *UserController {
	return &UserController{
		getUserQuery:         getUserQuery,
		updateProfileCommand: updateProfileCommand,
	}
}

// GetProfile gets the current user's profile
// @Summary Get user profile
// @Description Get the authenticated user's profile
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.ResponseData{data=dto.UserResponse}
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Router /user/profile [get]
func (c *UserController) GetProfile(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	uid, ok := userID.(int64)
	if !ok {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	result, err := c.getUserQuery.Execute(ctx.Request.Context(), uid)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetUserByID gets a user by ID
// @Summary Get user by ID
// @Description Get a user's public profile by ID
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.ResponseData{data=dto.UserResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Router /users/{id} [get]
func (c *UserController) GetUserByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid user ID")
		return
	}

	result, err := c.getUserQuery.Execute(ctx.Request.Context(), id)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// UpdateProfile updates the current user's profile
// @Summary Update user profile
// @Description Update the authenticated user's profile
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "Profile update request"
// @Success 200 {object} response.ResponseData{data=dto.UpdateProfileResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /user/profile [put]
func (c *UserController) UpdateProfile(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	uid, ok := userID.(int64)
	if !ok {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req dto.UpdateProfileRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	result, err := c.updateProfileCommand.Execute(ctx.Request.Context(), uid, &req)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

