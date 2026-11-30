-- +goose Up
-- +goose StatementBegin
-- a row that isn't watching records that someone stopped, so that taking part again doesn't start it over
CREATE TABLE thunderdome.project_item_watcher (
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    watching BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (item_id, user_id)
);

CREATE INDEX idx_project_item_watcher_user_id ON thunderdome.project_item_watcher(user_id);

-- those already involved in existing items watch them
INSERT INTO thunderdome.project_item_watcher (item_id, user_id)
SELECT id, created_by FROM thunderdome.project_item WHERE created_by IS NOT NULL
UNION SELECT id, reporter_id FROM thunderdome.project_item WHERE reporter_id IS NOT NULL
UNION SELECT item_id, user_id FROM thunderdome.project_item_assignee
UNION SELECT item_id, user_id FROM thunderdome.project_item_comment WHERE user_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.notification WHERE type LIKE 'ITEM\_%';
DROP TABLE thunderdome.project_item_watcher;
-- +goose StatementEnd
