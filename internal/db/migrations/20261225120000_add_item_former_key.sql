-- +goose Up
-- +goose StatementBegin
-- the keys an item had in the projects it was moved out of, so that they still lead to it
CREATE TABLE thunderdome.project_item_former_key (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_key VARCHAR(20) NOT NULL,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    moved_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, item_key)
);

CREATE INDEX idx_project_item_former_key_item_id ON thunderdome.project_item_former_key(item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_former_key;
DELETE FROM thunderdome.project_item_history WHERE field = 'project';
-- +goose StatementEnd
