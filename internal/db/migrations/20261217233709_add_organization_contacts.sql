-- +goose Up
-- Work contact details an organization holds for its members, separate from their account.

-- The fields every organization starts with, copied to each one so that it can change its own
CREATE TABLE IF NOT EXISTS thunderdome.organization_contact_field_default (
    position INT PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    type VARCHAR(16) NOT NULL
);

INSERT INTO thunderdome.organization_contact_field_default (position, name, type)
VALUES
    (1, 'Work email', 'email'),
    (2, 'Work phone', 'phone'),
    (3, 'Mobile', 'phone'),
    (4, 'Chat handle', 'text'),
    (5, 'Office or location', 'text'),
    (6, 'Working hours', 'text')
ON CONFLICT (position) DO NOTHING;

CREATE TABLE IF NOT EXISTS thunderdome.organization_contact_field (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    type VARCHAR(16) NOT NULL DEFAULT 'text',
    position INT NOT NULL DEFAULT 0,
    visibility VARCHAR(16) NOT NULL DEFAULT 'members',
    member_editable BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_organization_contact_field_type CHECK (type IN ('text', 'phone', 'email', 'link')),
    CONSTRAINT check_organization_contact_field_visibility CHECK (visibility IN ('members', 'admins'))
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_contact_field_name_uidx
    ON thunderdome.organization_contact_field (organization_id, lower(name));
-- lets a value require that its field belongs to the same organization as the member
CREATE UNIQUE INDEX IF NOT EXISTS organization_contact_field_organization_id_uidx
    ON thunderdome.organization_contact_field (organization_id, id);

INSERT INTO thunderdome.organization_contact_field (organization_id, name, type, position)
SELECT o.id, d.name, d.type, d.position
FROM thunderdome.organization o
CROSS JOIN thunderdome.organization_contact_field_default d
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS thunderdome.organization_user_contact (
    organization_id UUID NOT NULL,
    user_id UUID NOT NULL,
    field_id UUID NOT NULL,
    value VARCHAR(256) NOT NULL DEFAULT '',
    -- the member keeps it from other members, which only counts while they may edit the field
    hidden BOOLEAN NOT NULL DEFAULT FALSE,
    updated_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (organization_id, user_id, field_id),
    FOREIGN KEY (organization_id, user_id)
        REFERENCES thunderdome.organization_user(organization_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, field_id)
        REFERENCES thunderdome.organization_contact_field(organization_id, id) ON DELETE CASCADE
);

-- matches members to an HR system, only organization admins see it
ALTER TABLE thunderdome.organization_user ADD COLUMN IF NOT EXISTS external_id VARCHAR(128);
CREATE UNIQUE INDEX IF NOT EXISTS organization_user_external_id_uidx
    ON thunderdome.organization_user (organization_id, lower(external_id)) WHERE external_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS thunderdome.organization_user_external_id_uidx;
ALTER TABLE thunderdome.organization_user DROP COLUMN IF EXISTS external_id;
DROP TABLE IF EXISTS thunderdome.organization_user_contact;
DROP TABLE IF EXISTS thunderdome.organization_contact_field;
DROP TABLE IF EXISTS thunderdome.organization_contact_field_default;
