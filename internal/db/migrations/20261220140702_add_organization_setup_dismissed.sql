-- +goose Up
-- when an admin put the setup checklist away, for all of the organization's admins
ALTER TABLE thunderdome.organization ADD COLUMN setup_dismissed_date TIMESTAMPTZ;

-- +goose Down
ALTER TABLE thunderdome.organization DROP COLUMN setup_dismissed_date;
