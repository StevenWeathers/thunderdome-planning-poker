-- +goose Up
-- a public link can cover the pages below its page as well, as they are when read, so ones added later are included
ALTER TABLE thunderdome.wiki_page ADD COLUMN share_subpages BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE thunderdome.wiki_page DROP COLUMN share_subpages;
