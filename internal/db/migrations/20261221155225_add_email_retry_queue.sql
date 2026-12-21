-- +goose Up
-- +goose StatementBegin
-- emails whose send failed, kept to be tried again. Only what is needed to write the email is kept, never its body.
-- There are no foreign keys, as the account an email is about may be gone by the time it is sent.
CREATE TABLE thunderdome.email_retry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type VARCHAR(40) NOT NULL,
    recipient VARCHAR(320) NOT NULL,
    data JSONB NOT NULL DEFAULT '{}',
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error VARCHAR(500) NOT NULL DEFAULT '',
    last_attempt_date TIMESTAMPTZ,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.email_retry;
-- +goose StatementEnd
