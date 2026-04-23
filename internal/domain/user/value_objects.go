package user

import (
	"regexp"
	"strings"
	"unicode"
)

// Email value object
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// NewEmail creates a new Email value object with validation
func NewEmail(value string) (Email, error) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return Email{}, ErrInvalidEmail
	}
	if !emailRegex.MatchString(value) {
		return Email{}, ErrInvalidEmail
	}
	if len(value) > 255 {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: value}, nil
}

func (e Email) String() string { return e.value }
func (e Email) Value() string  { return e.value }
func (e Email) IsEmpty() bool  { return e.value == "" }

func (e Email) Equals(other Email) bool {
	return e.value == other.value
}

// Domain returns the domain part of email
func (e Email) Domain() string {
	parts := strings.Split(e.value, "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

// UserID value object
type UserID struct {
	value int64
}

func NewUserID(value int64) (UserID, error) {
	if value <= 0 {
		return UserID{}, ErrInvalidArgument
	}
	return UserID{value: value}, nil
}

func (id UserID) Value() int64  { return id.value }
func (id UserID) Int64() int64  { return id.value }
func (id UserID) IsEmpty() bool { return id.value == 0 }

func (id UserID) Equals(other UserID) bool {
	return id.value == other.value
}

// UserState value object - represents user account state
type UserState int

const (
	UserStateLocked       UserState = 0
	UserStateActivated    UserState = 1
	UserStateNotActivated UserState = 2
)

func (s UserState) IsLocked() bool       { return s == UserStateLocked }
func (s UserState) IsActivated() bool    { return s == UserStateActivated }
func (s UserState) IsNotActivated() bool { return s == UserStateNotActivated }

func (s UserState) String() string {
	switch s {
	case UserStateLocked:
		return "locked"
	case UserStateActivated:
		return "activated"
	case UserStateNotActivated:
		return "not_activated"
	default:
		return "unknown"
	}
}

func (s UserState) CanLogin() bool {
	return s == UserStateActivated
}

// AuthStatus value object
type AuthStatus int

const (
	AuthStatusNotAuthenticated AuthStatus = 0
	AuthStatusPending          AuthStatus = 1
	AuthStatusAuthenticated    AuthStatus = 2
)

func (s AuthStatus) String() string {
	switch s {
	case AuthStatusNotAuthenticated:
		return "not_authenticated"
	case AuthStatusPending:
		return "pending"
	case AuthStatusAuthenticated:
		return "authenticated"
	default:
		return "unknown"
	}
}

// Password value object
type Password struct {
	hash string
	salt string
}

// ValidateRawPassword checks if a raw password meets strength requirements.
// It does NOT return a Password because hashing must happen in infrastructure.
func ValidateRawPassword(raw string) error {
	if len(raw) < 8 {
		return ErrWeakPassword
	}
	if len(raw) > 128 {
		return ErrWeakPassword
	}
	// Check password strength
	var hasUpper, hasLower bool
	for _, char := range raw {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		}
	}
	if !hasUpper || !hasLower {
		return ErrWeakPassword
	}
	return nil
}

// NewHashedPassword creates a password from pre-hashed values
func NewHashedPassword(hash, salt string) Password {
	return Password{hash: hash, salt: salt}
}

func (p Password) Hash() string  { return p.hash }
func (p Password) Salt() string  { return p.salt }
func (p Password) IsEmpty() bool { return p.hash == "" }

// Nickname value object
type Nickname struct {
	value string
}

func NewNickname(value string) (Nickname, error) {
	value = strings.TrimSpace(value)
	if len(value) > 50 {
		return Nickname{}, ErrInvalidArgument
	}
	return Nickname{value: value}, nil
}

func (n Nickname) String() string { return n.value }
func (n Nickname) Value() string  { return n.value }
func (n Nickname) IsEmpty() bool  { return n.value == "" }

// Avatar value object
type Avatar struct {
	url string
}

var urlRegex = regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)

func NewAvatar(url string) (Avatar, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return Avatar{}, nil // Empty is valid
	}
	if len(url) > 500 {
		return Avatar{}, ErrInvalidArgument
	}
	if !urlRegex.MatchString(url) {
		return Avatar{}, ErrInvalidArgument
	}
	return Avatar{url: url}, nil
}

func (a Avatar) String() string { return a.url }
func (a Avatar) URL() string    { return a.url }
func (a Avatar) IsEmpty() bool  { return a.url == "" }

// ReconstituteEmail creates an Email from trusted DB data without validation.
func ReconstituteEmail(value string) Email {
	return Email{value: value}
}
