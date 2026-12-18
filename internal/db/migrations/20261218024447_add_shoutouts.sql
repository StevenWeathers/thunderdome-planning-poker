-- +goose Up
-- public praise, shared with one team, department or organization
CREATE TABLE IF NOT EXISTS thunderdome.shoutout (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    -- kept when the author's account goes, so the recipients don't lose the praise
    author_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    message TEXT NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (num_nonnulls(team_id, department_id, organization_id) = 1)
);
CREATE INDEX IF NOT EXISTS shoutout_team_idx ON thunderdome.shoutout (team_id, created_date DESC)
    WHERE team_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS shoutout_department_idx ON thunderdome.shoutout (department_id, created_date DESC)
    WHERE department_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS shoutout_organization_idx ON thunderdome.shoutout (organization_id, created_date DESC)
    WHERE organization_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS thunderdome.shoutout_recipient (
    shoutout_id UUID NOT NULL REFERENCES thunderdome.shoutout(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- set when the recipient hides their part in it from others
    hidden_date TIMESTAMPTZ,
    PRIMARY KEY (shoutout_id, user_id)
);

CREATE TABLE IF NOT EXISTS thunderdome.shoutout_reaction (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shoutout_id UUID NOT NULL REFERENCES thunderdome.shoutout(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction VARCHAR(32) NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (shoutout_id, user_id, reaction)
);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.shoutout_reaction;
DROP TABLE IF EXISTS thunderdome.shoutout_recipient;
DROP TABLE IF EXISTS thunderdome.shoutout;
