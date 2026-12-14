-- +goose Up
-- the wiki pages a person marked as favorites, which only they see
CREATE TABLE thunderdome.wiki_page_favorite (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (page_id, user_id)
);

CREATE INDEX wiki_page_favorite_user_idx ON thunderdome.wiki_page_favorite (user_id);

-- +goose Down
DROP TABLE thunderdome.wiki_page_favorite;
