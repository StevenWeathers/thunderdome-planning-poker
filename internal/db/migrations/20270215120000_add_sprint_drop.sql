-- +goose Up
-- +goose StatementBegin
-- the work a sprint's completion dropped, with the status each had, so that reopening the sprint can give it back
CREATE TABLE thunderdome.project_sprint_drop (
    sprint_id UUID NOT NULL REFERENCES thunderdome.project_sprint(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    previous_status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    dropped_status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    PRIMARY KEY (sprint_id, item_id)
);

CREATE INDEX idx_project_sprint_drop_item ON thunderdome.project_sprint_drop (item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_sprint_drop;
-- +goose StatementEnd
