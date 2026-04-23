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
	registerCommand    *auth.RegisterCommand
	loginCommand       *auth.LoginCommand
	verifyOTPCommand   *auth.VerifyOTPCommand
	setPasswordCommand *auth.SetPasswordCommand
	logoutCommand      *auth.LogoutCommand
}

// NewAuthController creates a new auth controller
func NewAuthController(
	registerCommand *auth.RegisterCommand,
	loginCommand *auth.LoginCommand,
	verifyOTPCommand *auth.VerifyOTPCommand,
	setPasswordCommand *auth.SetPasswordCommand,
	logoutCommand *auth.LogoutCommand,
) *AuthController {
	return &AuthController{
		registerCommand:    registerCommand,
		loginCommand:       loginCommand,
		verifyOTPCommand:   verifyOTPCommand,
		setPasswordCommand: setPasswordCommand,
		logoutCommand:      logoutCommand,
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

	method := req.Method
	if method == 0 {
		method = 1
	}
	if method == 2 {
		if strings.TrimSpace(req.PhoneNumber) == "" && strings.TrimSpace(req.VerifyKey) == "" {
			response.ErrorResponse(ctx, http.StatusBadRequest, "phoneNumber or verifyKey is required for SMS method")
			return
		}
	} else {
		if strings.TrimSpace(req.Email) == "" && strings.TrimSpace(req.VerifyKey) == "" {
			response.ErrorResponse(ctx, http.StatusBadRequest, "email or verifyKey is required for EMAIL method")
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
	if len(strings.TrimSpace(req.LicenceKey)) < 6 {
		response.HandleDomainError(ctx, domainauth.ErrLicenceKeyNotFound)
		return
	}

	method := req.Method
	if method == 0 {
		method = 1
	}

	verifyKey := strings.TrimSpace(req.VerifyKey)
	if verifyKey == "" {
		if method == 2 {
			verifyKey = strings.TrimSpace(req.PhoneNumber)
		} else {
			verifyKey = strings.TrimSpace(req.Email)
		}
	}
	if verifyKey == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "verifyKey/email/phoneNumber is required")
		return
	}

	verifyCode := strings.TrimSpace(req.VerifyCode)
	if verifyCode == "" {
		verifyCode = strings.TrimSpace(req.OtpCode)
	}
	if verifyCode == "" {
		response.ErrorResponse(ctx, http.StatusBadRequest, "verifyCode/otpCode is required")
		return
	}

	verifyRes, err := c.verifyOTPCommand.Execute(ctx.Request.Context(), &dto.VerifyOTPRequest{
		Email: verifyKey,
		Code:  verifyCode,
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
// @Success 200 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Router /auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	// Get raw token from middleware context (set by AuthMiddleware)
	token, _ := ctx.Get("rawToken")
	tokenStr, _ := token.(string)
	if tokenStr == "" {
		response.ErrorResponse(ctx, http.StatusUnauthorized, "No token found")
		return
	}

	result, err := c.logoutCommand.Execute(ctx.Request.Context(), tokenStr)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
