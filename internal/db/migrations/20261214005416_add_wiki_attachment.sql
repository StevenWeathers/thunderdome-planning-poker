-- +goose Up
-- +goose StatementBegin
-- files put into a wiki's pages, beside its images. As for work item attachments, their bytes are never in the
-- database.
ALTER TABLE thunderdome.wiki_file
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'image' CHECK (kind IN ('image', 'file')),
    ADD COLUMN name TEXT NOT NULL DEFAULT '',
    ALTER COLUMN content_type TYPE TEXT,
    ADD CONSTRAINT wiki_file_kept_outside_check CHECK (kind = 'image' OR storage <> 'database');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.wiki_file WHERE kind = 'file';
ALTER TABLE thunderdome.wiki_file
    DROP CONSTRAINT wiki_file_kept_outside_check,
    DROP COLUMN kind,
    DROP COLUMN name,
    ALTER COLUMN content_type TYPE VARCHAR(32);
-- +goose StatementEnd
