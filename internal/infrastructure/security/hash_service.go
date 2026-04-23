package security

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/gunk2/go-base/internal/domain/auth"
)

// HashService implements auth.HashService
type HashService struct {
	passwordHasher *PasswordHasher
}

// NewHashService creates a new hash service
func NewHashService() *HashService {
	return &HashService{
		passwordHasher: NewPasswordHasher(),
	}
}

// Hash creates a SHA256 hash of the input
func (s *HashService) Hash(input string) string {
	hasher := sha256.New()
	hasher.Write([]byte(input))
	return hex.EncodeToString(hasher.Sum(nil))
}

// HashPassword hashes a password with salt
func (s *HashService) HashPassword(password string) (hash string, salt string, err error) {
	return s.passwordHasher.Hash(password)
}

// VerifyPassword verifies a password against hash and salt
func (s *HashService) VerifyPassword(password, salt, hash string) bool {
	return s.passwordHasher.Verify(password, salt, hash)
}

// Ensure HashService implements auth.HashService
var _ auth.HashService = (*HashService)(nil)
