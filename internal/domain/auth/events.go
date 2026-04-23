package auth

import (
	"fmt"

	"github.com/gunk2/go-base/internal/domain/shared"
)

const (
	AggregateType = "Authentication"

	EventOTPGenerated    = "auth.otp_generated"
	EventOTPVerified     = "auth.otp_verified"
	EventTokenGenerated  = "auth.token_generated"
	EventTokenRefreshed  = "auth.token_refreshed"
	EventTokenRevoked    = "auth.token_revoked"
	EventAllTokensRevoked = "auth.all_tokens_revoked"
)

// OTPGeneratedEvent is raised when OTP is generated
type OTPGeneratedEvent struct {
	shared.BaseEvent
	VerificationID int64              `json:"verificationId"`
	Key            string             `json:"key"`
	KeyType        VerificationType   `json:"keyType"`
	OTPCode        string             `json:"otpCode"`
	Purpose        VerificationPurpose `json:"purpose"`
}

func NewOTPGeneratedEvent(v *Verification) *OTPGeneratedEvent {
	return &OTPGeneratedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventOTPGenerated,
			fmt.Sprintf("%d", v.ID().Value()),
			AggregateType,
			nil,
		),
		VerificationID: v.ID().Value(),
		Key:            v.Key().Value(),
		KeyType:        v.Key().Type(),
		OTPCode:        v.OTP().Code(),
		Purpose:        v.Purpose(),
	}
}

// OTPVerifiedEvent is raised when OTP is successfully verified
type OTPVerifiedEvent struct {
	shared.BaseEvent
	VerificationID int64             `json:"verificationId"`
	Key            string            `json:"key"`
	Purpose        VerificationPurpose `json:"purpose"`
}

func NewOTPVerifiedEvent(v *Verification) *OTPVerifiedEvent {
	return &OTPVerifiedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventOTPVerified,
			fmt.Sprintf("%d", v.ID().Value()),
			AggregateType,
			nil,
		),
		VerificationID: v.ID().Value(),
		Key:            v.Key().Value(),
		Purpose:        v.Purpose(),
	}
}

// TokenGeneratedEvent is raised when tokens are generated
type TokenGeneratedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewTokenGeneratedEvent(userID int64) *TokenGeneratedEvent {
	return &TokenGeneratedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventTokenGenerated,
			fmt.Sprintf("%d", userID),
			AggregateType,
			nil,
		),
		UserID: userID,
	}
}

// TokenRefreshedEvent is raised when tokens are refreshed
type TokenRefreshedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewTokenRefreshedEvent(userID int64) *TokenRefreshedEvent {
	return &TokenRefreshedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventTokenRefreshed,
			fmt.Sprintf("%d", userID),
			AggregateType,
			nil,
		),
		UserID: userID,
	}
}

// TokenRevokedEvent is raised when a token is revoked (logout)
type TokenRevokedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewTokenRevokedEvent(userID int64) *TokenRevokedEvent {
	return &TokenRevokedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventTokenRevoked,
			fmt.Sprintf("%d", userID),
			AggregateType,
			nil,
		),
		UserID: userID,
	}
}

// AllTokensRevokedEvent is raised when all tokens are revoked (logout-all)
type AllTokensRevokedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewAllTokensRevokedEvent(userID int64) *AllTokensRevokedEvent {
	return &AllTokensRevokedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventAllTokensRevoked,
			fmt.Sprintf("%d", userID),
			AggregateType,
			nil,
		),
		UserID: userID,
	}
}
