-- +goose Up
-- +goose StatementBegin
-- links to pages on the web that are useful for a work item
CREATE TABLE thunderdome.project_item_web_link (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    url TEXT NOT NULL,
    title TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (item_id, url)
);

CREATE INDEX idx_project_item_web_link_item_id ON thunderdome.project_item_web_link(item_id, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_web_link;
DELETE FROM thunderdome.project_item_history WHERE field = 'webLinks';
-- +goose StatementEnd
