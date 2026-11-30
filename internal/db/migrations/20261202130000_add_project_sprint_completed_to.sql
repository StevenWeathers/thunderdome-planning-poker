-- +goose Up
-- +goose StatementBegin
-- the sprint unfinished items moved to on completion, null for the backlog, so that reopening can bring them back
ALTER TABLE thunderdome.project_sprint ADD COLUMN completed_to UUID
    REFERENCES thunderdome.project_sprint(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_sprint DROP COLUMN completed_to;
-- +goose StatementEnd
