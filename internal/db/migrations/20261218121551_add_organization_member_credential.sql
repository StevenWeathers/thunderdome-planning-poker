-- +goose Up
-- +goose StatementBegin
-- certifications the organization knows by one spelling
CREATE TABLE thunderdome.organization_credential (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    kind VARCHAR(16) NOT NULL DEFAULT 'certification' CHECK (kind IN ('certification', 'course', 'other')),
    name VARCHAR(128) NOT NULL,
    issuer VARCHAR(128) NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX organization_credential_name_idx
    ON thunderdome.organization_credential (organization_id, lower(name), lower(issuer));

ALTER TABLE thunderdome.organization_member_profile ADD COLUMN show_credentials BOOLEAN NOT NULL DEFAULT TRUE;

CREATE TABLE thunderdome.organization_member_credential (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    organization_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- the known one it matches, whose spelling it then carries
    credential_id UUID REFERENCES thunderdome.organization_credential(id) ON DELETE SET NULL,
    kind VARCHAR(16) NOT NULL CHECK (kind IN ('certification', 'course', 'other')),
    name VARCHAR(128) NOT NULL,
    issuer VARCHAR(128) NOT NULL DEFAULT '',
    earned_date DATE,
    expiry_date DATE,
    credential_number VARCHAR(128) NOT NULL DEFAULT '',
    url VARCHAR(500) NOT NULL DEFAULT '',
    added_by_admin BOOLEAN NOT NULL DEFAULT FALSE,
    -- an admin added or verified it at some time, so admins see it even while the section is hidden
    admin_record BOOLEAN NOT NULL DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    verified_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, user_id)
        REFERENCES thunderdome.organization_user(organization_id, user_id) ON DELETE CASCADE
);
CREATE INDEX organization_member_credential_member_idx
    ON thunderdome.organization_member_credential (organization_id, user_id);
CREATE INDEX organization_member_credential_known_idx
    ON thunderdome.organization_member_credential (credential_id);

CREATE TABLE thunderdome.organization_member_credential_skill (
    member_credential_id UUID NOT NULL REFERENCES thunderdome.organization_member_credential(id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES thunderdome.organization_skill(id) ON DELETE CASCADE,
    PRIMARY KEY (member_credential_id, skill_id)
);
CREATE INDEX organization_member_credential_skill_idx ON thunderdome.organization_member_credential_skill (skill_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.organization_member_credential_skill;
DROP TABLE thunderdome.organization_member_credential;
DROP TABLE thunderdome.organization_credential;
ALTER TABLE thunderdome.organization_member_profile DROP COLUMN show_credentials;
-- +goose StatementEnd
