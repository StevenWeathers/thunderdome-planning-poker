-- +goose Up
-- +goose StatementBegin
-- files attached to a work item. Their bytes are never in the database, they are kept in a directory or a bucket,
-- which is where storage_key says.
CREATE TABLE thunderdome.project_item_attachment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size BIGINT NOT NULL,
    storage TEXT NOT NULL CHECK (storage <> 'database'),
    storage_key TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_attachment_item_id ON thunderdome.project_item_attachment(item_id, created_at);
CREATE INDEX idx_project_item_attachment_project_id ON thunderdome.project_item_attachment(project_id);
CREATE INDEX idx_project_item_attachment_storage_key ON thunderdome.project_item_attachment(storage, storage_key);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_attachment;
DELETE FROM thunderdome.project_item_history WHERE field = 'attachments';
-- +goose StatementEnd
