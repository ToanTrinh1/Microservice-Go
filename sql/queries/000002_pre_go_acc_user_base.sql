-- name: GetOneUserInfo :one
SELECT user_id, user_account, user_password, user_salt
FROM "pre_go_acc_user_base"
WHERE user_account = $1;

-- name: GetOneUserInfoAdmin :one
SELECT user_id, user_account, user_password, user_salt, user_login_time, user_logout_time, user_login_ip, user_created_at, user_updated_at
FROM "pre_go_acc_user_base"
WHERE user_account = $1;

-- name: CheckUserBaseExists :one
SELECT COUNT(*) as count
FROM "pre_go_acc_user_base"
WHERE user_account = $1;

-- name: AddUserBase :one
INSERT INTO "pre_go_acc_user_base" (
    user_account,
    user_password,
    user_salt,
    user_created_at,
    user_updated_at
) VALUES (
    $1, $2, $3, NOW(), NOW()
)
RETURNING user_id;

-- name: LoginUserBase :exec
UPDATE "pre_go_acc_user_base"
SET user_login_time = NOW(),
    user_login_ip = $1,
    user_updated_at = NOW()
WHERE user_account = $2 AND user_password = $3;

-- name: LogoutUserBase :exec
UPDATE "pre_go_acc_user_base"
SET user_logout_time = NOW(),
    user_updated_at = NOW()
WHERE user_account = $1;

-- name: GetUserById :one
SELECT user_id, user_account, user_password, user_salt, user_login_time, user_logout_time, user_login_ip, user_created_at, user_updated_at
FROM "pre_go_acc_user_base"
WHERE user_id = $1;

-- name: UpdateUserPassword :exec
UPDATE "pre_go_acc_user_base"
SET user_password = $1,
    user_salt = $2,
    user_updated_at = NOW()
WHERE user_account = $3;

-- name: UpdateUserPasswordById :exec
UPDATE "pre_go_acc_user_base"
SET user_password = $1,
    user_salt = $2,
    user_updated_at = NOW()
WHERE user_id = $3;

-- name: DeleteUserByAccount :exec
DELETE FROM "pre_go_acc_user_base"
WHERE user_account = $1;

-- name: DeleteUserById :exec
DELETE FROM "pre_go_acc_user_base"
WHERE user_id = $1;

-- name: GetAllUsers :many
SELECT user_id, user_account, user_login_time, user_logout_time, user_login_ip, user_created_at, user_updated_at
FROM "pre_go_acc_user_base"
ORDER BY user_created_at DESC;

-- name: CountTotalUsers :one
SELECT COUNT(*) as total
FROM "pre_go_acc_user_base";

-- name: GetRecentActiveUsers :many
SELECT user_id, user_account, user_login_time, user_login_ip
FROM "pre_go_acc_user_base"
WHERE user_login_time IS NOT NULL
ORDER BY user_login_time DESC
LIMIT $1;

-- name: GetUsersByLoginTimeRange :many
SELECT user_id, user_account, user_login_time, user_logout_time, user_login_ip
FROM "pre_go_acc_user_base"
WHERE user_login_time BETWEEN $1 AND $2
ORDER BY user_login_time DESC;

-- name: GetUserByAccount :one
SELECT user_id, user_account, user_password, user_salt, user_login_time, user_logout_time, user_login_ip, user_created_at, user_updated_at
FROM "pre_go_acc_user_base"
WHERE user_account = $1;

-- name: UpdateUserLoginTime :exec
UPDATE "pre_go_acc_user_base"
SET user_login_time = $1,
    user_updated_at = NOW()
WHERE user_id = $2;

-- name: NextUserBaseID :one
SELECT nextval('pre_go_acc_user_base_user_id_seq')::bigint AS next_id;

-- name: UpsertUserBase :one
INSERT INTO "pre_go_acc_user_base" (
    user_account,
    user_password,
    user_salt,
    user_created_at,
    user_updated_at
) VALUES (
    $1, $2, $3, NOW(), NOW()
)
ON CONFLICT (user_account) DO UPDATE SET
    user_password = EXCLUDED.user_password,
    user_salt = EXCLUDED.user_salt,
    user_updated_at = NOW()
RETURNING user_id;

-- name: GetUserWithInfoById :one
SELECT
    b.user_id, b.user_account, b.user_password, b.user_salt,
    b.user_login_time, b.user_logout_time,
    i.user_nickname, i.user_avatar, i.user_state,
    i.user_is_authentication,
    i.created_at, i.updated_at
FROM "pre_go_acc_user_base" b
JOIN pre_go_acc_user_info i ON i.user_id = b.user_id
WHERE b.user_id = $1;

-- name: GetUserWithInfoByAccount :one
SELECT
    b.user_id, b.user_account, b.user_password, b.user_salt,
    b.user_login_time, b.user_logout_time,
    i.user_nickname, i.user_avatar, i.user_state,
    i.user_is_authentication,
    i.created_at, i.updated_at
FROM "pre_go_acc_user_base" b
JOIN pre_go_acc_user_info i ON i.user_id = b.user_id
WHERE b.user_account = $1;
