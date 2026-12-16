-- +goose Up
-- +goose StatementBegin
-- whether a card can be moved into a column of the board that is at its limit
ALTER TABLE thunderdome.project_board ADD COLUMN block_full_columns BOOLEAN NOT NULL DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_board DROP COLUMN block_full_columns;
-- +goose StatementEnd
