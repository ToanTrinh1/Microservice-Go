package dto

// RegisterRequest represents a registration request
type RegisterRequest struct {
	// Cloud-door compatible fields
	LicenceKey  string `json:"licenceKey" binding:"required,max=255"`
	Name        string `json:"name" binding:"omitempty,max=255"`
	Email       string `json:"email" binding:"omitempty,email,max=255"`
	PhoneNumber string `json:"phoneNumber" binding:"omitempty,max=30"`
	Method      int    `json:"method" binding:"omitempty,min=1,max=2"` // 1=email, 2=sms
	Language    string `json:"language" binding:"omitempty,max=10"`

	// Legacy/internal compatible fields
	VerifyKey   string `json:"verifyKey" binding:"omitempty,max=255"`
	VerifyType  int    `json:"verifyType" binding:"omitempty,min=1,max=2"`
	Purpose     string `json:"verifyPurpose" binding:"omitempty,max=50,safe_string"`
}

// RegisterFinalizeRequest represents cloud-door style register completion request.
// It verifies OTP and sets initial password in one API call.
type RegisterFinalizeRequest struct {
	// Cloud-door compatible fields
	LicenceKey  string `json:"licenceKey" binding:"required,max=255"`
	Name        string `json:"name" binding:"omitempty,max=255"`
	Email       string `json:"email" binding:"omitempty,email,max=255"`
	PhoneNumber string `json:"phoneNumber" binding:"omitempty,max=30"`
	Method      int    `json:"method" binding:"omitempty,min=1,max=2"` // 1=email, 2=sms
	OtpCode     string `json:"otpCode" binding:"omitempty,len=6,numeric"`
	Language    string `json:"language" binding:"omitempty,max=10"`
	Password    string `json:"password" binding:"required,password_medium"`

	// Legacy/internal compatible fields
	VerifyKey  string `json:"verifyKey" binding:"omitempty,email,max=255"`
	VerifyCode string `json:"verifyCode" binding:"omitempty,len=6,numeric"`
}

// VerifyOTPRequest represents an OTP verification request
type VerifyOTPRequest struct {
	Email string `json:"verifyKey" binding:"required,email,max=255"`
	Code  string `json:"verifyCode" binding:"required,len=6,numeric"`
}

// VerifyOTPResponse represents an OTP verification response
type VerifyOTPResponse struct {
	Token   string `json:"token"`
	UserID  int64  `json:"userId,omitempty"`
	Message string `json:"message"`
}

// SetPasswordRequest represents a password setup request
type SetPasswordRequest struct {
	Token       string `json:"token" binding:"required,max=500"`
	NewPassword string `json:"newPassword" binding:"required,password_medium"`
}

// SetPasswordResponse represents a password setup response
type SetPasswordResponse struct {
	UserID  int64  `json:"userId"`
	Message string `json:"message"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	AccessToken           string `json:"accessToken"`
	RefreshToken          string `json:"refreshToken"`
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required,max=500"`
}

// LogoutResponse represents a logout response
type LogoutResponse struct {
	Message string `json:"message"`
}
