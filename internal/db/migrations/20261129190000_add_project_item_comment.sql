-- +goose Up
-- +goose StatementBegin
-- comments on work items, and replies one level deep
CREATE TABLE thunderdome.project_item_comment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES thunderdome.project_item_comment(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- a deleted comment with replies stays, empty, to hold them
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_project_item_comment_item_id ON thunderdome.project_item_comment(item_id);
CREATE INDEX idx_project_item_comment_parent_id ON thunderdome.project_item_comment(parent_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_comment;
-- +goose StatementEnd
