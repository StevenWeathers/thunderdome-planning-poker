-- +goose Up
-- +goose StatementBegin

-- Instance wide sign in policy, one row. verified_email_enforced_since is when requiring verified emails was first
-- turned on, and NULL until then. A server started with config.auth.email_verification.required sets it once, and it
-- is never moved or cleared, so turning the setting off can't let in for good the accounts that were being refused.
-- Accounts whose credentials predate it keep signing in unverified, so turning it on doesn't lock anyone out.
CREATE TABLE thunderdome.auth_policy (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    verified_email_enforced_since timestamp with time zone
);
INSERT INTO thunderdome.auth_policy (id) VALUES (true);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.auth_policy;

-- +goose StatementEnd
