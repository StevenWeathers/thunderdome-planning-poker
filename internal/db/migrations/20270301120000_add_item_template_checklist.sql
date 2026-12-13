-- +goose Up
-- +goose StatementBegin
-- the checklist entries a new work item made from the template starts with
ALTER TABLE thunderdome.project_item_template ADD COLUMN checklist TEXT[] NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item_template DROP COLUMN checklist;
-- +goose StatementEnd
