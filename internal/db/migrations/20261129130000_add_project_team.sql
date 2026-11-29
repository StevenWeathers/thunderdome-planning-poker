-- +goose Up
-- +goose StatementBegin
-- Teams taking part in an organization or department project. A team project's team stays on the project itself.
CREATE TABLE thunderdome.project_team (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id UUID NOT NULL REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, team_id)
);

CREATE INDEX project_team_team_id_idx ON thunderdome.project_team(team_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_team;
-- +goose StatementEnd
