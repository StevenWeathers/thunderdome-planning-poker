-- +goose Up
-- +goose StatementBegin
-- diagrams attached to work items; a shape tied to an item is kept in the drawing itself
CREATE TABLE thunderdome.diagram_item_link (
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (diagram_id, item_id)
);

CREATE INDEX diagram_item_link_item_idx ON thunderdome.diagram_item_link (item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_item_link;
-- +goose StatementEnd
