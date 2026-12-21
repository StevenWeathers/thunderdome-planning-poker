-- +goose Up
ALTER TABLE thunderdome.alert
    ADD COLUMN starts_at timestamp with time zone,
    ADD COLUMN ends_at timestamp with time zone,
    ADD CONSTRAINT alert_ends_after_start CHECK (ends_at > starts_at);

-- +goose Down
ALTER TABLE thunderdome.alert
    DROP CONSTRAINT alert_ends_after_start,
    DROP COLUMN starts_at,
    DROP COLUMN ends_at;
