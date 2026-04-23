package auth

import (
	"context"
	"time"
)

// VerificationRepository handles verification persistence
type VerificationRepository interface {
	// Save persists a verification record and returns the DB-generated ID
	Save(ctx context.Context, verification *Verification) (VerificationID, error)

	// FindByID retrieves verification by ID
	FindByID(ctx context.Context, id VerificationID) (*Verification, error)

	// FindByKeyHash retrieves verification by key hash
	FindByKeyHash(ctx context.Context, keyHash string) (*Verification, error)

	// MarkAsVerified marks verification as verified by key hash
	MarkAsVerified(ctx context.Context, keyHash string) error

	// MarkAsUsed marks verification as used/deleted by key hash
	MarkAsUsed(ctx context.Context, keyHash string) error
}

// OTPStore handles temporary OTP storage (Redis)
type OTPStore interface {
	// Store saves OTP with TTL
	Store(ctx context.Context, key string, otp string, ttl time.Duration) error

	// Get retrieves OTP by key
	Get(ctx context.Context, key string) (string, error)

	// Delete removes OTP
	Delete(ctx context.Context, key string) error

	// Exists checks if OTP exists
	Exists(ctx context.Context, key string) (bool, error)
}

// TokenManager handles JWT token operations
type TokenManager interface {
	// GenerateTokenPair creates access and refresh tokens
	GenerateTokenPair(ctx context.Context, userID int64, userEmail string) (TokenPair, error)

	// ValidateToken validates a token and returns claims
	ValidateToken(ctx context.Context, token string) (*TokenClaims, error)

	// RefreshTokens generates new token pair from refresh token
	RefreshTokens(ctx context.Context, refreshToken string) (TokenPair, error)

	// RevokeToken invalidates a single token
	RevokeToken(ctx context.Context, token string) error

	// RevokeAllTokens invalidates all tokens for a user
	RevokeAllTokens(ctx context.Context, userID int64) error
}

// TokenClaims represents the claims in a JWT token
type TokenClaims struct {
	UserID      int64
	UserEmail   string
	TokenType   TokenType
	TokenID     string
	IssuedAt    time.Time
	ExpiresAt   time.Time
}

// HashService provides hashing operations
type HashService interface {
	// Hash creates a hash of the input
	Hash(input string) string

	// HashPassword hashes a password with salt
	HashPassword(password string) (hash string, salt string, err error)

	// VerifyPassword verifies a password against hash and salt
	VerifyPassword(password, salt, hash string) bool
}
