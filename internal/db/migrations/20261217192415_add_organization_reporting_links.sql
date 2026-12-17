-- +goose Up
-- Who reports to, or is supported by, whom. Links are ended rather than removed, so the history is kept.
ALTER TABLE thunderdome.organization ADD COLUMN IF NOT EXISTS structure_enabled BOOLEAN NOT NULL DEFAULT TRUE;

CREATE TABLE IF NOT EXISTS thunderdome.organization_reporting_link (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    lead_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- the role the lead holds that the link is under, its name and kind outlive the role
    role_id UUID REFERENCES thunderdome.organization_role(id) ON DELETE SET NULL,
    role_name VARCHAR(128) NOT NULL,
    role_kind VARCHAR(16) NOT NULL CHECK (role_kind IN ('reporting', 'support')),
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ended_at TIMESTAMPTZ,
    CHECK (user_id <> lead_id),
    CHECK (NOT is_primary OR role_kind = 'reporting')
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_reporting_link_active_uidx
    ON thunderdome.organization_reporting_link (organization_id, user_id, lead_id, role_id)
    WHERE ended_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS organization_reporting_link_primary_uidx
    ON thunderdome.organization_reporting_link (organization_id, user_id)
    WHERE ended_at IS NULL AND is_primary;

CREATE INDEX IF NOT EXISTS organization_reporting_link_lead_idx
    ON thunderdome.organization_reporting_link (organization_id, lead_id) WHERE ended_at IS NULL;

-- every change to roles and links
CREATE TABLE IF NOT EXISTS thunderdome.organization_structure_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    actor_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    action VARCHAR(32) NOT NULL,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    lead_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    role_name VARCHAR(128) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS organization_structure_log_org_idx
    ON thunderdome.organization_structure_log (organization_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.organization_structure_log;
DROP TABLE IF EXISTS thunderdome.organization_reporting_link;
ALTER TABLE thunderdome.organization DROP COLUMN IF EXISTS structure_enabled;
