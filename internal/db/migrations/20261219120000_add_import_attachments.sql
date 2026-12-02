-- +goose Up
-- +goose StatementBegin
-- attachments copied from another tool: which of its files an attachment is, so that copying again after a restart
-- adds none twice, and who attached it there when that person has no account here
ALTER TABLE thunderdome.project_item_attachment
    ADD COLUMN external_id text,
    ADD COLUMN imported_author text NOT NULL DEFAULT '';
CREATE UNIQUE INDEX project_item_attachment_external_idx
    ON thunderdome.project_item_attachment (item_id, external_id) WHERE external_id IS NOT NULL;

-- the files of an import are copied after its issues are written, one issue at a time
ALTER TABLE thunderdome.project_import_item ADD COLUMN files_done boolean NOT NULL DEFAULT false;
ALTER TABLE thunderdome.project_import
    ADD COLUMN copying_files boolean NOT NULL DEFAULT false,
    ADD COLUMN files_copied integer NOT NULL DEFAULT 0,
    ADD COLUMN files_skipped integer NOT NULL DEFAULT 0,
    ADD COLUMN files_failed integer NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_import
    DROP COLUMN files_failed, DROP COLUMN files_skipped, DROP COLUMN files_copied, DROP COLUMN copying_files;
ALTER TABLE thunderdome.project_import_item DROP COLUMN files_done;
DROP INDEX thunderdome.project_item_attachment_external_idx;
ALTER TABLE thunderdome.project_item_attachment DROP COLUMN imported_author, DROP COLUMN external_id;
-- +goose StatementEnd
