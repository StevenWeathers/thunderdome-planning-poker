-- +goose Up
-- +goose StatementBegin
-- archived items are kept with their history but left out of listings. Those archived in one go share the time.
ALTER TABLE thunderdome.project_item ADD COLUMN archived_at TIMESTAMPTZ;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item DROP COLUMN archived_at;
-- +goose StatementEnd
