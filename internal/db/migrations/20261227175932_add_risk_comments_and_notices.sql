-- +goose Up
CREATE TABLE thunderdome.risk_comment (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    risk_id uuid NOT NULL REFERENCES thunderdome.risk(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    parent_id uuid REFERENCES thunderdome.risk_comment(id) ON DELETE CASCADE,
    comment text NOT NULL,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    updated_date timestamptz NOT NULL DEFAULT NOW()
);
CREATE INDEX risk_comment_risk_idx ON thunderdome.risk_comment (risk_id);
CREATE INDEX risk_comment_parent_idx ON thunderdome.risk_comment (parent_id);

CREATE TABLE thunderdome.risk_comment_reaction (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id uuid NOT NULL REFERENCES thunderdome.risk_comment(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction text NOT NULL,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, comment_id, reaction)
);
CREATE INDEX risk_comment_reaction_comment_idx ON thunderdome.risk_comment_reaction (comment_id);

-- the review date a reminder has been sent for, so that each date is reminded once
ALTER TABLE thunderdome.risk ADD COLUMN review_reminded_for date;
CREATE INDEX risk_review_due_idx ON thunderdome.risk (review_date) WHERE closed_at IS NULL;

-- +goose Down
DROP INDEX thunderdome.risk_review_due_idx;
ALTER TABLE thunderdome.risk DROP COLUMN review_reminded_for;
DROP TABLE thunderdome.risk_comment_reaction;
DROP TABLE thunderdome.risk_comment;
