-- +goose Up
-- +goose StatementBegin
-- project sketchboards attached to work items; an element linking to an item is kept in the board itself
CREATE TABLE thunderdome.sketchboard_item_link (
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (sketchboard_id, item_id)
);

CREATE INDEX sketchboard_item_link_item_idx ON thunderdome.sketchboard_item_link (item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.sketchboard_item_link;
-- +goose StatementEnd
