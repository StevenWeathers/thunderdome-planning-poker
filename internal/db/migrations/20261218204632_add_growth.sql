-- +goose Up
-- Where people stand against their organization's competencies, and what they plan to work on

CREATE TABLE IF NOT EXISTS thunderdome.growth_rating (
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    competency_id UUID NOT NULL REFERENCES thunderdome.competency(id) ON DELETE CASCADE,
    -- the person's own, or that of someone they report to
    kind VARCHAR(4) NOT NULL CHECK (kind IN ('self', 'lead')),
    level SMALLINT NOT NULL CHECK (level > 0),
    rater_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, competency_id, kind)
);

CREATE INDEX IF NOT EXISTS growth_rating_competency_idx ON thunderdome.growth_rating (competency_id);

CREATE TABLE IF NOT EXISTS thunderdome.growth_action (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    competency_id UUID REFERENCES thunderdome.competency(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    note VARCHAR(2000) NOT NULL DEFAULT '',
    due_date DATE,
    done_at TIMESTAMPTZ,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS growth_action_person_idx ON thunderdome.growth_action (user_id, organization_id);

ALTER TABLE thunderdome.one_on_one_item DROP CONSTRAINT IF EXISTS one_on_one_item_ref_type_check;
ALTER TABLE thunderdome.one_on_one_item ADD CONSTRAINT one_on_one_item_ref_type_check
    CHECK (ref_type IN ('', 'goal', 'shoutout', 'feedback', 'growth'));

-- +goose Down
DELETE FROM thunderdome.one_on_one_item WHERE ref_type = 'growth';
ALTER TABLE thunderdome.one_on_one_item DROP CONSTRAINT IF EXISTS one_on_one_item_ref_type_check;
ALTER TABLE thunderdome.one_on_one_item ADD CONSTRAINT one_on_one_item_ref_type_check
    CHECK (ref_type IN ('', 'goal', 'shoutout', 'feedback'));
DROP TABLE IF EXISTS thunderdome.growth_action;
DROP TABLE IF EXISTS thunderdome.growth_rating;
