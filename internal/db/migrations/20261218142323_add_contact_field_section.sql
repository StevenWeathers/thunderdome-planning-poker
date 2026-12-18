-- +goose Up
-- a field is a contact detail, or something about the person shown on their organization profile
ALTER TABLE thunderdome.organization_contact_field ADD COLUMN section VARCHAR(16) NOT NULL DEFAULT 'contact'
    CONSTRAINT check_organization_contact_field_section CHECK (section IN ('contact', 'about'));

-- +goose Down
ALTER TABLE thunderdome.organization_contact_field DROP COLUMN IF EXISTS section;
