-- +goose Up
-- +goose StatementBegin
-- how a page was written. A Markdown page keeps its source, and body_html is what was rendered from it.
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN format TEXT NOT NULL DEFAULT 'rich' CONSTRAINT wiki_page_format_check CHECK (format IN ('rich', 'markdown')),
    ADD COLUMN markdown TEXT NOT NULL DEFAULT '';

ALTER TABLE thunderdome.wiki_page_version
    ADD COLUMN format TEXT NOT NULL DEFAULT 'rich' CONSTRAINT wiki_page_version_format_check CHECK (format IN ('rich', 'markdown')),
    ADD COLUMN markdown TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.wiki_page_version DROP COLUMN format, DROP COLUMN markdown;
ALTER TABLE thunderdome.wiki_page DROP COLUMN format, DROP COLUMN markdown;
-- +goose StatementEnd
