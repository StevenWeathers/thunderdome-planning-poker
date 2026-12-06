-- +goose Up
-- +goose StatementBegin
-- what a project does on its own, which is nothing until it is turned on
ALTER TABLE thunderdome.project_setting
    ADD COLUMN archive_done_after_days INTEGER CHECK (archive_done_after_days BETWEEN 1 AND 365),
    ADD COLUMN close_parent_when_done BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN default_assignee_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL;

-- the automation looks only at projects that use it
CREATE INDEX idx_project_setting_archive_done ON thunderdome.project_setting(project_id)
    WHERE archive_done_after_days IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_project_setting_archive_done;
ALTER TABLE thunderdome.project_setting
    DROP COLUMN default_assignee_id, DROP COLUMN close_parent_when_done, DROP COLUMN archive_done_after_days;
-- +goose StatementEnd
