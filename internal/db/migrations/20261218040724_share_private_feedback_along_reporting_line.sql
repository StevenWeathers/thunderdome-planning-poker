-- +goose Up
-- feedback to a lead about someone linked to them, and the organization the link is in
ALTER TABLE thunderdome.private_feedback
    ADD COLUMN about_id UUID REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    ADD COLUMN about_organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    ADD CONSTRAINT private_feedback_about_check CHECK (num_nonnulls(about_id, about_organization_id) IN (0, 2)),
    -- set when the first lead it was shared with opens it, after which it can't be withdrawn
    ADD COLUMN shared_read_date TIMESTAMPTZ;

ALTER TABLE thunderdome.private_feedback_request
    ADD COLUMN about_id UUID REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    ADD COLUMN about_organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    ADD CONSTRAINT private_feedback_request_about_check CHECK (num_nonnulls(about_id, about_organization_id) IN (0, 2)),
    DROP CONSTRAINT private_feedback_request_requester_id_responder_id_key,
    ADD CONSTRAINT private_feedback_request_unique
        UNIQUE NULLS NOT DISTINCT (requester_id, responder_id, about_id, about_organization_id);

-- who the recipient reported to when the sender shared it with them
CREATE TABLE IF NOT EXISTS thunderdome.private_feedback_share (
    feedback_id UUID NOT NULL REFERENCES thunderdome.private_feedback(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    read_date TIMESTAMPTZ,
    PRIMARY KEY (feedback_id, user_id, organization_id)
);
CREATE INDEX IF NOT EXISTS private_feedback_share_user_idx ON thunderdome.private_feedback_share (user_id);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.private_feedback_share;
DELETE FROM thunderdome.private_feedback_request WHERE about_id IS NOT NULL;
ALTER TABLE thunderdome.private_feedback_request
    DROP CONSTRAINT private_feedback_request_unique,
    DROP CONSTRAINT private_feedback_request_about_check,
    DROP COLUMN about_id,
    DROP COLUMN about_organization_id,
    ADD CONSTRAINT private_feedback_request_requester_id_responder_id_key UNIQUE (requester_id, responder_id);
DELETE FROM thunderdome.private_feedback WHERE about_id IS NOT NULL;
ALTER TABLE thunderdome.private_feedback
    DROP CONSTRAINT private_feedback_about_check,
    DROP COLUMN about_id,
    DROP COLUMN about_organization_id,
    DROP COLUMN shared_read_date;
