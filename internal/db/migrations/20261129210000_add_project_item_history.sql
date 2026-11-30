-- +goose Up
-- +goose StatementBegin
-- one row for each field a change to a work item touched, so reports can follow any field over time
CREATE TABLE thunderdome.project_item_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    field TEXT NOT NULL,
    old_value JSONB NOT NULL DEFAULT '[]',
    new_value JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_project_item_history_item_id ON thunderdome.project_item_history(item_id, id);
CREATE INDEX idx_project_item_history_user_id ON thunderdome.project_item_history(user_id);

-- what existing items were created with was not recorded, only who created them and when
INSERT INTO thunderdome.project_item_history (item_id, user_id, field, created_at)
SELECT id, created_by, 'created', COALESCE(created_at, NOW())
FROM thunderdome.project_item
ORDER BY created_at, id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_history;
-- +goose StatementEnd
