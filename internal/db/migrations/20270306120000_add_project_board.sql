-- +goose Up
-- +goose StatementBegin
-- the boards of a project, the default one is what the project had before it could have more. A board of a team shows
-- that team's running sprint, filters are those of a saved view and narrow what a board shows.
CREATE TABLE thunderdome.project_board (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE SET NULL,
    filters JSONB,
    column_mode VARCHAR(16) NOT NULL DEFAULT 'category' CHECK (column_mode IN ('category', 'status')),
    hide_done_after_days INTEGER NOT NULL DEFAULT 14 CHECK (hide_done_after_days BETWEEN 0 AND 365),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, id)
);
CREATE UNIQUE INDEX idx_project_board_name ON thunderdome.project_board (project_id, LOWER(name));
CREATE UNIQUE INDEX idx_project_board_default ON thunderdome.project_board (project_id) WHERE is_default;
CREATE INDEX idx_project_board_team_id ON thunderdome.project_board (team_id);

INSERT INTO thunderdome.project_board (project_id, name, is_default, column_mode, hide_done_after_days)
SELECT p.id, 'Board', TRUE, COALESCE(ps.board_column_mode, 'category'), COALESCE(ps.board_hide_done_after_days, 14)
FROM thunderdome.project p
LEFT JOIN thunderdome.project_setting ps ON ps.project_id = p.id;

ALTER TABLE thunderdome.project_setting DROP COLUMN board_column_mode;
ALTER TABLE thunderdome.project_setting DROP COLUMN board_hide_done_after_days;

-- what a board is set up with moves to the board: the limits of its columns and the statuses it keeps off it
ALTER TABLE thunderdome.project_board_limit ADD COLUMN board_id UUID REFERENCES thunderdome.project_board(id) ON DELETE CASCADE;
UPDATE thunderdome.project_board_limit l SET board_id = b.id
FROM thunderdome.project_board b WHERE b.project_id = l.project_id AND b.is_default;
ALTER TABLE thunderdome.project_board_limit ALTER COLUMN board_id SET NOT NULL;
ALTER TABLE thunderdome.project_board_limit DROP COLUMN project_id;
ALTER TABLE thunderdome.project_board_limit ADD PRIMARY KEY (board_id, category);

ALTER TABLE thunderdome.project_board_status_limit ADD COLUMN board_id UUID REFERENCES thunderdome.project_board(id) ON DELETE CASCADE;
UPDATE thunderdome.project_board_status_limit l SET board_id = b.id
FROM thunderdome.project_board b WHERE b.project_id = l.project_id AND b.is_default;
ALTER TABLE thunderdome.project_board_status_limit ALTER COLUMN board_id SET NOT NULL;
ALTER TABLE thunderdome.project_board_status_limit DROP COLUMN project_id;
ALTER TABLE thunderdome.project_board_status_limit ADD PRIMARY KEY (board_id, status_id);

ALTER TABLE thunderdome.project_backlog_status ADD COLUMN board_id UUID REFERENCES thunderdome.project_board(id) ON DELETE CASCADE;
UPDATE thunderdome.project_backlog_status l SET board_id = b.id
FROM thunderdome.project_board b WHERE b.project_id = l.project_id AND b.is_default;
ALTER TABLE thunderdome.project_backlog_status ALTER COLUMN board_id SET NOT NULL;
ALTER TABLE thunderdome.project_backlog_status DROP COLUMN project_id;
ALTER TABLE thunderdome.project_backlog_status ADD PRIMARY KEY (board_id, status_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_setting
    ADD COLUMN board_column_mode VARCHAR(16) NOT NULL DEFAULT 'category' CHECK (board_column_mode IN ('category', 'status')),
    ADD COLUMN board_hide_done_after_days INTEGER NOT NULL DEFAULT 14
        CHECK (board_hide_done_after_days BETWEEN 0 AND 365);
-- only the default board's settings are kept
UPDATE thunderdome.project_setting ps SET board_column_mode = b.column_mode,
    board_hide_done_after_days = b.hide_done_after_days
FROM thunderdome.project_board b WHERE b.project_id = ps.project_id AND b.is_default;

ALTER TABLE thunderdome.project_backlog_status ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE;
UPDATE thunderdome.project_backlog_status l SET project_id = b.project_id
FROM thunderdome.project_board b WHERE b.id = l.board_id;
DELETE FROM thunderdome.project_backlog_status l
USING thunderdome.project_board b WHERE b.id = l.board_id AND NOT b.is_default;
ALTER TABLE thunderdome.project_backlog_status ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE thunderdome.project_backlog_status DROP COLUMN board_id;
ALTER TABLE thunderdome.project_backlog_status ADD PRIMARY KEY (project_id, status_id);

ALTER TABLE thunderdome.project_board_status_limit ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE;
UPDATE thunderdome.project_board_status_limit l SET project_id = b.project_id
FROM thunderdome.project_board b WHERE b.id = l.board_id;
DELETE FROM thunderdome.project_board_status_limit l
USING thunderdome.project_board b WHERE b.id = l.board_id AND NOT b.is_default;
ALTER TABLE thunderdome.project_board_status_limit ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE thunderdome.project_board_status_limit DROP COLUMN board_id;
ALTER TABLE thunderdome.project_board_status_limit ADD PRIMARY KEY (project_id, status_id);

ALTER TABLE thunderdome.project_board_limit ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE;
UPDATE thunderdome.project_board_limit l SET project_id = b.project_id
FROM thunderdome.project_board b WHERE b.id = l.board_id;
DELETE FROM thunderdome.project_board_limit l
USING thunderdome.project_board b WHERE b.id = l.board_id AND NOT b.is_default;
ALTER TABLE thunderdome.project_board_limit ALTER COLUMN project_id SET NOT NULL;
ALTER TABLE thunderdome.project_board_limit DROP COLUMN board_id;
ALTER TABLE thunderdome.project_board_limit ADD PRIMARY KEY (project_id, category);

DROP TABLE thunderdome.project_board;
-- +goose StatementEnd
