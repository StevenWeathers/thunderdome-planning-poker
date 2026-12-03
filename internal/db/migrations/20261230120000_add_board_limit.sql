-- +goose Up
-- +goose StatementBegin
-- the most cards a project's board column should hold, a column without a row has no limit
CREATE TABLE thunderdome.project_board_limit (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    category VARCHAR(16) NOT NULL CHECK (category IN ('todo', 'in_progress', 'done')),
    wip_limit INTEGER NOT NULL CHECK (wip_limit BETWEEN 1 AND 999),
    PRIMARY KEY (project_id, category)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_board_limit;
-- +goose StatementEnd
