-- +goose Up
-- +goose StatementBegin
-- the number the project had issued when its import was started. Issues keep the number they had in the other tool
-- when it is above this, so that no number is issued twice.
ALTER TABLE thunderdome.project_import ADD COLUMN start_number integer NOT NULL DEFAULT 0;

-- people who have no account here are kept as the name written on the issue, which isn't a person that can be
-- notified, filtered by or assigned work
ALTER TABLE thunderdome.project_item
    ADD COLUMN imported_reporter text NOT NULL DEFAULT '',
    ADD COLUMN imported_assignee text NOT NULL DEFAULT '';

-- finds what has already been imported from an issue
CREATE INDEX external_link_source_idx ON thunderdome.external_link (provider, base_url, external_id)
    WHERE project_item_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.external_link_source_idx;
ALTER TABLE thunderdome.project_item DROP COLUMN imported_reporter, DROP COLUMN imported_assignee;
ALTER TABLE thunderdome.project_import DROP COLUMN start_number;
-- +goose StatementEnd
