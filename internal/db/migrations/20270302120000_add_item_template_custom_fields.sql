-- +goose Up
-- +goose StatementBegin
-- the values of custom fields, by field ID, that a new work item made from the template starts with
ALTER TABLE thunderdome.project_item_template ADD COLUMN custom_fields JSONB NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item_template DROP COLUMN custom_fields;
-- +goose StatementEnd
