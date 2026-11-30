-- +goose Up
-- +goose StatementBegin
-- a link reads from its source to its target: the source blocks or duplicates the target, or they relate
CREATE TABLE thunderdome.project_item_link (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    target_item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    link_type TEXT NOT NULL CHECK (link_type IN ('blocks', 'duplicates', 'relates')),
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (source_item_id <> target_item_id)
);

-- two items have one link between them, whichever way round
CREATE UNIQUE INDEX idx_project_item_link_pair ON thunderdome.project_item_link
    (LEAST(source_item_id, target_item_id), GREATEST(source_item_id, target_item_id));
CREATE INDEX idx_project_item_link_source ON thunderdome.project_item_link(source_item_id);
CREATE INDEX idx_project_item_link_target ON thunderdome.project_item_link(target_item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_link;
-- +goose StatementEnd
