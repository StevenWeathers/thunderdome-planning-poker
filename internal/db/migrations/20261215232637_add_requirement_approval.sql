-- +goose Up
-- +goose StatementBegin
-- whether the project asks for sign off of its requirements, which is off until a project admin turns it on
ALTER TABLE thunderdome.project ADD COLUMN requirement_approval BOOLEAN NOT NULL DEFAULT FALSE;

-- who must sign off a requirement. A requirement with no reviewers has no approval to ask for.
CREATE TABLE thunderdome.project_item_approval_reviewer (
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (item_id, user_id)
);

CREATE INDEX idx_project_item_approval_reviewer_user ON thunderdome.project_item_approval_reviewer (user_id);

-- every decision, kept as history, on the version of the requirement it was made on. The length of the title and
-- description then is kept to tell how far a later edit went.
CREATE TABLE thunderdome.project_item_approval_decision (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    version INTEGER NOT NULL,
    content_length INTEGER NOT NULL,
    decision TEXT NOT NULL CONSTRAINT project_item_approval_decision_check CHECK (decision IN ('approved', 'changes_requested')),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_approval_decision_item ON thunderdome.project_item_approval_decision (item_id, created_at);

ALTER TABLE thunderdome.project_item
    -- all reviewers, or at least approval_min of them
    ADD COLUMN approval_rule TEXT NOT NULL DEFAULT 'all' CONSTRAINT project_item_approval_rule_check CHECK (approval_rule IN ('all', 'min')),
    ADD COLUMN approval_min INTEGER NOT NULL DEFAULT 1 CONSTRAINT project_item_approval_min_check CHECK (approval_min BETWEEN 1 AND 20),
    -- a save changing the title and description by no more than this many characters leaves decisions as they are,
    -- 0 is any change
    ADD COLUMN approval_tolerance INTEGER NOT NULL DEFAULT 0 CONSTRAINT project_item_approval_tolerance_check CHECK (approval_tolerance BETWEEN 0 AND 10000),
    -- whether sign off has been asked of the reviewers, without which the requirement is a draft
    ADD COLUMN approval_requested BOOLEAN NOT NULL DEFAULT FALSE,
    -- counts the saves that changed the title or description, which decisions are made on
    ADD COLUMN approval_version INTEGER NOT NULL DEFAULT 1,
    -- empty without reviewers, else draft, in_review, approved or changes_requested. Kept up to date as it changes
    ADD COLUMN approval_status TEXT NOT NULL DEFAULT '',
    -- whether a decision was made on a version that has been changed since
    ADD COLUMN approval_changed BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX idx_project_item_approval_status ON thunderdome.project_item (project_id, approval_status) WHERE approval_status <> '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS thunderdome.idx_project_item_approval_status;
ALTER TABLE thunderdome.project_item
    DROP COLUMN approval_changed,
    DROP COLUMN approval_status,
    DROP COLUMN approval_version,
    DROP COLUMN approval_requested,
    DROP COLUMN approval_tolerance,
    DROP COLUMN approval_min,
    DROP COLUMN approval_rule;
DROP TABLE thunderdome.project_item_approval_decision;
DROP TABLE thunderdome.project_item_approval_reviewer;
ALTER TABLE thunderdome.project DROP COLUMN requirement_approval;
-- +goose StatementEnd
