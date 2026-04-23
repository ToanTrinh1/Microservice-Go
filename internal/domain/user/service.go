package user

import (
	"context"
	"fmt"
)

// Service provides domain operations for users
type Service struct {
	repo           Repository
	passwordHasher PasswordHasher
}

// NewService creates a new user domain service
func NewService(
	repo Repository,
	passwordHasher PasswordHasher,
) *Service {
	return &Service{
		repo:           repo,
		passwordHasher: passwordHasher,
	}
}

// CreateUser creates a new user with email and password
func (s *Service) CreateUser(ctx context.Context, email Email, rawPassword string) (*User, error) {
	// Validate password strength
	if err := ValidateRawPassword(rawPassword); err != nil {
		return nil, err
	}

	// Check if user already exists
	exists, err := s.repo.Exists(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	// Generate new ID
	id, err := s.repo.NextID(ctx)
	if err != nil {
		return nil, err
	}

	// Hash password
	hash, salt, err := s.passwordHasher.Hash(rawPassword)
	if err != nil {
		return nil, err
	}
	password := NewHashedPassword(hash, salt)

	// Create user aggregate
	user := NewUser(id, email, password)

	// Set default nickname
	nickname, _ := NewNickname(fmt.Sprintf("user_%d", id.Value()))
	user.nickname = nickname

	// Save to repository
	if err := s.repo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// AuthenticateUser verifies credentials and records login
func (s *Service) AuthenticateUser(ctx context.Context, email Email, rawPassword string) (*User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidPassword
	}

	// Check if user can login
	if err := user.CanLogin(); err != nil {
		return nil, err
	}

	// Verify password
	if !user.VerifyPassword(s.passwordHasher, rawPassword) {
		return nil, ErrInvalidPassword
	}

	// Record login
	user.RecordLogin()
	if err := s.repo.UpdateLoginTime(ctx, user.ID()); err != nil {
		// Log error but don't fail the operation
	}

	return user, nil
}

// ChangePassword changes user password
func (s *Service) ChangePassword(ctx context.Context, id UserID, rawPassword string) (*User, error) {
	// Validate password strength
	if err := ValidateRawPassword(rawPassword); err != nil {
		return nil, err
	}

	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Hash new password
	hash, salt, err := s.passwordHasher.Hash(rawPassword)
	if err != nil {
		return nil, err
	}

	password := NewHashedPassword(hash, salt)
	user.UpdatePassword(password)

	if err := s.repo.UpdatePassword(ctx, id, password); err != nil {
		return nil, err
	}

	return user, nil
}
