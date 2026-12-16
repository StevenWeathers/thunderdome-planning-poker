-- +goose Up
-- +goose StatementBegin
-- a shared view is seen by everyone who can open the project, and kept by the admin who saved it
ALTER TABLE thunderdome.project_item_view ADD COLUMN shared BOOLEAN NOT NULL DEFAULT false;

DROP INDEX thunderdome.idx_project_item_view_name;
CREATE UNIQUE INDEX idx_project_item_view_name ON thunderdome.project_item_view(project_id, user_id, lower(name))
    WHERE NOT shared;
CREATE UNIQUE INDEX idx_project_item_view_shared_name ON thunderdome.project_item_view(project_id, lower(name))
    WHERE shared;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_project_item_view_shared_name;
DROP INDEX thunderdome.idx_project_item_view_name;
DELETE FROM thunderdome.project_item_view WHERE shared;
ALTER TABLE thunderdome.project_item_view DROP COLUMN shared;
CREATE UNIQUE INDEX idx_project_item_view_name ON thunderdome.project_item_view(project_id, user_id, lower(name));
-- +goose StatementEnd
