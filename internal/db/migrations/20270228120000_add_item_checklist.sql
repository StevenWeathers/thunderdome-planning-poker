-- +goose Up
-- +goose StatementBegin
-- the small steps inside a work item, such as a definition of done
CREATE TABLE thunderdome.project_item_checklist_entry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    text VARCHAR(255) NOT NULL,
    checked BOOLEAN NOT NULL DEFAULT FALSE,
    position INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_checklist_entry_item_id ON thunderdome.project_item_checklist_entry(item_id, position);

-- counts kept on the item, so that lists and boards show progress without counting entries
ALTER TABLE thunderdome.project_item
    ADD COLUMN checklist_total INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN checklist_done INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item DROP COLUMN checklist_total, DROP COLUMN checklist_done;
DROP TABLE thunderdome.project_item_checklist_entry;
DELETE FROM thunderdome.project_item_history WHERE field IN ('checklist', 'checklistChecked');
-- +goose StatementEnd
