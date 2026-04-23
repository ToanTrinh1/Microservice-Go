-- +goose Up
-- +goose StatementBegin
ALTER TABLE "pre_go_acc_user_verify"
    ADD COLUMN "verify_purpose" VARCHAR(50) NOT NULL DEFAULT 'registration';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "pre_go_acc_user_verify"
    DROP COLUMN IF EXISTS "verify_purpose";
-- +goose StatementEnd
