-- +goose Up
-- the reminder last sent about a record, as days before its expiry: 0 for none, then 60 and 14
ALTER TABLE thunderdome.organization_member_credential ADD COLUMN reminded_days SMALLINT NOT NULL DEFAULT 0;
CREATE INDEX organization_member_credential_expiry_idx
    ON thunderdome.organization_member_credential (expiry_date) WHERE expiry_date IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS thunderdome.organization_member_credential_expiry_idx;
ALTER TABLE thunderdome.organization_member_credential DROP COLUMN IF EXISTS reminded_days;
