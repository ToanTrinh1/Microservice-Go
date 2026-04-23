package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/gunk2/go-base/internal/database"
	"github.com/gunk2/go-base/internal/domain/auth"
)

// VerificationRepository implements auth.VerificationRepository
type VerificationRepository struct {
	queries *database.Queries
}

// NewVerificationRepository creates a new verification repository
func NewVerificationRepository(queries *database.Queries) *VerificationRepository {
	return &VerificationRepository{
		queries: queries,
	}
}

// queriesFromContext returns queries bound to the current transaction if one exists
func (r *VerificationRepository) queriesFromContext(ctx context.Context) *database.Queries {
	if tx, ok := TxFromContext(ctx); ok {
		return r.queries.WithTx(tx)
	}
	return r.queries
}

// Save persists a verification record and returns the DB-generated ID
func (r *VerificationRepository) Save(ctx context.Context, v *auth.Verification) (auth.VerificationID, error) {
	q := r.queriesFromContext(ctx)
	params := database.InsertOTPVerifyParams{
		VerifyOtp:     v.OTP().Code(),
		VerifyKey:     v.Key().Value(),
		VerifyKeyHash: v.Key().Hash(),
		VerifyType:    sql.NullInt32{Int32: int32(v.Key().Type()), Valid: true},
		VerifyPurpose: v.Purpose().String(),
		IsVerified:    sql.NullInt32{Int32: 0, Valid: true},
		IsDeleted:     sql.NullInt32{Int32: 0, Valid: true},
	}

	dbID, err := q.InsertOTPVerify(ctx, params)
	if err != nil {
		return auth.VerificationID{}, err
	}
	return auth.NewVerificationID(int64(dbID)), nil
}

// FindByID retrieves verification by ID
func (r *VerificationRepository) FindByID(ctx context.Context, id auth.VerificationID) (*auth.Verification, error) {
	// Not directly supported - use FindByKeyHash instead
	return nil, auth.ErrOTPNotFound
}

// FindByKeyHash retrieves verification by key hash
func (r *VerificationRepository) FindByKeyHash(ctx context.Context, keyHash string) (*auth.Verification, error) {
	q := r.queriesFromContext(ctx)
	row, err := q.GetInfoOTPByKey(ctx, keyHash)
	if err != nil {
		return nil, auth.ErrOTPNotFound
	}

	return r.mapToVerification(row)
}

// MarkAsVerified marks verification as verified by key hash
func (r *VerificationRepository) MarkAsVerified(ctx context.Context, keyHash string) error {
	q := r.queriesFromContext(ctx)
	params := database.UpdateUserVerificationStatusParams{
		VerifyKeyHash: keyHash,
		IsVerified:    sql.NullInt32{Int32: 1, Valid: true},
	}
	return q.UpdateUserVerificationStatus(ctx, params)
}

// MarkAsUsed marks verification as used/deleted by key hash
func (r *VerificationRepository) MarkAsUsed(ctx context.Context, keyHash string) error {
	q := r.queriesFromContext(ctx)
	return q.DeleteOTPByKey(ctx, keyHash)
}

func (r *VerificationRepository) mapToVerification(row database.GetInfoOTPByKeyRow) (*auth.Verification, error) {
	id := auth.NewVerificationID(int64(row.VerifyID))

	verifyType := auth.VerificationTypeEmail
	if row.VerifyType.Valid {
		verifyType = auth.VerificationType(row.VerifyType.Int32)
	}

	key := auth.NewVerificationKeyWithHash(row.VerifyKey, verifyType, row.VerifyKeyHash)

	otp := auth.NewOTPFromStorage(row.VerifyOtp, time.Now().Add(time.Minute))

	isVerified := row.IsVerified.Valid && row.IsVerified.Int32 == 1
	isDeleted := row.IsDeleted.Valid && row.IsDeleted.Int32 == 1

	createdAt := time.Now()
	if row.VerifyCreatedAt.Valid {
		createdAt = row.VerifyCreatedAt.Time
	}

	verifiedAt := time.Time{}
	if isVerified && row.VerifyUpdatedAt.Valid {
		verifiedAt = row.VerifyUpdatedAt.Time
	}

	return auth.ReconstituteVerification(
		id,
		key,
		otp,
		auth.VerificationPurpose(row.VerifyPurpose),
		isVerified,
		isDeleted,
		createdAt,
		verifiedAt,
	), nil
}
