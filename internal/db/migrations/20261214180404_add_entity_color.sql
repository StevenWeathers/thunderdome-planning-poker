-- +goose Up
-- +goose StatementBegin
-- the color of a project's key tag and of the tile of a team, organization or department, one of the label colors
ALTER TABLE thunderdome.project ADD COLUMN IF NOT EXISTS color VARCHAR(20) NOT NULL DEFAULT 'gray';
ALTER TABLE thunderdome.team ADD COLUMN IF NOT EXISTS color VARCHAR(20) NOT NULL DEFAULT 'gray';
ALTER TABLE thunderdome.organization ADD COLUMN IF NOT EXISTS color VARCHAR(20) NOT NULL DEFAULT 'gray';
ALTER TABLE thunderdome.organization_department ADD COLUMN IF NOT EXISTS color VARCHAR(20) NOT NULL DEFAULT 'gray';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.organization_department DROP COLUMN IF EXISTS color;
ALTER TABLE thunderdome.organization DROP COLUMN IF EXISTS color;
ALTER TABLE thunderdome.team DROP COLUMN IF EXISTS color;
ALTER TABLE thunderdome.project DROP COLUMN IF EXISTS color;
-- +goose StatementEnd
