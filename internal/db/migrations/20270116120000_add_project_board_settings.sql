-- +goose Up
-- +goose StatementBegin
-- how a project is set up, a project without a row has the defaults
CREATE TABLE thunderdome.project_setting (
    project_id UUID PRIMARY KEY REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    board_column_mode VARCHAR(16) NOT NULL DEFAULT 'category' CHECK (board_column_mode IN ('category', 'status')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- the most cards a board column should hold when the board has a column for each status, a status without a row has
-- no limit. The limits of the categories stay in project_board_limit, and are kept when the board changes mode.
CREATE TABLE thunderdome.project_board_status_limit (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    wip_limit INTEGER NOT NULL CHECK (wip_limit BETWEEN 1 AND 999),
    PRIMARY KEY (project_id, status_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_board_status_limit;
DROP TABLE thunderdome.project_setting;
-- +goose StatementEnd
