-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS pre_go_acc_user_info (
    user_id BIGSERIAL PRIMARY KEY,
    user_account VARCHAR(255) NOT NULL,
    user_nickname VARCHAR(255),
    user_avatar VARCHAR(255),
    user_state SMALLINT NOT NULL DEFAULT 2,
    user_mobile VARCHAR(20),
    user_gender SMALLINT DEFAULT 0,
    user_birthday DATE,
    user_email VARCHAR(255),
    user_is_authentication SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE pre_go_acc_user_info IS 'User information table';
COMMENT ON COLUMN pre_go_acc_user_info.user_id IS 'Primary key for user ID';
COMMENT ON COLUMN pre_go_acc_user_info.user_account IS 'Account of the user';
COMMENT ON COLUMN pre_go_acc_user_info.user_nickname IS 'Nickname of the user';
COMMENT ON COLUMN pre_go_acc_user_info.user_avatar IS 'Avatar image URL for the user';
COMMENT ON COLUMN pre_go_acc_user_info.user_state IS 'User state: 0-Locked, 1-Activated, 2-Not Activated';
COMMENT ON COLUMN pre_go_acc_user_info.user_mobile IS 'User mobile phone number';
COMMENT ON COLUMN pre_go_acc_user_info.user_gender IS 'User gender: 0-Secret, 1-Male, 2-Female';
COMMENT ON COLUMN pre_go_acc_user_info.user_birthday IS 'Date of birth';
COMMENT ON COLUMN pre_go_acc_user_info.user_email IS 'Email address';
COMMENT ON COLUMN pre_go_acc_user_info.user_is_authentication IS 'Authentication status: 0-Not Authenticated, 1-Pending, 2-Authenticated';
COMMENT ON COLUMN pre_go_acc_user_info.created_at IS 'Record creation time';
COMMENT ON COLUMN pre_go_acc_user_info.updated_at IS 'Record update time';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS pre_go_acc_user_info;
-- +goose StatementEnd
