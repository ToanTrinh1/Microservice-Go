package user

import (
	"fmt"

	"github.com/gunk2/go-base/internal/domain/shared"
)

const (
	AggregateType = "User"

	EventUserCreated         = "user.created"
	EventUserLoggedIn        = "user.logged_in"
	EventUserLoggedOut       = "user.logged_out"
	EventUserProfileUpdated  = "user.profile_updated"
	EventUserPasswordChanged = "user.password_changed"
	EventUserActivated       = "user.activated"
	EventUserLocked          = "user.locked"
	EventUserUnlocked        = "user.unlocked"
)

// UserCreatedEvent is raised when a new user is created
type UserCreatedEvent struct {
	shared.BaseEvent
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
}

func NewUserCreatedEvent(user *User) *UserCreatedEvent {
	return &UserCreatedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserCreated,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
		Email:  user.Email().Value(),
	}
}

// UserLoggedInEvent is raised when user logs in
type UserLoggedInEvent struct {
	shared.BaseEvent
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
}

func NewUserLoggedInEvent(user *User) *UserLoggedInEvent {
	return &UserLoggedInEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserLoggedIn,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
		Email:  user.Email().Value(),
	}
}

// UserLoggedOutEvent is raised when user logs out
type UserLoggedOutEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewUserLoggedOutEvent(user *User) *UserLoggedOutEvent {
	return &UserLoggedOutEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserLoggedOut,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
	}
}

// UserProfileUpdatedEvent is raised when profile is updated
type UserProfileUpdatedEvent struct {
	shared.BaseEvent
	UserID   int64  `json:"userId"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

func NewUserProfileUpdatedEvent(user *User) *UserProfileUpdatedEvent {
	return &UserProfileUpdatedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserProfileUpdated,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID:   user.ID().Value(),
		Nickname: user.Nickname().Value(),
		Avatar:   user.Avatar().URL(),
	}
}

// UserPasswordChangedEvent is raised when password is changed
type UserPasswordChangedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewUserPasswordChangedEvent(user *User) *UserPasswordChangedEvent {
	return &UserPasswordChangedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserPasswordChanged,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
	}
}

// UserActivatedEvent is raised when user is activated
type UserActivatedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewUserActivatedEvent(user *User) *UserActivatedEvent {
	return &UserActivatedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserActivated,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
	}
}

// UserLockedEvent is raised when user is locked
type UserLockedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewUserLockedEvent(user *User) *UserLockedEvent {
	return &UserLockedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserLocked,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
	}
}

// UserUnlockedEvent is raised when user is unlocked
type UserUnlockedEvent struct {
	shared.BaseEvent
	UserID int64 `json:"userId"`
}

func NewUserUnlockedEvent(user *User) *UserUnlockedEvent {
	return &UserUnlockedEvent{
		BaseEvent: shared.NewBaseEvent(
			EventUserUnlocked,
			fmt.Sprintf("%d", user.ID().Value()),
			AggregateType,
			nil,
		),
		UserID: user.ID().Value(),
	}
}
