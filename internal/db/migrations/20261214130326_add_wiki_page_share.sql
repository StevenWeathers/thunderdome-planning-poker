-- +goose Up
-- the token of a page's public link, which anyone who has it reads the page with, as roadmaps are shared
ALTER TABLE thunderdome.wiki_page ADD COLUMN share_token TEXT;
CREATE UNIQUE INDEX wiki_page_share_token_unique ON thunderdome.wiki_page (share_token) WHERE share_token IS NOT NULL;

-- +goose Down
DROP INDEX thunderdome.wiki_page_share_token_unique;
ALTER TABLE thunderdome.wiki_page DROP COLUMN share_token;
