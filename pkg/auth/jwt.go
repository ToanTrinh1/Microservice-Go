package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrExpiredToken     = errors.New("token has expired")
	ErrTokenBlacklisted = errors.New("token has been revoked")
	ErrInvalidClaims    = errors.New("invalid token claims")
)

// TokenType represents the type of JWT token
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

// Redis key prefixes
const (
	TokenBlacklistPrefix = "token:blacklist:"
	UserTokensPrefix     = "user:tokens:"
	TokenVersionPrefix   = "user:token_version:"
)

// Claims represents the JWT claims structure
type Claims struct {
	UserID       int64     `json:"userId"`
	UserAccount  string    `json:"userAccount"`
	TokenType    TokenType `json:"tokenType"`
	TokenVersion int64     `json:"tokenVersion"`
	jwt.RegisteredClaims
}

// TokenPair represents access and refresh token pair
type TokenPair struct {
	AccessToken           string `json:"accessToken"`
	RefreshToken          string `json:"refreshToken"`
	AccessTokenExpiresAt  int64  `json:"accessTokenExpiresAt"`
	RefreshTokenExpiresAt int64  `json:"refreshTokenExpiresAt"`
}

// JWTManager handles JWT operations
type JWTManager struct {
	secretKey          []byte
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
	issuer             string
	redis              *redis.Client
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(secretKey string, accessExpiryMinutes, refreshExpiryDays int, issuer string, redisClient *redis.Client) *JWTManager {
	return &JWTManager{
		secretKey:          []byte(secretKey),
		accessTokenExpiry:  time.Duration(accessExpiryMinutes) * time.Minute,
		refreshTokenExpiry: time.Duration(refreshExpiryDays) * 24 * time.Hour,
		issuer:             issuer,
		redis:              redisClient,
	}
}

// GenerateTokenPair generates both access and refresh tokens
func (m *JWTManager) GenerateTokenPair(ctx context.Context, userID int64, userAccount string) (*TokenPair, error) {
	// Get or initialize token version for user
	tokenVersion, err := m.getTokenVersion(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get token version: %w", err)
	}

	now := time.Now()
	tokenID := uuid.New().String()

	// Generate access token
	accessTokenExpiry := now.Add(m.accessTokenExpiry)
	accessClaims := &Claims{
		UserID:       userID,
		UserAccount:  userAccount,
		TokenType:    AccessToken,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(accessTokenExpiry),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessToken, err := m.generateToken(accessClaims)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshTokenID := uuid.New().String()
	refreshTokenExpiry := now.Add(m.refreshTokenExpiry)
	refreshClaims := &Claims{
		UserID:       userID,
		UserAccount:  userAccount,
		TokenType:    RefreshToken,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        refreshTokenID,
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(refreshTokenExpiry),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	refreshToken, err := m.generateToken(refreshClaims)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token ID in Redis for tracking
	if err := m.storeUserToken(ctx, userID, refreshTokenID, m.refreshTokenExpiry); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessTokenExpiry.Unix(),
		RefreshTokenExpiresAt: refreshTokenExpiry.Unix(),
	}, nil
}

// ValidateToken validates a JWT token and returns the claims
func (m *JWTManager) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidClaims
	}

	// Check if token is blacklisted
	isBlacklisted, err := m.isTokenBlacklisted(ctx, claims.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check token blacklist: %w", err)
	}
	if isBlacklisted {
		return nil, ErrTokenBlacklisted
	}

	// Check token version (for logout all functionality)
	currentVersion, err := m.getTokenVersion(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get token version: %w", err)
	}
	if claims.TokenVersion < currentVersion {
		return nil, ErrTokenBlacklisted
	}

	return claims, nil
}

// RefreshTokens generates new token pair using refresh token
func (m *JWTManager) RefreshTokens(ctx context.Context, refreshTokenString string) (*TokenPair, error) {
	claims, err := m.ValidateToken(ctx, refreshTokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != RefreshToken {
		return nil, ErrInvalidToken
	}

	// Blacklist the old refresh token
	if err := m.blacklistToken(ctx, claims.ID, m.refreshTokenExpiry); err != nil {
		return nil, fmt.Errorf("failed to blacklist old refresh token: %w", err)
	}

	// Generate new token pair
	return m.GenerateTokenPair(ctx, claims.UserID, claims.UserAccount)
}

// Logout blacklists the current token
func (m *JWTManager) Logout(ctx context.Context, tokenString string) error {
	claims, err := m.ValidateToken(ctx, tokenString)
	if err != nil && !errors.Is(err, ErrTokenBlacklisted) {
		return err
	}

	if claims == nil {
		return nil // Already invalid
	}

	// Blacklist the token
	expiry := time.Until(claims.ExpiresAt.Time)
	if expiry > 0 {
		return m.blacklistToken(ctx, claims.ID, expiry)
	}

	return nil
}

// LogoutAll invalidates all tokens for a user by incrementing token version
func (m *JWTManager) LogoutAll(ctx context.Context, userID int64) error {
	return m.incrementTokenVersion(ctx, userID)
}

// Internal helper methods

func (m *JWTManager) generateToken(claims *Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secretKey)
}

func (m *JWTManager) blacklistToken(ctx context.Context, tokenID string, expiry time.Duration) error {
	key := TokenBlacklistPrefix + tokenID
	return m.redis.Set(ctx, key, "1", expiry).Err()
}

func (m *JWTManager) isTokenBlacklisted(ctx context.Context, tokenID string) (bool, error) {
	key := TokenBlacklistPrefix + tokenID
	result, err := m.redis.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

func (m *JWTManager) storeUserToken(ctx context.Context, userID int64, tokenID string, expiry time.Duration) error {
	key := fmt.Sprintf("%s%d", UserTokensPrefix, userID)
	return m.redis.SAdd(ctx, key, tokenID).Err()
}

func (m *JWTManager) getTokenVersion(ctx context.Context, userID int64) (int64, error) {
	key := fmt.Sprintf("%s%d", TokenVersionPrefix, userID)
	version, err := m.redis.Get(ctx, key).Int64()
	if errors.Is(err, redis.Nil) {
		// Initialize token version
		if err := m.redis.Set(ctx, key, 1, 0).Err(); err != nil {
			return 0, err
		}
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	return version, nil
}

func (m *JWTManager) incrementTokenVersion(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("%s%d", TokenVersionPrefix, userID)
	return m.redis.Incr(ctx, key).Err()
}

// ExtractTokenFromHeader extracts Bearer token from Authorization header
// Accepts both "Bearer <token>" and raw "<token>" formats
func ExtractTokenFromHeader(authHeader string) string {
	if authHeader == "" {
		return ""
	}

	// Check for "Bearer " prefix (case-insensitive)
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}

	// If no "Bearer " prefix, assume it's the raw token (for convenience)
	// Only accept if it looks like a JWT (contains dots)
	if strings.Contains(authHeader, ".") {
		return strings.TrimSpace(authHeader)
	}

	return ""
}
