package user

import (
	"fmt"
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
)

// User is the aggregate root for user domain
type User struct {
	shared.AggregateRoot

	id            UserID
	email         Email
	password      Password
	nickname      Nickname
	avatar        Avatar
	state         UserState
	authStatus    AuthStatus
	lastLoginTime time.Time
	lastLogoutTime time.Time
	createdAt     time.Time
	updatedAt     time.Time
}

// NewUser creates a new user with required fields
func NewUser(id UserID, email Email, password Password) *User {
	now := time.Now().UTC()
	user := &User{
		id:         id,
		email:      email,
		password:   password,
		state:      UserStateActivated,
		authStatus: AuthStatusNotAuthenticated,
		createdAt:  now,
		updatedAt:  now,
	}

	// Add domain event
	user.AddEvent(NewUserCreatedEvent(user))

	return user
}

// Reconstitute creates a user from persisted data (no events)
func Reconstitute(
	id UserID,
	email Email,
	password Password,
	nickname Nickname,
	avatar Avatar,
	state UserState,
	authStatus AuthStatus,
	lastLoginTime time.Time,
	lastLogoutTime time.Time,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:             id,
		email:          email,
		password:       password,
		nickname:       nickname,
		avatar:         avatar,
		state:          state,
		authStatus:     authStatus,
		lastLoginTime:  lastLoginTime,
		lastLogoutTime: lastLogoutTime,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
	}
}

// Getters
func (u *User) ID() UserID            { return u.id }
func (u *User) Email() Email          { return u.email }
func (u *User) Password() Password    { return u.password }
func (u *User) Nickname() Nickname    { return u.nickname }
func (u *User) Avatar() Avatar        { return u.avatar }
func (u *User) State() UserState      { return u.state }
func (u *User) AuthStatus() AuthStatus { return u.authStatus }
func (u *User) LastLoginTime() time.Time  { return u.lastLoginTime }
func (u *User) LastLogoutTime() time.Time { return u.lastLogoutTime }
func (u *User) CreatedAt() time.Time  { return u.createdAt }
func (u *User) UpdatedAt() time.Time  { return u.updatedAt }

// Business Methods

// CanLogin checks if user can perform login
func (u *User) CanLogin() error {
	if u.state.IsLocked() {
		return ErrAccountLocked
	}
	if !u.state.IsActivated() {
		return ErrAccountNotActive
	}
	return nil
}

// RecordLogin updates login timestamp
func (u *User) RecordLogin() {
	u.lastLoginTime = time.Now().UTC()
	u.updatedAt = time.Now().UTC()
	u.AddEvent(NewUserLoggedInEvent(u))
}

// RecordLogout updates logout timestamp
func (u *User) RecordLogout() {
	u.lastLogoutTime = time.Now().UTC()
	u.updatedAt = time.Now().UTC()
	u.AddEvent(NewUserLoggedOutEvent(u))
}

// UpdateProfile updates user profile information
func (u *User) UpdateProfile(nickname Nickname, avatar Avatar) {
	u.nickname = nickname
	u.avatar = avatar
	u.updatedAt = time.Now().UTC()
	u.AddEvent(NewUserProfileUpdatedEvent(u))
}

// UpdatePassword changes the user's password
func (u *User) UpdatePassword(password Password) {
	u.password = password
	u.updatedAt = time.Now().UTC()
	u.AddEvent(NewUserPasswordChangedEvent(u))
}

// Activate activates the user account
func (u *User) Activate() error {
	if u.state.IsActivated() {
		return nil // Already activated
	}
	u.state = UserStateActivated
	u.updatedAt = time.Now().UTC()
	u.AddEvent(NewUserActivatedEvent(u))
	return nil
}

// Lock locks the user account
func (u *User) Lock() {
	u.state = UserStateLocked
	u.updatedAt = time.Now().UTC()
	u.AddEvent(NewUserLockedEvent(u))
}

// Unlock unlocks the user account
func (u *User) Unlock() {
	if u.state.IsLocked() {
		u.state = UserStateActivated
		u.updatedAt = time.Now().UTC()
		u.AddEvent(NewUserUnlockedEvent(u))
	}
}

// SetDefaultNickname sets a default nickname if not provided
func (u *User) SetDefaultNickname() {
	if u.nickname.IsEmpty() {
		nickname, _ := NewNickname(fmt.Sprintf("user_%d", u.id.Value()))
		u.nickname = nickname
	}
}

// VerifyPassword checks if the provided password matches
func (u *User) VerifyPassword(hasher PasswordHasher, rawPassword string) bool {
	return hasher.Verify(rawPassword, u.password.Salt(), u.password.Hash())
}

// PasswordHasher interface for password operations
type PasswordHasher interface {
	Hash(password string) (hash string, salt string, err error)
	Verify(password, salt, hash string) bool
}
