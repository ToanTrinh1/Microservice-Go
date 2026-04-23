package user

import "context"

// WriteRepository defines write operations (for CQRS command side)
type WriteRepository interface {
	// Save persists a user (create or update)
	Save(ctx context.Context, user *User) error

	// Delete removes a user
	Delete(ctx context.Context, id UserID) error

	// UpdateLoginTime updates the last login timestamp
	UpdateLoginTime(ctx context.Context, id UserID) error

	// UpdateProfile updates user profile fields
	UpdateProfile(ctx context.Context, id UserID, nickname Nickname, avatar Avatar) error

	// UpdatePassword updates user password hash and salt
	UpdatePassword(ctx context.Context, id UserID, password Password) error

	// NextID generates a new unique user ID
	NextID(ctx context.Context) (UserID, error)
}

// ReadRepository defines read-only operations (for CQRS query side)
type ReadRepository interface {
	// FindByID retrieves a user by ID
	FindByID(ctx context.Context, id UserID) (*User, error)

	// FindByEmail retrieves a user by email
	FindByEmail(ctx context.Context, email Email) (*User, error)

	// Exists checks if a user with email exists
	Exists(ctx context.Context, email Email) (bool, error)
}

// Repository combines read and write operations
type Repository interface {
	WriteRepository
	ReadRepository
}
