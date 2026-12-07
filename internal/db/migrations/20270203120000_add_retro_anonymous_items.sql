-- +goose Up
-- +goose StatementBegin
-- when on, the server leaves the author off every item it sends to someone else, retros are anonymous unless set otherwise
ALTER TABLE thunderdome.retro ADD COLUMN anonymous_items BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE thunderdome.retro_settings ADD COLUMN anonymous_items BOOLEAN NOT NULL DEFAULT true;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.retro_settings DROP COLUMN anonymous_items;
ALTER TABLE thunderdome.retro DROP COLUMN anonymous_items;
-- +goose StatementEnd
