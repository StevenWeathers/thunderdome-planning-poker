-- +goose Up
-- +goose StatementBegin
-- a live review of what a team finished. Its items are copies, so it stays a record of what was shown.
CREATE TABLE thunderdome.sprint_review (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    sprint_id UUID REFERENCES thunderdome.project_sprint(id) ON DELETE SET NULL,
    name VARCHAR(256) NOT NULL,
    join_code TEXT NOT NULL DEFAULT '',
    facilitator_code TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    current_item_id UUID,
    current_item_started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_date TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX sprint_review_team_idx ON thunderdome.sprint_review (team_id);
CREATE INDEX sprint_review_owner_idx ON thunderdome.sprint_review (owner_id);
CREATE INDEX sprint_review_sprint_idx ON thunderdome.sprint_review (sprint_id);

CREATE TABLE thunderdome.sprint_review_user (
    sprint_review_id UUID NOT NULL REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    active BOOLEAN NOT NULL DEFAULT FALSE,
    abandoned BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (sprint_review_id, user_id)
);
CREATE INDEX sprint_review_user_user_idx ON thunderdome.sprint_review_user (user_id);

CREATE TABLE thunderdome.sprint_review_facilitator (
    sprint_review_id UUID NOT NULL REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    PRIMARY KEY (sprint_review_id, user_id)
);
CREATE INDEX sprint_review_facilitator_user_idx ON thunderdome.sprint_review_facilitator (user_id);

CREATE TABLE thunderdome.project_sprint_review (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    sprint_review_id UUID NOT NULL REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, sprint_review_id)
);
CREATE INDEX project_sprint_review_review_idx ON thunderdome.project_sprint_review (sprint_review_id);

CREATE TABLE thunderdome.sprint_review_item (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sprint_review_id UUID NOT NULL REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    -- the work item it was copied from, only used to link to it and to not add it twice
    project_item_id UUID REFERENCES thunderdome.project_item(id) ON DELETE SET NULL,
    item_key VARCHAR(100) NOT NULL DEFAULT '',
    title VARCHAR(256) NOT NULL,
    item_type VARCHAR(100) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    presenter_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    presenter_name VARCHAR(100) NOT NULL DEFAULT '',
    timebox_minutes INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(10) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'shown', 'skipped')),
    position INTEGER NOT NULL
);
CREATE INDEX sprint_review_item_review_idx ON thunderdome.sprint_review_item (sprint_review_id, position);
CREATE INDEX sprint_review_item_project_item_idx ON thunderdome.sprint_review_item (project_item_id);
ALTER TABLE thunderdome.sprint_review ADD CONSTRAINT sprint_review_current_item_fkey
    FOREIGN KEY (current_item_id) REFERENCES thunderdome.sprint_review_item(id) ON DELETE SET NULL;

-- the work items taken out of a review, which its sprint doesn't add again
CREATE TABLE thunderdome.sprint_review_removed_item (
    sprint_review_id UUID NOT NULL REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    project_item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    PRIMARY KEY (sprint_review_id, project_item_id)
);
CREATE INDEX sprint_review_removed_item_item_idx ON thunderdome.sprint_review_removed_item (project_item_id);

-- feedback without an item is about the review as a whole
CREATE TABLE thunderdome.sprint_review_feedback (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sprint_review_id UUID NOT NULL REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    item_id UUID REFERENCES thunderdome.sprint_review_item(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- a reply names the comment that started the thread
    parent_id UUID REFERENCES thunderdome.sprint_review_feedback(id) ON DELETE CASCADE,
    -- sanitized HTML
    comment TEXT NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_date TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX sprint_review_feedback_review_idx ON thunderdome.sprint_review_feedback (sprint_review_id);
CREATE INDEX sprint_review_feedback_item_idx ON thunderdome.sprint_review_feedback (item_id);
CREATE INDEX sprint_review_feedback_user_idx ON thunderdome.sprint_review_feedback (user_id);
CREATE INDEX sprint_review_feedback_parent_idx ON thunderdome.sprint_review_feedback (parent_id);

CREATE TABLE thunderdome.sprint_review_feedback_reaction (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id UUID NOT NULL REFERENCES thunderdome.sprint_review_feedback(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction VARCHAR(16) NOT NULL,
    UNIQUE (user_id, comment_id, reaction)
);
CREATE INDEX sprint_review_feedback_reaction_comment_idx ON thunderdome.sprint_review_feedback_reaction (comment_id);

ALTER TABLE thunderdome.user_item_email_preference ADD COLUMN sprint_reviews boolean NOT NULL DEFAULT true;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.user_item_email_preference DROP COLUMN IF EXISTS sprint_reviews;
DROP TABLE IF EXISTS thunderdome.sprint_review_feedback_reaction;
DROP TABLE IF EXISTS thunderdome.sprint_review_feedback;
DROP TABLE IF EXISTS thunderdome.project_sprint_review;
DROP TABLE IF EXISTS thunderdome.sprint_review_removed_item;
DROP TABLE IF EXISTS thunderdome.sprint_review_facilitator;
DROP TABLE IF EXISTS thunderdome.sprint_review_user;
ALTER TABLE thunderdome.sprint_review DROP CONSTRAINT IF EXISTS sprint_review_current_item_fkey;
DROP TABLE IF EXISTS thunderdome.sprint_review_item;
DROP TABLE IF EXISTS thunderdome.sprint_review;
-- +goose StatementEnd
