-- +goose Up
-- What an organization expects of the people in its roles

CREATE TABLE IF NOT EXISTS thunderdome.competency (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    description VARCHAR(2000) NOT NULL DEFAULT '',
    -- what each level looks like, the first being level 1
    levels JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS competency_name_uidx
    ON thunderdome.competency (organization_id, lower(name));

CREATE TABLE IF NOT EXISTS thunderdome.organization_role_competency (
    role_id UUID NOT NULL REFERENCES thunderdome.organization_role(id) ON DELETE CASCADE,
    competency_id UUID NOT NULL REFERENCES thunderdome.competency(id) ON DELETE CASCADE,
    level SMALLINT NOT NULL CHECK (level > 0),
    PRIMARY KEY (role_id, competency_id)
);

CREATE INDEX IF NOT EXISTS organization_role_competency_competency_idx
    ON thunderdome.organization_role_competency (competency_id);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.organization_role_competency;
DROP TABLE IF EXISTS thunderdome.competency;
