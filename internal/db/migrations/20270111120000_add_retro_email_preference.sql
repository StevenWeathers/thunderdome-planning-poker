-- +goose Up
-- +goose StatementBegin

-- whether a person wants the overview emailed when a retro they joined is completed
ALTER TABLE thunderdome.user_item_email_preference ADD COLUMN retros boolean NOT NULL DEFAULT true;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.user_item_email_preference DROP COLUMN IF EXISTS retros;

-- +goose StatementEnd
