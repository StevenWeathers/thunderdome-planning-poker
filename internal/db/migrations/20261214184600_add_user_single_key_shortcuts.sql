-- +goose Up
ALTER TABLE thunderdome.users ADD COLUMN single_key_shortcuts_disabled boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE thunderdome.users DROP COLUMN single_key_shortcuts_disabled;
