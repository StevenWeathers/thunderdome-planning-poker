-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.wiki_page ADD COLUMN search_text TEXT
    GENERATED ALWAYS AS (thunderdome.plain_text(body_html)) STORED;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.wiki_page DROP COLUMN search_text;
-- +goose StatementEnd
