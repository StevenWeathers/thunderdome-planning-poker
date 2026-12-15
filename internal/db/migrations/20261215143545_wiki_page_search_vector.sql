-- +goose Up
-- +goose StatementBegin
-- What wiki search matches and ranks. A page's words are kept as they are written and as their stems, so that a search
-- finds "running" for "run" and still finds a word by its start, whatever language it is in. The title counts for the
-- most. Only the first 100,000 characters of a page are searched, as a text search vector can't hold more than 1 MB.
ALTER TABLE thunderdome.wiki_page ADD COLUMN search_vector TSVECTOR
    GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', title), 'A') ||
        setweight(to_tsvector('english', title), 'A') ||
        setweight(to_tsvector('simple', left(thunderdome.plain_text(body_html), 100000)), 'D') ||
        setweight(to_tsvector('english', left(thunderdome.plain_text(body_html), 100000)), 'D')
    ) STORED;

CREATE INDEX wiki_page_search_vector_idx ON thunderdome.wiki_page USING GIN (search_vector);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.wiki_page_search_vector_idx;
ALTER TABLE thunderdome.wiki_page DROP COLUMN search_vector;
-- +goose StatementEnd
