-- +goose Up
-- +goose StatementBegin

-- A project's public feedback portal, off until its admins turn it on. The slug is its public address.
CREATE TABLE thunderdome.feedback_portal (
    project_id UUID PRIMARY KEY REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    slug VARCHAR(40) NOT NULL,
    title VARCHAR(100) NOT NULL DEFAULT '',
    description VARCHAR(1000) NOT NULL DEFAULT '',
    moderate BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX feedback_portal_slug_unique ON thunderdome.feedback_portal (LOWER(slug));

CREATE TABLE thunderdome.feedback_category (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name VARCHAR(40) NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX feedback_category_name_unique ON thunderdome.feedback_category (project_id, LOWER(name));

-- What people asked for. state is pending while it waits to be approved, open or closed (still shown, but no longer
-- voted on) and merged once it was folded into another post. status is what the project says is happening to it, and
-- follows the work item or release it is linked to.
CREATE TABLE thunderdome.feedback_post (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    category_id UUID REFERENCES thunderdome.feedback_category(id) ON DELETE SET NULL,
    title VARCHAR(120) NOT NULL,
    body VARCHAR(2000) NOT NULL DEFAULT '',
    state VARCHAR(10) NOT NULL DEFAULT 'pending'
        CONSTRAINT check_feedback_post_state CHECK (state IN ('pending', 'open', 'closed', 'merged')),
    status VARCHAR(20) NOT NULL DEFAULT 'under_review'
        CONSTRAINT check_feedback_post_status CHECK (
            status IN ('under_review', 'planned', 'in_progress', 'shipped', 'declined')
        ),
    author_name VARCHAR(60) NOT NULL DEFAULT '',
    author_email VARCHAR(254),
    author_user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    vote_count INTEGER NOT NULL DEFAULT 0,
    item_id UUID REFERENCES thunderdome.project_item(id) ON DELETE SET NULL,
    release_id UUID REFERENCES thunderdome.project_release(id) ON DELETE SET NULL,
    merged_into_id UUID REFERENCES thunderdome.feedback_post(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_feedback_post_link CHECK (num_nonnulls(item_id, release_id) <= 1)
);
CREATE INDEX feedback_post_project_idx ON thunderdome.feedback_post (project_id, state, created_at DESC);
CREATE INDEX feedback_post_item_idx ON thunderdome.feedback_post (item_id) WHERE item_id IS NOT NULL;
CREATE INDEX feedback_post_release_idx ON thunderdome.feedback_post (release_id) WHERE release_id IS NOT NULL;

-- One vote per voter and post. The key is the user's ID or the ID the browser made for itself, so an address is never
-- kept just to count a vote.
CREATE TABLE thunderdome.feedback_vote (
    post_id UUID NOT NULL REFERENCES thunderdome.feedback_post(id) ON DELETE CASCADE,
    voter_key VARCHAR(80) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (post_id, voter_key)
);

-- Who is told when a post changes status. The token is in the unsubscribe link of each email.
CREATE TABLE thunderdome.feedback_subscriber (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID NOT NULL REFERENCES thunderdome.feedback_post(id) ON DELETE CASCADE,
    email VARCHAR(254) NOT NULL,
    token VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX feedback_subscriber_email_unique ON thunderdome.feedback_subscriber (post_id, LOWER(email));
CREATE UNIQUE INDEX feedback_subscriber_token_unique ON thunderdome.feedback_subscriber (token);

-- The emails to send about a status change, kept so that a failed one is tried again
CREATE TABLE thunderdome.feedback_notification (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID NOT NULL REFERENCES thunderdome.feedback_post(id) ON DELETE CASCADE,
    email VARCHAR(254) NOT NULL,
    token VARCHAR(64) NOT NULL,
    status VARCHAR(20) NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    last_attempt_at TIMESTAMPTZ,
    last_error TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX feedback_notification_pending_idx ON thunderdome.feedback_notification (created_at)
    WHERE sent_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.feedback_notification;
DROP TABLE IF EXISTS thunderdome.feedback_subscriber;
DROP TABLE IF EXISTS thunderdome.feedback_vote;
DROP TABLE IF EXISTS thunderdome.feedback_post;
DROP TABLE IF EXISTS thunderdome.feedback_category;
DROP TABLE IF EXISTS thunderdome.feedback_portal;

-- +goose StatementEnd
