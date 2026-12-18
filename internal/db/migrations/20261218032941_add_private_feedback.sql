-- +goose Up
-- a private note from one person to another
CREATE TABLE IF NOT EXISTS thunderdome.private_feedback (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- kept when the author's account goes, so the recipient doesn't lose it
    author_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    recipient_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    message TEXT NOT NULL,
    -- whether the recipient asked for it, and what about
    requested BOOLEAN NOT NULL DEFAULT FALSE,
    prompt TEXT NOT NULL DEFAULT '',
    read_date TIMESTAMPTZ,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS private_feedback_recipient_idx ON thunderdome.private_feedback (recipient_id, created_date DESC);
CREATE INDEX IF NOT EXISTS private_feedback_author_idx ON thunderdome.private_feedback (author_id, created_date DESC);

-- a request still waiting for an answer, removed once answered, declined or cancelled
CREATE TABLE IF NOT EXISTS thunderdome.private_feedback_request (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    responder_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    message TEXT NOT NULL DEFAULT '',
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (requester_id, responder_id)
);
CREATE INDEX IF NOT EXISTS private_feedback_request_responder_idx ON thunderdome.private_feedback_request (responder_id);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.private_feedback_request;
DROP TABLE IF EXISTS thunderdome.private_feedback;
