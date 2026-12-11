-- +goose Up
-- +goose StatementBegin
-- the To do statuses a project keeps off its board until the work is committed to, none for a project that never chose
CREATE TABLE thunderdome.project_backlog_status (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, status_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_backlog_status;
-- +goose StatementEnd
