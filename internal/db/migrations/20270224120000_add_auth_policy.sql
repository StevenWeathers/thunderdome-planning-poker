-- +goose Up
-- +goose StatementBegin

-- Instance wide sign in policy, one row. verified_email_enforced_since is when requiring verified emails last started,
-- and NULL while it is off. The server sets it from config.auth.email_verification.required when it starts.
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
