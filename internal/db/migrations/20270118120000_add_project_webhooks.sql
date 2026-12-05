-- +goose Up
-- +goose StatementBegin
-- addresses a project tells of what happens in it, the secret is kept encrypted because what is sent is signed with it
CREATE TABLE thunderdome.project_webhook (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    url VARCHAR(2048) NOT NULL,
    secret TEXT NOT NULL,
    secret_version INTEGER NOT NULL,
    events TEXT[] NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    disabled_reason VARCHAR(16) NOT NULL DEFAULT '',
    failing_since TIMESTAMPTZ,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_webhook_project_id ON thunderdome.project_webhook(project_id);

-- what is to be sent to an endpoint, the payload is kept as it was when the event happened
CREATE TABLE thunderdome.project_webhook_delivery (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id UUID NOT NULL REFERENCES thunderdome.project_webhook(id) ON DELETE CASCADE,
    event VARCHAR(32) NOT NULL,
    payload JSONB NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_attempt_at TIMESTAMPTZ,
    last_status INTEGER NOT NULL DEFAULT 0,
    last_error VARCHAR(255) NOT NULL DEFAULT '',
    delivered_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_webhook_delivery_pending ON thunderdome.project_webhook_delivery(next_attempt_at)
    WHERE delivered_at IS NULL AND failed_at IS NULL;
CREATE INDEX idx_project_webhook_delivery_webhook ON thunderdome.project_webhook_delivery(webhook_id, created_at DESC);
CREATE INDEX idx_project_webhook_delivery_created ON thunderdome.project_webhook_delivery(created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_webhook_delivery;
DROP TABLE thunderdome.project_webhook;
-- +goose StatementEnd
