-- +goose Up
-- +goose StatementBegin
-- the logo of a project, team, organization or department, which is shown in place of its color tile. The bytes stay in
-- the row unless the site keeps files elsewhere, when the row says where. Each owner has at most one logo, which goes
-- with it when the owner is deleted.
CREATE TABLE thunderdome.entity_logo (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id uuid UNIQUE REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id uuid UNIQUE REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    organization_id uuid UNIQUE REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id uuid UNIQUE REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    content_type text NOT NULL,
    size integer NOT NULL,
    data bytea,
    storage text NOT NULL DEFAULT 'database',
    storage_key text,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    CONSTRAINT entity_logo_owner_check CHECK (num_nonnulls(project_id, team_id, organization_id, department_id) = 1),
    CONSTRAINT entity_logo_storage_check CHECK (
        (storage = 'database' AND data IS NOT NULL AND storage_key IS NULL)
        OR (storage <> 'database' AND data IS NULL AND storage_key IS NOT NULL))
);
CREATE INDEX entity_logo_storage_key_idx ON thunderdome.entity_logo (storage, storage_key)
    WHERE storage_key IS NOT NULL;

-- when the logo was made in milliseconds, 0 for none. It changes with each logo so that the address the logo is read
-- from does too, and a browser doesn't show one that was replaced.
ALTER TABLE thunderdome.project ADD COLUMN IF NOT EXISTS logo_version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE thunderdome.team ADD COLUMN IF NOT EXISTS logo_version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE thunderdome.organization ADD COLUMN IF NOT EXISTS logo_version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE thunderdome.organization_department ADD COLUMN IF NOT EXISTS logo_version BIGINT NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.organization_department DROP COLUMN IF EXISTS logo_version;
ALTER TABLE thunderdome.organization DROP COLUMN IF EXISTS logo_version;
ALTER TABLE thunderdome.team DROP COLUMN IF EXISTS logo_version;
ALTER TABLE thunderdome.project DROP COLUMN IF EXISTS logo_version;
DROP TABLE thunderdome.entity_logo;
-- +goose StatementEnd
