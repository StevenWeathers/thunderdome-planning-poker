-- +goose Up
-- how a wiki page is told apart: an emoji beside its title, and a color or image across its top
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN icon TEXT NOT NULL DEFAULT '',
    ADD COLUMN cover TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE thunderdome.wiki_page
    DROP COLUMN icon,
    DROP COLUMN cover;
