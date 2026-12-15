-- +goose Up
-- +goose StatementBegin

-- a page that can only be read, or only be changed, by some. A page with no row has no restriction of its own, and
-- the pages under a page that has one are held to it as well. The page's owner and the admins of the wiki's owner
-- are always let in.
CREATE TABLE thunderdome.wiki_page_restriction (
    page_id UUID PRIMARY KEY REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    read_restricted BOOLEAN NOT NULL DEFAULT FALSE,
    edit_restricted BOOLEAN NOT NULL DEFAULT FALSE,
    updated_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX wiki_page_restriction_wiki_idx ON thunderdome.wiki_page_restriction (wiki_id);

-- the people a restricted page is let into: to read it, or to change it as well
CREATE TABLE thunderdome.wiki_page_restriction_user (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page_restriction(page_id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    can_edit BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (page_id, user_id)
);

CREATE INDEX wiki_page_restriction_user_idx ON thunderdome.wiki_page_restriction_user (user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.wiki_page_restriction_user;
DROP TABLE IF EXISTS thunderdome.wiki_page_restriction;

-- +goose StatementEnd
