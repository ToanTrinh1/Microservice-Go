package security

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/redis/go-redis/v9"
)

const (
	accessTokenTTL   = 15 * time.Minute
	refreshTokenTTL  = 7 * 24 * time.Hour
	revokedKeyPrefix = "revoked_token:"
	userTokensPrefix = "user_tokens:"
	cleanupInterval  = 5 * time.Minute
)

// JWTTokenManager implements auth.TokenManager using JWT
type JWTTokenManager struct {
	secretKey     []byte
	refreshSecret []byte
	redis         *redis.Client
	revokedTokens map[string]time.Time // fallback for when Redis unavailable
	mu            sync.RWMutex
	stopCleanup   chan struct{}
}

// NewJWTTokenManager creates a new JWT token manager
func NewJWTTokenManager(secretKey, refreshSecret string, redisClient *redis.Client) *JWTTokenManager {
	m := &JWTTokenManager{
		secretKey:     []byte(secretKey),
		refreshSecret: []byte(refreshSecret),
		redis:         redisClient,
		revokedTokens: make(map[string]time.Time),
		stopCleanup:   make(chan struct{}),
	}

	// Start background cleanup for in-memory revoked tokens
	go m.cleanupExpiredTokens()

	return m
}

// jwtClaims represents JWT claims
type jwtClaims struct {
	UserID    int64          `json:"user_id"`
	Email     string         `json:"email"`
	TokenType auth.TokenType `json:"token_type"`
	TokenID   string         `json:"token_id"`
	jwt.RegisteredClaims
}

// GenerateTokenPair creates access and refresh tokens
func (m *JWTTokenManager) GenerateTokenPair(ctx context.Context, userID int64, userEmail string) (auth.TokenPair, error) {
	accessTokenID := uuid.New().String()
	refreshTokenID := uuid.New().String()

	now := time.Now()

	// Create access token
	accessClaims := jwtClaims{
		UserID:    userID,
		Email:     userEmail,
		TokenType: auth.AccessToken,
		TokenID:   accessTokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(m.secretKey)
	if err != nil {
		return auth.TokenPair{}, err
	}

	// Create refresh token
	refreshClaims := jwtClaims{
		UserID:    userID,
		Email:     userEmail,
		TokenType: auth.RefreshToken,
		TokenID:   refreshTokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(refreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(m.refreshSecret)
	if err != nil {
		return auth.TokenPair{}, err
	}

	// Store token IDs in Redis for tracking
	if m.redis != nil {
		userKey := fmt.Sprintf("%s%d", userTokensPrefix, userID)
		m.redis.SAdd(ctx, userKey, accessTokenID, refreshTokenID)
		m.redis.Expire(ctx, userKey, refreshTokenTTL)
	}

	return auth.NewTokenPair(
		accessTokenString,
		refreshTokenString,
		now.Add(accessTokenTTL),
		now.Add(refreshTokenTTL),
	), nil
}

// ValidateToken validates a token by parsing unverified claims first to determine
// the token type, then validating with the correct secret.
func (m *JWTTokenManager) ValidateToken(ctx context.Context, tokenString string) (*auth.TokenClaims, error) {
	secret, err := m.secretForToken(tokenString)
	if err != nil {
		return nil, auth.ErrInvalidToken
	}

	return m.validateTokenWithSecret(ctx, tokenString, secret)
}

// secretForToken parses unverified claims to determine which secret to use
func (m *JWTTokenManager) secretForToken(tokenString string) ([]byte, error) {
	parser := jwt.NewParser()
	token, _, err := parser.ParseUnverified(tokenString, &jwtClaims{})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*jwtClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	switch claims.TokenType {
	case auth.RefreshToken:
		return m.refreshSecret, nil
	default:
		return m.secretKey, nil
	}
}

func (m *JWTTokenManager) validateTokenWithSecret(ctx context.Context, tokenString string, secret []byte) (*auth.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, auth.ErrTokenExpired
		}
		return nil, auth.ErrInvalidToken
	}

	claims, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, auth.ErrInvalidToken
	}

	// Check if token is revoked
	isRevoked, err := m.isTokenRevoked(ctx, claims.TokenID)
	if err != nil {
		return nil, err
	}
	if isRevoked {
		return nil, auth.ErrTokenBlacklisted
	}

	return &auth.TokenClaims{
		UserID:    claims.UserID,
		UserEmail: claims.Email,
		TokenType: claims.TokenType,
		TokenID:   claims.TokenID,
		IssuedAt:  claims.IssuedAt.Time,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

// RefreshTokens generates new token pair from refresh token
func (m *JWTTokenManager) RefreshTokens(ctx context.Context, refreshToken string) (auth.TokenPair, error) {
	claims, err := m.validateTokenWithSecret(ctx, refreshToken, m.refreshSecret)
	if err != nil {
		return auth.TokenPair{}, err
	}

	if claims.TokenType != auth.RefreshToken {
		return auth.TokenPair{}, auth.ErrInvalidToken
	}

	// Revoke old refresh token
	if err := m.RevokeToken(ctx, refreshToken); err != nil {
		return auth.TokenPair{}, err
	}

	// Generate new token pair
	return m.GenerateTokenPair(ctx, claims.UserID, claims.UserEmail)
}

// RevokeToken invalidates a single token
func (m *JWTTokenManager) RevokeToken(ctx context.Context, tokenString string) error {
	// Parse unverified claims to get token ID and expiry
	parser := jwt.NewParser()
	token, _, err := parser.ParseUnverified(tokenString, &jwtClaims{})
	if err != nil {
		return auth.ErrInvalidToken
	}

	claims, ok := token.Claims.(*jwtClaims)
	if !ok {
		return auth.ErrInvalidToken
	}

	// Store in Redis
	if m.redis != nil {
		key := revokedKeyPrefix + claims.TokenID
		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl > 0 {
			return m.redis.SetEx(ctx, key, "1", ttl).Err()
		}
		return nil
	}

	// Fallback to in-memory
	m.mu.Lock()
	defer m.mu.Unlock()
	m.revokedTokens[claims.TokenID] = claims.ExpiresAt.Time

	return nil
}

// RevokeAllTokens invalidates all tokens for a user
func (m *JWTTokenManager) RevokeAllTokens(ctx context.Context, userID int64) error {
	if m.redis == nil {
		return nil
	}

	userKey := fmt.Sprintf("%s%d", userTokensPrefix, userID)
	tokenIDs, err := m.redis.SMembers(ctx, userKey).Result()
	if err != nil {
		return err
	}

	// Revoke each token
	for _, tokenID := range tokenIDs {
		key := revokedKeyPrefix + tokenID
		m.redis.SetEx(ctx, key, "1", refreshTokenTTL)
	}

	// Clear user's token set
	return m.redis.Del(ctx, userKey).Err()
}

// Stop stops the background cleanup goroutine
func (m *JWTTokenManager) Stop() {
	close(m.stopCleanup)
}

func (m *JWTTokenManager) isTokenRevoked(ctx context.Context, tokenID string) (bool, error) {
	if m.redis != nil {
		key := revokedKeyPrefix + tokenID
		result, err := m.redis.Exists(ctx, key).Result()
		if err != nil {
			return false, err
		}
		return result > 0, nil
	}

	// Fallback to in-memory
	m.mu.RLock()
	defer m.mu.RUnlock()

	expiry, exists := m.revokedTokens[tokenID]
	if !exists {
		return false, nil
	}

	if time.Now().After(expiry) {
		return false, nil
	}

	return true, nil
}

// cleanupExpiredTokens periodically removes expired entries from the in-memory revoked tokens map
func (m *JWTTokenManager) cleanupExpiredTokens() {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.mu.Lock()
			now := time.Now()
			for tokenID, expiry := range m.revokedTokens {
				if now.After(expiry) {
					delete(m.revokedTokens, tokenID)
				}
			}
			m.mu.Unlock()
		case <-m.stopCleanup:
			return
		}
	}
}

// Ensure JWTTokenManager implements auth.TokenManager
var _ auth.TokenManager = (*JWTTokenManager)(nil)
