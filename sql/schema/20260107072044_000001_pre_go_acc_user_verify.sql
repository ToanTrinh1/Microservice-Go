-- +goose Up
-- +goose StatementBegin
DROP TABLE IF EXISTS "pre_go_acc_user_verify";
CREATE TABLE "pre_go_acc_user_verify" (
    "verify_id" SERIAL PRIMARY KEY,
    "verify_otp" VARCHAR(6) NOT NULL,
    "verify_key" VARCHAR(255) NOT NULL,
    "verify_key_hash" VARCHAR(255) NOT NULL,
    "verify_type" INT DEFAULT 1,
    "is_verified" INT DEFAULT 0,
    "is_deleted" INT DEFAULT 0,
    "verify_created_at" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    "verify_updated_at" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "unique_user_verify_key" UNIQUE ("verify_key")
);

-- Create index for verify_otp
CREATE INDEX "idx_verify_otp" ON "pre_go_acc_user_verify" ("verify_otp");

-- Create trigger function for auto-updating verify_updated_at
CREATE OR REPLACE FUNCTION update_verify_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.verify_updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update verify_updated_at on UPDATE
CREATE TRIGGER trigger_update_verify_updated_at
    BEFORE UPDATE ON "pre_go_acc_user_verify"
    FOR EACH ROW
    EXECUTE FUNCTION update_verify_updated_at();

COMMENT ON TABLE "pre_go_acc_user_verify" IS 'account_user_verify';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trigger_update_verify_updated_at ON "pre_go_acc_user_verify";
DROP FUNCTION IF EXISTS update_verify_updated_at();
DROP TABLE IF EXISTS "pre_go_acc_user_verify";
-- +goose StatementEnd
