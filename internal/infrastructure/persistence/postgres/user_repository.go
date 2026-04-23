package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/gunk2/go-base/internal/database"
	"github.com/gunk2/go-base/internal/domain/user"
)

// UserRepository implements user.Repository using PostgreSQL
type UserRepository struct {
	queries *database.Queries
}

// NewUserRepository creates a new PostgreSQL user repository
func NewUserRepository(queries *database.Queries) *UserRepository {
	return &UserRepository{
		queries: queries,
	}
}

// queriesFromContext returns queries bound to the current transaction if one exists
func (r *UserRepository) queriesFromContext(ctx context.Context) *database.Queries {
	if tx, ok := TxFromContext(ctx); ok {
		return r.queries.WithTx(tx)
	}
	return r.queries
}

// Save persists a user (atomic upsert to prevent race conditions)
func (r *UserRepository) Save(ctx context.Context, u *user.User) error {
	q := r.queriesFromContext(ctx)

	// Upsert user base (INSERT ... ON CONFLICT)
	upsertParams := database.UpsertUserBaseParams{
		UserAccount:  u.Email().Value(),
		UserPassword: u.Password().Hash(),
		UserSalt:     u.Password().Salt(),
	}

	userID, err := q.UpsertUserBase(ctx, upsertParams)
	if err != nil {
		return err
	}

	// Check if user info exists, create or update accordingly
	_, infoErr := q.GetUserInfoById(ctx, int64(userID))
	if infoErr != nil {
		// User info doesn't exist, create it
		infoParams := database.AddUserInfoWithIdParams{
			UserID:               int64(userID),
			UserAccount:          u.Email().Value(),
			UserNickname:         toNullString(u.Nickname().Value()),
			UserAvatar:           toNullString(u.Avatar().URL()),
			UserState:            int16(u.State()),
			UserEmail:            toNullString(u.Email().Value()),
			UserIsAuthentication: int16(u.AuthStatus()),
		}
		return q.AddUserInfoWithId(ctx, infoParams)
	}

	// User info exists, update profile
	profileParams := database.UpdateUserProfileParams{
		UserID:       int64(userID),
		UserNickname: u.Nickname().Value(),
		UserAvatar:   u.Avatar().URL(),
	}
	return q.UpdateUserProfile(ctx, profileParams)
}

// FindByID retrieves a user by ID (single JOIN query)
func (r *UserRepository) FindByID(ctx context.Context, id user.UserID) (*user.User, error) {
	q := r.queriesFromContext(ctx)
	row, err := q.GetUserWithInfoById(ctx, int32(id.Value()))
	if err != nil {
		return nil, user.ErrUserNotFound
	}
	return r.mapJoinedRowToUser(row)
}

// FindByEmail retrieves a user by email (single JOIN query)
func (r *UserRepository) FindByEmail(ctx context.Context, email user.Email) (*user.User, error) {
	q := r.queriesFromContext(ctx)
	row, err := q.GetUserWithInfoByAccount(ctx, email.Value())
	if err != nil {
		return nil, user.ErrUserNotFound
	}
	return r.mapJoinedRowToUser(database.GetUserWithInfoByIdRow(row))
}

// Exists checks if a user with email exists
func (r *UserRepository) Exists(ctx context.Context, email user.Email) (bool, error) {
	q := r.queriesFromContext(ctx)
	count, err := q.CheckUserBaseExists(ctx, email.Value())
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Delete removes a user
func (r *UserRepository) Delete(ctx context.Context, id user.UserID) error {
	q := r.queriesFromContext(ctx)
	if err := q.DeleteUserInfo(ctx, id.Value()); err != nil {
		return err
	}
	return q.DeleteUserById(ctx, int32(id.Value()))
}

// UpdateLoginTime updates the last login timestamp
func (r *UserRepository) UpdateLoginTime(ctx context.Context, id user.UserID) error {
	q := r.queriesFromContext(ctx)
	params := database.UpdateUserLoginTimeParams{
		UserID:        int32(id.Value()),
		UserLoginTime: sql.NullTime{Time: time.Now(), Valid: true},
	}
	return q.UpdateUserLoginTime(ctx, params)
}

// UpdatePassword updates user password hash and salt
func (r *UserRepository) UpdatePassword(ctx context.Context, id user.UserID, password user.Password) error {
	q := r.queriesFromContext(ctx)
	params := database.UpdateUserPasswordByIdParams{
		UserPassword: password.Hash(),
		UserSalt:     password.Salt(),
		UserID:       int32(id.Value()),
	}
	return q.UpdateUserPasswordById(ctx, params)
}

// UpdateProfile updates user profile fields
func (r *UserRepository) UpdateProfile(ctx context.Context, id user.UserID, nickname user.Nickname, avatar user.Avatar) error {
	q := r.queriesFromContext(ctx)
	params := database.UpdateUserProfileParams{
		UserID:       id.Value(),
		UserNickname: nickname.Value(),
		UserAvatar:   avatar.URL(),
	}
	return q.UpdateUserProfile(ctx, params)
}

// NextID generates a new unique user ID from DB sequence
func (r *UserRepository) NextID(ctx context.Context) (user.UserID, error) {
	q := r.queriesFromContext(ctx)
	id, err := q.NextUserBaseID(ctx)
	if err != nil {
		return user.UserID{}, err
	}
	return user.NewUserID(id)
}

// mapJoinedRowToUser converts a JOIN query row to domain user
func (r *UserRepository) mapJoinedRowToUser(row database.GetUserWithInfoByIdRow) (*user.User, error) {
	id, err := user.NewUserID(int64(row.UserID))
	if err != nil {
		return nil, err
	}

	email := user.ReconstituteEmail(row.UserAccount)
	nickname, _ := user.NewNickname(fromNullString(row.UserNickname))
	avatar, _ := user.NewAvatar(fromNullString(row.UserAvatar))
	password := user.NewHashedPassword(row.UserPassword, row.UserSalt)

	return user.Reconstitute(
		id,
		email,
		password,
		nickname,
		avatar,
		user.UserState(row.UserState),
		user.AuthStatus(row.UserIsAuthentication),
		fromNullTime(row.UserLoginTime),
		fromNullTime(row.UserLogoutTime),
		fromNullTime(row.CreatedAt),
		fromNullTime(row.UpdatedAt),
	), nil
}

// Helper functions
func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

func fromNullString(s sql.NullString) string {
	if !s.Valid {
		return ""
	}
	return s.String
}

func fromNullTime(t sql.NullTime) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}
