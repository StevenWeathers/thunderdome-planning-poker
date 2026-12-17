-- +goose Up
-- limits the org chart to organization admins, members still seeing their own leads and reports
ALTER TABLE thunderdome.organization ADD COLUMN IF NOT EXISTS structure_tree_admins_only BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE thunderdome.organization DROP COLUMN IF EXISTS structure_tree_admins_only;
