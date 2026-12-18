-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.organization_skill (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    category VARCHAR(64) NOT NULL DEFAULT '',
    status VARCHAR(16) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'pending', 'retired')),
    suggested_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- a name waiting for approval is its suggester's alone, so it can't give away what someone else suggested
CREATE UNIQUE INDEX organization_skill_name_idx ON thunderdome.organization_skill (organization_id, lower(name))
    WHERE status <> 'pending';
CREATE UNIQUE INDEX organization_skill_pending_idx
    ON thunderdome.organization_skill (organization_id, lower(name), suggested_by) WHERE status = 'pending';
CREATE INDEX organization_skill_organization_idx ON thunderdome.organization_skill (organization_id);

ALTER TABLE thunderdome.organization ADD COLUMN skills_open_catalog BOOLEAN NOT NULL DEFAULT TRUE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.organization DROP COLUMN skills_open_catalog;
DROP TABLE thunderdome.organization_skill;
-- +goose StatementEnd
