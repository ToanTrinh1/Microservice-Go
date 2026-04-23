-- name: GetInfoOTP :one
SELECT verify_otp, verify_key_hash, verify_key, verify_id
FROM "pre_go_acc_user_verify"
WHERE verify_key_hash = $1 AND is_verified = $2;

-- name: UpdateUserVerificationStatus :exec
UPDATE "pre_go_acc_user_verify"
SET is_verified = $1,
    verify_updated_at = NOW()
WHERE verify_key_hash = $2;

-- name: InsertOTPVerify :one
INSERT INTO "pre_go_acc_user_verify" (
    verify_otp,
    verify_key,
    verify_key_hash,
    verify_type,
    verify_purpose,
    is_verified,
    is_deleted,
    verify_created_at,
    verify_updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
RETURNING verify_id;

-- name: GetInfoOTPByKey :one
SELECT verify_id, verify_otp, verify_key, verify_key_hash, verify_type, verify_purpose, is_verified, is_deleted, verify_created_at, verify_updated_at
FROM "pre_go_acc_user_verify"
WHERE verify_key_hash = $1;

-- name: DeleteOTPByKey :exec
UPDATE "pre_go_acc_user_verify"
SET is_deleted = 1,
    verify_updated_at = NOW()
WHERE verify_key_hash = $1;

-- name: GetAllActiveOTP :many
SELECT verify_id, verify_otp, verify_key, verify_key_hash, verify_type, verify_purpose, is_verified, is_deleted, verify_created_at, verify_updated_at
FROM "pre_go_acc_user_verify"
WHERE is_deleted = 0 AND is_verified = 0;

-- name: VerifyOTPCode :one
SELECT verify_id, verify_otp, verify_key, is_verified
FROM "pre_go_acc_user_verify"
WHERE verify_key_hash = $1
  AND verify_otp = $2
  AND is_verified = 0
  AND is_deleted = 0;
