-- +goose Up
-- +goose StatementBegin
-- which comment of another tool an imported comment is, so that the pictures in it can be copied afterwards
ALTER TABLE thunderdome.project_item_comment ADD COLUMN external_id text;
CREATE UNIQUE INDEX project_item_comment_external_idx
    ON thunderdome.project_item_comment (item_id, external_id) WHERE external_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.project_item_comment_external_idx;
ALTER TABLE thunderdome.project_item_comment DROP COLUMN external_id;
-- +goose StatementEnd
