-- +goose Up
-- +goose StatementBegin
-- the name written on a comment imported from another tool, for an author who has no account here to be matched to
ALTER TABLE thunderdome.project_item_comment ADD COLUMN imported_author text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item_comment DROP COLUMN imported_author;
-- +goose StatementEnd
