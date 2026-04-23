package auth

import (
	"crypto/rand"
	"math/big"
	"time"
)

// OTP value object
type OTP struct {
	code      string
	expiresAt time.Time
}

// NewOTP generates a new 6-digit OTP with expiration
func NewOTP(ttlMinutes int) OTP {
	code := generateOTPCode()
	return OTP{
		code:      code,
		expiresAt: time.Now().UTC().Add(time.Duration(ttlMinutes) * time.Minute),
	}
}

// NewOTPFromStorage recreates OTP from storage
func NewOTPFromStorage(code string, expiresAt time.Time) OTP {
	return OTP{
		code:      code,
		expiresAt: expiresAt,
	}
}

func (o OTP) Code() string         { return o.code }
func (o OTP) ExpiresAt() time.Time { return o.expiresAt }

func (o OTP) IsExpired() bool {
	return time.Now().UTC().After(o.expiresAt)
}

func (o OTP) Verify(code string) error {
	if o.IsExpired() {
		return ErrOTPExpired
	}
	if o.code != code {
		return ErrInvalidOTP
	}
	return nil
}

func generateOTPCode() string {
	const digits = "0123456789"
	code := make([]byte, 6)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		code[i] = digits[n.Int64()]
	}
	return string(code)
}

// VerificationType represents the type of verification
type VerificationType int

const (
	VerificationTypeEmail VerificationType = 1
	VerificationTypeSMS   VerificationType = 2
)

func (t VerificationType) String() string {
	switch t {
	case VerificationTypeEmail:
		return "email"
	case VerificationTypeSMS:
		return "sms"
	default:
		return "unknown"
	}
}

func (t VerificationType) IsValid() bool {
	return t == VerificationTypeEmail || t == VerificationTypeSMS
}

// VerificationPurpose represents the purpose of verification
type VerificationPurpose string

const (
	PurposeRegistration   VerificationPurpose = "registration"
	PurposePasswordReset  VerificationPurpose = "password_reset"
	PurposeEmailChange    VerificationPurpose = "email_change"
)

func (p VerificationPurpose) String() string { return string(p) }

// Token types
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

// TokenPair represents access and refresh tokens
type TokenPair struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
}

func NewTokenPair(
	accessToken string,
	refreshToken string,
	accessExpiresAt time.Time,
	refreshExpiresAt time.Time,
) TokenPair {
	return TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshTokenExpiresAt: refreshExpiresAt,
	}
}

// VerificationKey represents the key used for verification (email/phone)
type VerificationKey struct {
	value    string
	keyHash  string
	keyType  VerificationType
}

// NewVerificationKey creates a VerificationKey without a hash (hash set later via NewVerificationKeyWithHash).
func NewVerificationKey(value string, keyType VerificationType) VerificationKey {
	return VerificationKey{
		value:   value,
		keyType: keyType,
	}
}

// NewVerificationKeyWithHash creates a VerificationKey with its hash already computed (immutable).
func NewVerificationKeyWithHash(value string, keyType VerificationType, hash string) VerificationKey {
	return VerificationKey{
		value:   value,
		keyHash: hash,
		keyType: keyType,
	}
}

func (k VerificationKey) Value() string          { return k.value }
func (k VerificationKey) Hash() string           { return k.keyHash }
func (k VerificationKey) Type() VerificationType { return k.keyType }
