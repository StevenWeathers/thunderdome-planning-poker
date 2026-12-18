-- +goose Up
-- the regular conversation between two people of an organization. Accounts that go leave what they wrote unnamed.
CREATE TABLE IF NOT EXISTS thunderdome.one_on_one (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    first_user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    second_user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    -- who asked, while it waits for the other to agree
    requested_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    -- reporting lasts as long as the link between them, agreed as long as they are both members
    basis VARCHAR(10) NOT NULL,
    status VARCHAR(10) NOT NULL DEFAULT 'active',
    frequency VARCHAR(10) NOT NULL DEFAULT '',
    -- when the two last agreed: a reporting link ending between them after this ends what they agreed
    agreed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (basis IN ('reporting', 'agreed')),
    CHECK (status IN ('requested', 'active')),
    CHECK (frequency IN ('', 'weekly', 'biweekly', 'monthly'))
);
CREATE UNIQUE INDEX IF NOT EXISTS one_on_one_pair_idx ON thunderdome.one_on_one
    (organization_id, LEAST(first_user_id, second_user_id), GREATEST(first_user_id, second_user_id))
    WHERE first_user_id IS NOT NULL AND second_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS one_on_one_first_idx ON thunderdome.one_on_one (first_user_id);
CREATE INDEX IF NOT EXISTS one_on_one_second_idx ON thunderdome.one_on_one (second_user_id);

CREATE TABLE IF NOT EXISTS thunderdome.one_on_one_meeting (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    one_on_one_id UUID NOT NULL REFERENCES thunderdome.one_on_one(id) ON DELETE CASCADE,
    meeting_date DATE NOT NULL,
    closed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS one_on_one_meeting_open_idx ON thunderdome.one_on_one_meeting (one_on_one_id)
    WHERE closed_at IS NULL;
CREATE INDEX IF NOT EXISTS one_on_one_meeting_idx ON thunderdome.one_on_one_meeting (one_on_one_id, created_at DESC);

CREATE TABLE IF NOT EXISTS thunderdome.one_on_one_item (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    meeting_id UUID NOT NULL REFERENCES thunderdome.one_on_one_meeting(id) ON DELETE CASCADE,
    kind VARCHAR(10) NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    author_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    assignee_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    done BOOLEAN NOT NULL DEFAULT FALSE,
    -- a goal, shoutout or piece of feedback brought to talk about, named only to those who can read it
    ref_type VARCHAR(10) NOT NULL DEFAULT '',
    ref_id UUID,
    position BIGSERIAL,
    CHECK (kind IN ('topic', 'action')),
    CHECK (ref_type IN ('', 'goal', 'shoutout', 'feedback'))
);
CREATE INDEX IF NOT EXISTS one_on_one_item_idx ON thunderdome.one_on_one_item (meeting_id, position);

CREATE TABLE IF NOT EXISTS thunderdome.one_on_one_note (
    meeting_id UUID NOT NULL REFERENCES thunderdome.one_on_one_meeting(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (meeting_id, user_id)
);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.one_on_one_note;
DROP TABLE IF EXISTS thunderdome.one_on_one_item;
DROP TABLE IF EXISTS thunderdome.one_on_one_meeting;
DROP TABLE IF EXISTS thunderdome.one_on_one;
