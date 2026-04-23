package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/application/command/auth"
	"github.com/gunk2/go-base/internal/application/dto"
	domainauth "github.com/gunk2/go-base/internal/domain/auth"
	"github.com/gunk2/go-base/pkg/response"
	"github.com/gunk2/go-base/pkg/validator"
)

// AuthController handles authentication HTTP requests
type AuthController struct {
	registerCommand     *auth.RegisterCommand
	loginCommand        *auth.LoginCommand
	verifyOTPCommand    *auth.VerifyOTPCommand
	setPasswordCommand  *auth.SetPasswordCommand
	logoutCommand       *auth.LogoutCommand
	logoutAllCommand    *auth.LogoutAllCommand
	refreshTokenCommand *auth.RefreshTokenCommand
}

// NewAuthController creates a new auth controller
func NewAuthController(
	registerCommand *auth.RegisterCommand,
	loginCommand *auth.LoginCommand,
	verifyOTPCommand *auth.VerifyOTPCommand,
	setPasswordCommand *auth.SetPasswordCommand,
	logoutCommand *auth.LogoutCommand,
	logoutAllCommand *auth.LogoutAllCommand,
	refreshTokenCommand *auth.RefreshTokenCommand,
) *AuthController {
	return &AuthController{
		registerCommand:     registerCommand,
		loginCommand:        loginCommand,
		verifyOTPCommand:    verifyOTPCommand,
		setPasswordCommand:  setPasswordCommand,
		logoutCommand:       logoutCommand,
		logoutAllCommand:    logoutAllCommand,
		refreshTokenCommand: refreshTokenCommand,
	}
}

// RegisterOTP handles registration OTP generation
// @Summary Register a new user
// @Description Register a new user with email verification
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 409 {object} response.ResponseData
// @Router /auth/register-otp [post]
func (c *AuthController) RegisterOTP(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "SMS" {
		if strings.TrimSpace(req.PhoneNumber) == "" {
			response.ErrorResponse(ctx, http.StatusBadRequest, "phoneNumber is required for SMS method")
			return
		}
	} else {
		if strings.TrimSpace(req.Email) == "" {
			response.ErrorResponse(ctx, http.StatusBadRequest, "email is required for EMAIL method")
			return
		}
	}

	err := c.registerCommand.Execute(ctx.Request.Context(), &req)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Verification code sent"})
}

// Register handles cloud-door style registration finalization:
// verify OTP and create user with password.
// @Summary Finalize registration
// @Description Verify OTP and create user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterFinalizeRequest true "Registration finalize request"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Router /auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req dto.RegisterFinalizeRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	if strings.TrimSpace(req.LicenceKey) == "" {
		response.HandleDomainError(ctx, domainauth.ErrLicenceNotIssued)
		return
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "SMS" && strings.TrimSpace(req.PhoneNumber) == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "phoneNumber is required for SMS method")
		return
	}
	if method == "EMAIL" && strings.TrimSpace(req.Email) == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "email is required for EMAIL method")
		return
	}
	verifyKey := strings.TrimSpace(req.Email)
	if method == "SMS" {
		verifyKey = strings.TrimSpace(req.PhoneNumber)
	}

	verifyRes, err := c.verifyOTPCommand.Execute(ctx.Request.Context(), &dto.VerifyOTPRequest{
		Email: verifyKey,
		Code:  strings.TrimSpace(req.OtpCode),
	})
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	_, err = c.setPasswordCommand.Execute(ctx.Request.Context(), &dto.SetPasswordRequest{
		Token:       verifyRes.Token,
		NewPassword: req.Password,
	})
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, gin.H{"message": "Registered successfully"})
}

// Login handles user login
// @Summary Login user
// @Description Authenticate user with email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login request"
// @Success 200 {object} response.ResponseData{data=dto.LoginResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	result, err := c.loginCommand.Execute(ctx.Request.Context(), &req)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	// Keep cloud-door compatible login response shape (raw token payload)
	ctx.JSON(http.StatusOK, result)
}

// VerifyOTP handles OTP verification
// @Summary Verify OTP
// @Description Verify the OTP sent to user's email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.VerifyOTPRequest true "OTP verification request"
// @Success 200 {object} response.ResponseData{data=dto.VerifyOTPResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/verify-otp [post]
func (c *AuthController) VerifyOTP(ctx *gin.Context) {
	var req dto.VerifyOTPRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	result, err := c.verifyOTPCommand.Execute(ctx.Request.Context(), &req)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// SetPassword handles password setting after OTP verification
// @Summary Set Password
// @Description Set a new password after OTP verification
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.SetPasswordRequest true "Set password request"
// @Success 200 {object} response.ResponseData{data=dto.SetPasswordResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/set-password [post]
func (c *AuthController) SetPassword(ctx *gin.Context) {
	var req dto.SetPasswordRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	result, err := c.setPasswordCommand.Execute(ctx.Request.Context(), &req)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// Logout handles user logout
// @Summary Logout user
// @Description Invalidate user session
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.LogoutRequest true "Logout request"
// @Success 200 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	var req dto.LogoutRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	// Get raw token from middleware context (set by AuthMiddleware)
	token, _ := ctx.Get("rawToken")
	tokenStr, _ := token.(string)
	if tokenStr == "" {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "No token found")
		return
	}

	// Revoke current access token.
	result, err := c.logoutCommand.Execute(ctx.Request.Context(), tokenStr)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}
	// Revoke provided refresh token to mirror cloud-door logout behavior.
	if _, err := c.logoutCommand.Execute(ctx.Request.Context(), strings.TrimSpace(req.RefreshToken)); err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// LogoutAll handles logout from all devices.
// @Summary Logout all devices
// @Description Invalidate all user sessions
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/logout-all [post]
func (c *AuthController) LogoutAll(ctx *gin.Context) {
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

	result, err := c.logoutAllCommand.Execute(ctx.Request.Context(), uid)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// RefreshToken handles refresh token exchange.
// @Summary Refresh token
// @Description Refresh access and refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} response.ResponseData{data=dto.LoginResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/refresh-token [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := validator.BindJSON(ctx, &req); err != nil {
		response.ValidationErrorResponse(ctx, *err)
		return
	}

	result, err := c.refreshTokenCommand.Execute(ctx.Request.Context(), &req)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
