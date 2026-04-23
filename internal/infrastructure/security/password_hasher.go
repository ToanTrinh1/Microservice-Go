package security

import (
	"crypto/sha512"
	"encoding/hex"

	"github.com/gunk2/go-base/internal/domain/user"
	"golang.org/x/crypto/bcrypt"
)

// PasswordHasher implements user.PasswordHasher using bcrypt
type PasswordHasher struct {
	cost int
}

// NewPasswordHasher creates a new password hasher
func NewPasswordHasher() *PasswordHasher {
	return &PasswordHasher{cost: bcrypt.DefaultCost}
}

// Hash creates a bcrypt hash of the password.
// The salt is embedded in the bcrypt hash, so the returned salt is empty.
func (h *PasswordHasher) Hash(password string) (hash string, salt string, err error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", "", err
	}
	return string(hashed), "", nil
}

// Verify verifies a password against hash and salt.
// For bcrypt, salt is embedded in the hash so the salt parameter is ignored.
// Also supports legacy SHA-512 verification for existing passwords (non-empty salt).
func (h *PasswordHasher) Verify(password, salt, hash string) bool {
	if salt == "" {
		// bcrypt hash — salt is embedded
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
	}
	// Legacy SHA-512 fallback for existing passwords
	return legacySHA512Verify(password, salt, hash)
}

// legacySHA512Verify checks passwords hashed with the old SHA-512+salt scheme
func legacySHA512Verify(password, salt, hash string) bool {
	hasher := sha512.New()
	hasher.Write([]byte(password + salt))
	computed := hex.EncodeToString(hasher.Sum(nil))
	return computed == hash
}

// Ensure PasswordHasher implements user.PasswordHasher
var _ user.PasswordHasher = (*PasswordHasher)(nil)
