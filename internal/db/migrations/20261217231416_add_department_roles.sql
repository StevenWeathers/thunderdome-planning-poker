-- +goose Up
-- departments extend the organization's roles with their own, a role without a department belongs to the whole organization
ALTER TABLE thunderdome.organization_role ADD COLUMN IF NOT EXISTS department_id UUID
    REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE;

DROP INDEX IF EXISTS thunderdome.organization_role_name_uidx;
CREATE UNIQUE INDEX IF NOT EXISTS organization_role_name_uidx
    ON thunderdome.organization_role (organization_id, lower(name)) WHERE department_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS organization_role_department_name_uidx
    ON thunderdome.organization_role (department_id, lower(name)) WHERE department_id IS NOT NULL;

-- +goose Down
DELETE FROM thunderdome.organization_role WHERE department_id IS NOT NULL;
DROP INDEX IF EXISTS thunderdome.organization_role_department_name_uidx;
DROP INDEX IF EXISTS thunderdome.organization_role_name_uidx;
ALTER TABLE thunderdome.organization_role DROP COLUMN IF EXISTS department_id;
CREATE UNIQUE INDEX IF NOT EXISTS organization_role_name_uidx
    ON thunderdome.organization_role (organization_id, lower(name));
