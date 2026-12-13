-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.wiki_page ADD COLUMN deleted_by UUID REFERENCES thunderdome.users (id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.wiki_page DROP COLUMN deleted_by;
-- +goose StatementEnd
