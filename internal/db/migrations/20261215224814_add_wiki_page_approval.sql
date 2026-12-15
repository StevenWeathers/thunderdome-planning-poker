-- +goose Up
-- +goose StatementBegin

-- who must sign off a wiki page, and how many of them. A page with no reviewers has no approval to ask for.
CREATE TABLE thunderdome.wiki_page_approval_reviewer (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (page_id, user_id)
);

CREATE INDEX wiki_page_approval_reviewer_user_idx ON thunderdome.wiki_page_approval_reviewer (user_id);

-- every decision, kept as history, on the version of the page it was made on
CREATE TABLE thunderdome.wiki_page_approval_decision (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    version INTEGER NOT NULL,
    decision TEXT NOT NULL CONSTRAINT wiki_page_approval_decision_check CHECK (decision IN ('approved', 'changes_requested')),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX wiki_page_approval_decision_page_idx ON thunderdome.wiki_page_approval_decision (page_id, created_at);

ALTER TABLE thunderdome.wiki_page
    -- all reviewers, or at least approval_min of them
    ADD COLUMN approval_rule TEXT NOT NULL DEFAULT 'all' CONSTRAINT wiki_page_approval_rule_check CHECK (approval_rule IN ('all', 'min')),
    ADD COLUMN approval_min INTEGER NOT NULL DEFAULT 1 CONSTRAINT wiki_page_approval_min_check CHECK (approval_min BETWEEN 1 AND 20),
    -- a save changing the text by no more than this many characters leaves decisions as they are, 0 is any save
    ADD COLUMN approval_tolerance INTEGER NOT NULL DEFAULT 0 CONSTRAINT wiki_page_approval_tolerance_check CHECK (approval_tolerance BETWEEN 0 AND 10000),
    -- whether sign off has been asked of the reviewers, without which the page is a draft
    ADD COLUMN approval_requested BOOLEAN NOT NULL DEFAULT FALSE,
    -- empty without reviewers, else draft, in_review, approved or changes_requested. Kept up to date as it changes
    ADD COLUMN approval_status TEXT NOT NULL DEFAULT '',
    -- whether a decision was made on a version that has been changed since
    ADD COLUMN approval_changed BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX wiki_page_approval_status_idx ON thunderdome.wiki_page (wiki_id, approval_status) WHERE approval_status <> '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS thunderdome.wiki_page_approval_status_idx;
ALTER TABLE thunderdome.wiki_page
    DROP COLUMN IF EXISTS approval_changed,
    DROP COLUMN IF EXISTS approval_status,
    DROP COLUMN IF EXISTS approval_requested,
    DROP COLUMN IF EXISTS approval_tolerance,
    DROP COLUMN IF EXISTS approval_min,
    DROP COLUMN IF EXISTS approval_rule;
DROP TABLE IF EXISTS thunderdome.wiki_page_approval_decision;
DROP TABLE IF EXISTS thunderdome.wiki_page_approval_reviewer;

-- +goose StatementEnd
