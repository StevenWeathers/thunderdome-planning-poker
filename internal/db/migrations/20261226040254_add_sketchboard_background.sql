-- +goose Up
-- +goose StatementBegin
-- the color of the canvas, empty for the usual one
ALTER TABLE thunderdome.sketchboard ADD COLUMN background VARCHAR(10) NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.sketchboard DROP COLUMN background;
-- +goose StatementEnd
