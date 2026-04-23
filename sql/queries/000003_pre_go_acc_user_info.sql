-- name: GetUserInfoById :one
SELECT
    user_id,
    user_account,
    user_nickname,
    user_avatar,
    user_state,
    user_mobile,
    user_gender,
    user_birthday,
    user_email,
    user_is_authentication,
    created_at,
    updated_at
FROM pre_go_acc_user_info
WHERE user_id = $1 LIMIT 1;

-- name: GetUserInfoByAccount :one
SELECT
    user_id,
    user_account,
    user_nickname,
    user_avatar,
    user_state,
    user_mobile,
    user_gender,
    user_birthday,
    user_email,
    user_is_authentication,
    created_at,
    updated_at
FROM pre_go_acc_user_info
WHERE user_account = $1 LIMIT 1;

-- name: GetUserInfoByEmail :one
SELECT
    user_id,
    user_account,
    user_nickname,
    user_avatar,
    user_state,
    user_mobile,
    user_gender,
    user_birthday,
    user_email,
    user_is_authentication,
    created_at,
    updated_at
FROM pre_go_acc_user_info
WHERE user_email = $1 LIMIT 1;

-- name: GetUserInfoList :many
SELECT
    user_id,
    user_account,
    user_nickname,
    user_avatar,
    user_state,
    user_mobile,
    user_gender,
    user_birthday,
    user_email,
    user_is_authentication,
    created_at,
    updated_at
FROM pre_go_acc_user_info
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetUserInfoByIds :many
SELECT
    user_id,
    user_account,
    user_nickname,
    user_avatar,
    user_state,
    user_mobile,
    user_gender,
    user_birthday,
    user_email,
    user_is_authentication,
    created_at,
    updated_at
FROM pre_go_acc_user_info
WHERE user_id = ANY($1::bigint[]);

-- name: FindUserInfo :many
SELECT * FROM pre_go_acc_user_info
WHERE user_account LIKE $1 OR user_nickname LIKE $1;

-- name: ListUserInfo :many
SELECT * FROM pre_go_acc_user_info
LIMIT $1 OFFSET $2;

-- name: CountUserInfo :one
SELECT COUNT(*) FROM pre_go_acc_user_info;

-- name: AddUserInfo :one
INSERT INTO pre_go_acc_user_info (
    user_account, user_nickname, user_avatar, user_state, user_mobile,
    user_gender, user_birthday, user_email, user_is_authentication
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING user_id;

-- name: AddUserInfoWithId :exec
INSERT INTO pre_go_acc_user_info (
    user_id, user_account, user_nickname, user_avatar, user_state, user_mobile,
    user_gender, user_birthday, user_email, user_is_authentication
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: UpdateUserInfo :exec
UPDATE pre_go_acc_user_info
SET
    user_nickname = $2,
    user_avatar = $3,
    user_mobile = $4,
    user_gender = $5,
    user_birthday = $6,
    user_email = $7,
    updated_at = NOW()
WHERE user_id = $1 AND user_is_authentication = 1;

-- name: UpdateUserInfoState :exec
UPDATE pre_go_acc_user_info
SET user_state = $2, updated_at = NOW()
WHERE user_id = $1;

-- name: UpdateUserInfoAuthentication :exec
UPDATE pre_go_acc_user_info
SET user_is_authentication = $2, updated_at = NOW()
WHERE user_id = $1;

-- name: UpdateUserInfoAvatar :exec
UPDATE pre_go_acc_user_info
SET user_avatar = $2, updated_at = NOW()
WHERE user_id = $1;

-- name: UpdateUserInfoNickname :exec
UPDATE pre_go_acc_user_info
SET user_nickname = $2, updated_at = NOW()
WHERE user_id = $1;

-- name: DeleteUserInfo :exec
DELETE FROM pre_go_acc_user_info
WHERE user_id = $1;

-- name: CheckUserInfoExists :one
SELECT COUNT(*) FROM pre_go_acc_user_info
WHERE user_account = $1;

-- name: UpdateUserProfile :exec
UPDATE pre_go_acc_user_info
SET
    user_nickname = COALESCE(NULLIF(sqlc.arg(user_nickname)::text, ''), user_nickname),
    user_avatar = COALESCE(NULLIF(sqlc.arg(user_avatar)::text, ''), user_avatar),
    updated_at = NOW()
WHERE user_id = sqlc.arg(user_id);
