-- +goose Up
-- what people say about a wiki page, kept in its own tables as docs/adr/0001 describes
CREATE TABLE thunderdome.wiki_page_comment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES thunderdome.wiki_page_comment(id) ON DELETE CASCADE,
    comment TEXT NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX wiki_page_comment_page_idx ON thunderdome.wiki_page_comment (page_id);
CREATE INDEX wiki_page_comment_parent_idx ON thunderdome.wiki_page_comment (parent_id);
CREATE INDEX wiki_page_comment_user_idx ON thunderdome.wiki_page_comment (user_id);

CREATE TABLE thunderdome.wiki_page_comment_reaction (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id UUID NOT NULL REFERENCES thunderdome.wiki_page_comment(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction TEXT NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, comment_id, reaction)
);

CREATE INDEX wiki_page_comment_reaction_comment_idx ON thunderdome.wiki_page_comment_reaction (comment_id);

-- +goose Down
DROP TABLE thunderdome.wiki_page_comment_reaction;
DROP TABLE thunderdome.wiki_page_comment;
