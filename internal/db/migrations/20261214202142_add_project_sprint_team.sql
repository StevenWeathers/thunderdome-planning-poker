-- +goose Up
-- +goose StatementBegin
-- a sprint can belong to a team taking part in the project, which then runs its own sprint alongside the others
ALTER TABLE thunderdome.project_sprint
    ADD COLUMN team_id UUID REFERENCES thunderdome.team(id) ON DELETE SET NULL;
CREATE INDEX idx_project_sprint_team_id ON thunderdome.project_sprint (team_id);

-- one sprint runs at a time for each team, and one for those without a team
DROP INDEX thunderdome.idx_project_sprint_active;
CREATE UNIQUE INDEX idx_project_sprint_active
    ON thunderdome.project_sprint (project_id, COALESCE(team_id, '00000000-0000-0000-0000-000000000000'::uuid))
    WHERE started_at IS NOT NULL AND completed_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_project_sprint_active;
-- a project runs one sprint at a time again, so those of teams beyond the latest started are planned again
UPDATE thunderdome.project_sprint SET started_at = NULL
WHERE started_at IS NOT NULL AND completed_at IS NULL AND id NOT IN (
    SELECT DISTINCT ON (project_id) id FROM thunderdome.project_sprint
    WHERE started_at IS NOT NULL AND completed_at IS NULL
    ORDER BY project_id, started_at DESC, id
);
CREATE UNIQUE INDEX idx_project_sprint_active ON thunderdome.project_sprint (project_id)
    WHERE started_at IS NOT NULL AND completed_at IS NULL;
DROP INDEX thunderdome.idx_project_sprint_team_id;
ALTER TABLE thunderdome.project_sprint DROP COLUMN team_id;
-- +goose StatementEnd
