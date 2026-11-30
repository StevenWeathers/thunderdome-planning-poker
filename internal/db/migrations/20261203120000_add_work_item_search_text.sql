-- +goose Up
-- +goose StatementBegin
-- the words of sanitized HTML, to search through. Blocks keep words apart, formatting within a word doesn't split it.
CREATE FUNCTION thunderdome.plain_text(html TEXT) RETURNS TEXT
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
AS $$
    SELECT btrim(regexp_replace(
        replace(replace(replace(replace(replace(
            regexp_replace(
                regexp_replace(COALESCE(html, ''), '</?(p|div|br|li|ul|ol|h[1-6]|tr|td|th|table|blockquote|pre|img)\M[^>]*>', ' ', 'gi'),
                '<[^>]*>', '', 'g'),
            '&lt;', '<'), '&gt;', '>'), '&#34;', '"'), '&#39;', ''''), '&amp;', '&'),
        '\s+', ' ', 'g'))
$$;

ALTER TABLE thunderdome.project_item ADD COLUMN search_text TEXT
    GENERATED ALWAYS AS (thunderdome.plain_text(description)) STORED;
ALTER TABLE thunderdome.project_item_comment ADD COLUMN search_text TEXT
    GENERATED ALWAYS AS (thunderdome.plain_text(content)) STORED;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item_comment DROP COLUMN search_text;
ALTER TABLE thunderdome.project_item DROP COLUMN search_text;
DROP FUNCTION thunderdome.plain_text(TEXT);
-- +goose StatementEnd
