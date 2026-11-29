-- +goose Up
-- +goose StatementBegin
-- A public organization or department project is open to everyone in it, a private one only to its admins, the
-- people added to it and its teams.
ALTER TABLE thunderdome.project ADD COLUMN is_public BOOLEAN NOT NULL DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project DROP COLUMN is_public;
-- +goose StatementEnd
