-- +goose Up
-- +goose StatementBegin
-- failed_attempts counts towards the next lockout, lockout_count makes each one longer than the last.
-- A correct passcode clears all three.
ALTER TABLE thunderdome.user_mfa ADD COLUMN IF NOT EXISTS failed_attempts integer NOT NULL DEFAULT 0;
ALTER TABLE thunderdome.user_mfa ADD COLUMN IF NOT EXISTS lockout_count integer NOT NULL DEFAULT 0;
ALTER TABLE thunderdome.user_mfa ADD COLUMN IF NOT EXISTS locked_until timestamp with time zone;
-- sessions still waiting for a passcode were created with the full session lifetime
UPDATE thunderdome.user_session
SET expire_date = LEAST(expire_date, NOW() + INTERVAL '5 minutes')
WHERE disabled;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.user_mfa DROP COLUMN IF EXISTS failed_attempts;
ALTER TABLE thunderdome.user_mfa DROP COLUMN IF EXISTS lockout_count;
ALTER TABLE thunderdome.user_mfa DROP COLUMN IF EXISTS locked_until;
-- +goose StatementEnd
