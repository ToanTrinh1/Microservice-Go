package auth

import (
	"context"
	"time"
)

const (
	OTPTTLMinutes = 1 // OTP expires in 1 minute
)

// Service provides authentication domain operations
type Service struct {
	verificationRepo VerificationRepository
	otpStore         OTPStore
	tokenManager     TokenManager
	hashService      HashService
}

// NewService creates a new auth domain service
func NewService(
	verificationRepo VerificationRepository,
	otpStore OTPStore,
	tokenManager TokenManager,
	hashService HashService,
) *Service {
	return &Service{
		verificationRepo: verificationRepo,
		otpStore:         otpStore,
		tokenManager:     tokenManager,
		hashService:      hashService,
	}
}

// InitiateVerification starts a new verification process
func (s *Service) InitiateVerification(
	ctx context.Context,
	key string,
	keyType VerificationType,
	purpose VerificationPurpose,
) (*Verification, error) {
	// Generate verification key with hash
	keyHash := s.hashService.Hash(key)
	verificationKey := NewVerificationKeyWithHash(key, keyType, keyHash)

	// Create verification with OTP
	verification := NewVerification(verificationKey, purpose, OTPTTLMinutes)

	// Store OTP in Redis
	if err := s.otpStore.Store(
		ctx,
		keyHash,
		verification.OTP().Code(),
		time.Duration(OTPTTLMinutes)*time.Minute,
	); err != nil {
		return nil, err
	}

	// Save verification record and get DB-generated ID
	dbID, err := s.verificationRepo.Save(ctx, verification)
	if err != nil {
		return nil, err
	}
	verification.SetID(dbID)

	return verification, nil
}

// VerifyOTP verifies the OTP code
func (s *Service) VerifyOTP(ctx context.Context, key string, code string) (*Verification, error) {
	keyHash := s.hashService.Hash(key)

	// Get OTP from Redis
	storedOTP, err := s.otpStore.Get(ctx, keyHash)
	if err != nil {
		return nil, ErrOTPNotFound
	}

	// Verify code matches
	if storedOTP != code {
		return nil, ErrInvalidOTP
	}

	// Get verification record
	verification, err := s.verificationRepo.FindByKeyHash(ctx, keyHash)
	if err != nil {
		return nil, ErrOTPNotFound
	}

	// Verify and update status
	if err := verification.Verify(code); err != nil {
		return nil, err
	}

	// Update verification status in database
	if err := s.verificationRepo.MarkAsVerified(ctx, keyHash); err != nil {
		return nil, err
	}

	// Delete OTP from Redis
	_ = s.otpStore.Delete(ctx, keyHash)

	return verification, nil
}

// GenerateTokens generates a new token pair for a user
func (s *Service) GenerateTokens(ctx context.Context, userID int64, userEmail string) (TokenPair, error) {
	return s.tokenManager.GenerateTokenPair(ctx, userID, userEmail)
}

// ValidateToken validates a token and returns claims
func (s *Service) ValidateToken(ctx context.Context, token string) (*TokenClaims, error) {
	return s.tokenManager.ValidateToken(ctx, token)
}

// RefreshTokens generates new tokens from a refresh token
func (s *Service) RefreshTokens(ctx context.Context, refreshToken string) (TokenPair, error) {
	// Validate refresh token first
	claims, err := s.tokenManager.ValidateToken(ctx, refreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	if claims.TokenType != RefreshToken {
		return TokenPair{}, ErrInvalidToken
	}

	// Generate new token pair
	return s.tokenManager.RefreshTokens(ctx, refreshToken)
}

// Logout invalidates a single token
func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.tokenManager.ValidateToken(ctx, token)
	if err != nil {
		return err
	}

	return s.tokenManager.RevokeToken(ctx, token)
}

// LogoutAll invalidates all tokens for a user
func (s *Service) LogoutAll(ctx context.Context, userID int64) error {
	return s.tokenManager.RevokeAllTokens(ctx, userID)
}

// GetVerificationByKeyHash retrieves verification by key hash
func (s *Service) GetVerificationByKeyHash(ctx context.Context, keyHash string) (*Verification, error) {
	return s.verificationRepo.FindByKeyHash(ctx, keyHash)
}

// MarkVerificationUsed marks a verification as used by key hash
func (s *Service) MarkVerificationUsed(ctx context.Context, keyHash string) error {
	return s.verificationRepo.MarkAsUsed(ctx, keyHash)
}

// HashKey hashes a key (email/phone)
func (s *Service) HashKey(key string) string {
	return s.hashService.Hash(key)
}
