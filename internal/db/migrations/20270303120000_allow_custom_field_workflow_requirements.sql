-- +goose Up
-- +goose StatementBegin
-- a workflow can require a custom field, named by its reference cf.<fieldId>
ALTER TABLE thunderdome.item_workflow_requirement
    DROP CONSTRAINT IF EXISTS item_workflow_requirement_field_check,
    ALTER COLUMN field TYPE VARCHAR(64),
    ADD CONSTRAINT item_workflow_requirement_field_check CHECK (
        field IN ('assignee', 'storyPoints', 'priority', 'description', 'labels', 'startDate', 'endDate')
        OR field ~ '^cf\.[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.item_workflow_requirement WHERE field LIKE 'cf.%';
ALTER TABLE thunderdome.item_workflow_requirement
    DROP CONSTRAINT item_workflow_requirement_field_check,
    ALTER COLUMN field TYPE VARCHAR(32),
    ADD CONSTRAINT item_workflow_requirement_field_check CHECK (
        field IN ('assignee', 'storyPoints', 'priority', 'description', 'labels', 'startDate', 'endDate'));
-- +goose StatementEnd
