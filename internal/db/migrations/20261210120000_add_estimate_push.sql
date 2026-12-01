-- +goose Up
-- +goose StatementBegin
-- connections only read until their owner allows changes
ALTER TABLE thunderdome.integration_connection
    ADD COLUMN access text NOT NULL DEFAULT 'read' CHECK (access IN ('read', 'write'));

ALTER TABLE thunderdome.poker ADD COLUMN send_estimates boolean NOT NULL DEFAULT false;

-- the field chosen for a game's estimates, where a tool has more than one it could be
CREATE TABLE thunderdome.poker_estimate_field (
    poker_id uuid NOT NULL REFERENCES thunderdome.poker(id) ON DELETE CASCADE,
    provider text NOT NULL,
    base_url text NOT NULL,
    container_key text NOT NULL,
    field_id text NOT NULL,
    PRIMARY KEY (poker_id, provider, base_url, container_key)
);

CREATE TABLE thunderdome.integration_job (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    kind text NOT NULL,
    poker_story_id uuid REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    connection_id uuid REFERENCES thunderdome.integration_connection(id) ON DELETE SET NULL,
    payload jsonb NOT NULL,
    state text NOT NULL CHECK (state IN ('pending', 'running', 'sent', 'failed', 'skipped')),
    reason text NOT NULL DEFAULT '',
    detail text NOT NULL DEFAULT '',
    attempts integer NOT NULL DEFAULT 0,
    generation bigint NOT NULL DEFAULT 1,
    run_after timestamp with time zone NOT NULL DEFAULT now(),
    lease_until timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
-- a story has one estimate to send, the latest
CREATE UNIQUE INDEX integration_job_story_idx ON thunderdome.integration_job (kind, poker_story_id);
CREATE INDEX integration_job_due_idx ON thunderdome.integration_job (run_after) WHERE state IN ('pending', 'running');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.integration_job;
DROP TABLE thunderdome.poker_estimate_field;
ALTER TABLE thunderdome.poker DROP COLUMN send_estimates;
ALTER TABLE thunderdome.integration_connection DROP COLUMN access;
-- +goose StatementEnd
