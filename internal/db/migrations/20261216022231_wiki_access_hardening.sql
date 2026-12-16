-- +goose Up
-- A verification is of a version of the page, which later saves are compared with by what they changed and not by how
-- long the page is. Pages verified before this are taken as verified as they are now.
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN verified_version INTEGER,
    DROP COLUMN verified_length;
UPDATE thunderdome.wiki_page SET verified_version = version WHERE verified_at IS NOT NULL;

-- share_admin_only has only the admins of a wiki's owner add pages under one whose public link covers its sub pages,
-- as a page put there is public at once
ALTER TABLE thunderdome.wiki
    ADD COLUMN share_admin_only BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE thunderdome.wiki
    DROP COLUMN share_admin_only;
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN verified_length INTEGER NOT NULL DEFAULT 0,
    DROP COLUMN verified_version;
UPDATE thunderdome.wiki_page SET verified_length = length(body_html) + length(markdown) WHERE verified_at IS NOT NULL;
