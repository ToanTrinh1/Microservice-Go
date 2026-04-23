-- +goose Up
-- +goose StatementBegin
DROP TABLE IF EXISTS "pre_go_acc_user_base";
CREATE TABLE "pre_go_acc_user_base" (
    "user_id" SERIAL PRIMARY KEY,
    "user_account" VARCHAR(255) NOT NULL,
    "user_password" VARCHAR(255) NOT NULL,
    "user_salt" VARCHAR(255) NOT NULL,
    "user_login_time" TIMESTAMP NULL DEFAULT NULL,
    "user_logout_time" TIMESTAMP NULL DEFAULT NULL,
    "user_login_ip" VARCHAR(45),
    "user_created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "user_updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "unique_user_account" UNIQUE ("user_account")
);

-- Create trigger function for auto-updating user_updated_at
CREATE OR REPLACE FUNCTION update_user_base_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.user_updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update user_updated_at on UPDATE
CREATE TRIGGER trigger_update_user_base_updated_at
    BEFORE UPDATE ON "pre_go_acc_user_base"
    FOR EACH ROW
    EXECUTE FUNCTION update_user_base_updated_at();

-- Create index for better query performance
CREATE INDEX "idx_user_account" ON "pre_go_acc_user_base" ("user_account");
CREATE INDEX "idx_user_login_time" ON "pre_go_acc_user_base" ("user_login_time");

COMMENT ON TABLE "pre_go_acc_user_base" IS 'User account base table';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_id" IS 'User ID';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_account" IS 'User account (used to verify identity)';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_password" IS 'User password';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_salt" IS 'Salt used for password encryption';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_login_time" IS 'Last login time';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_logout_time" IS 'Last logout time';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_login_ip" IS 'Login IP address (45 characters to support IPv6)';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_created_at" IS 'Record creation time';
COMMENT ON COLUMN "pre_go_acc_user_base"."user_updated_at" IS 'Record update time';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trigger_update_user_base_updated_at ON "pre_go_acc_user_base";
DROP FUNCTION IF EXISTS update_user_base_updated_at();
DROP TABLE IF EXISTS "pre_go_acc_user_base";
-- +goose StatementEnd
