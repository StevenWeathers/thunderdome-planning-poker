-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.project_retro ADD COLUMN sprint_id UUID;
-- naming the project too keeps a retro out of another project's sprint
ALTER TABLE thunderdome.project_retro ADD CONSTRAINT project_retro_sprint_fkey
    FOREIGN KEY (project_id, sprint_id) REFERENCES thunderdome.project_sprint (project_id, id)
    ON DELETE SET NULL (sprint_id);
-- a retro has one sprint at most, however many projects it is on
CREATE UNIQUE INDEX idx_project_retro_sprint ON thunderdome.project_retro (retro_id) WHERE sprint_id IS NOT NULL;
CREATE INDEX idx_project_retro_sprint_id ON thunderdome.project_retro (sprint_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_retro DROP COLUMN sprint_id;
-- +goose StatementEnd
