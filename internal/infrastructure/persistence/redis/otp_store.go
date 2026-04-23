package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/gunk2/go-base/internal/domain/auth"
	"github.com/redis/go-redis/v9"
)

const otpKeyPrefix = "otp:"

// OTPStore implements auth.OTPStore using Redis
type OTPStore struct {
	client *redis.Client
}

// NewOTPStore creates a new Redis OTP store
func NewOTPStore(client *redis.Client) *OTPStore {
	return &OTPStore{
		client: client,
	}
}

// Store saves OTP with TTL
func (s *OTPStore) Store(ctx context.Context, key string, otp string, ttl time.Duration) error {
	redisKey := s.formatKey(key)
	return s.client.SetEx(ctx, redisKey, otp, ttl).Err()
}

// Get retrieves OTP by key
func (s *OTPStore) Get(ctx context.Context, key string) (string, error) {
	redisKey := s.formatKey(key)
	val, err := s.client.Get(ctx, redisKey).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("OTP not found")
	}
	if err != nil {
		return "", err
	}
	return val, nil
}

// Delete removes OTP
func (s *OTPStore) Delete(ctx context.Context, key string) error {
	redisKey := s.formatKey(key)
	return s.client.Del(ctx, redisKey).Err()
}

// Exists checks if OTP exists
func (s *OTPStore) Exists(ctx context.Context, key string) (bool, error) {
	redisKey := s.formatKey(key)
	result, err := s.client.Exists(ctx, redisKey).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

func (s *OTPStore) formatKey(key string) string {
	return otpKeyPrefix + key
}

// Ensure OTPStore implements auth.OTPStore
var _ auth.OTPStore = (*OTPStore)(nil)
