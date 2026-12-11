-- +goose Up
-- +goose StatementBegin
-- a done status can close work without delivering it, such as Canceled, which reports then leave out
ALTER TABLE thunderdome.item_status ADD COLUMN not_delivered BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE thunderdome.item_status SET not_delivered = TRUE
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL
    AND status_key IN ('canceled', 'wont-do', 'duplicate');

-- whether the item was closed without being delivered when its sprint was completed
ALTER TABLE thunderdome.project_sprint_item ADD COLUMN end_not_delivered BOOLEAN NOT NULL DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_sprint_item DROP COLUMN end_not_delivered;
ALTER TABLE thunderdome.item_status DROP COLUMN not_delivered;
-- +goose StatementEnd
