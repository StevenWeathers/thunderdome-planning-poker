-- +goose Up
-- +goose StatementBegin
-- time people spent working on a work item
CREATE TABLE thunderdome.project_item_worklog (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    time_spent_minutes INTEGER NOT NULL CHECK (time_spent_minutes > 0),
    -- what the author estimated was left on the item after this work
    remaining_minutes INTEGER CHECK (remaining_minutes >= 0),
    started_at TIMESTAMPTZ NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_worklog_item_id ON thunderdome.project_item_worklog(item_id, started_at);
CREATE INDEX idx_project_item_worklog_user_id ON thunderdome.project_item_worklog(user_id, started_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_worklog;
-- +goose StatementEnd
