-- +goose Up
-- +goose StatementBegin
-- The page a wiki opens on when none is named, which goes back to none when the page is removed for good. A page in the
-- trash is told apart where it is read.
ALTER TABLE thunderdome.wiki ADD COLUMN home_page_id UUID;
ALTER TABLE thunderdome.wiki ADD CONSTRAINT wiki_home_page_fk
    FOREIGN KEY (id, home_page_id) REFERENCES thunderdome.wiki_page (wiki_id, id) ON DELETE SET NULL (home_page_id);

-- Pages an admin keeps listed above the wiki's tree, in the order they were pinned
CREATE TABLE thunderdome.wiki_pinned_page (
    page_id UUID PRIMARY KEY,
    wiki_id UUID NOT NULL,
    pinned_by UUID REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    pinned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (wiki_id, page_id) REFERENCES thunderdome.wiki_page (wiki_id, id) ON DELETE CASCADE
);

CREATE INDEX wiki_pinned_page_wiki_idx ON thunderdome.wiki_pinned_page (wiki_id, pinned_at);

-- The pages a person opened last in a wiki, which is a few for each
CREATE TABLE thunderdome.wiki_page_view (
    user_id UUID NOT NULL REFERENCES thunderdome.users (id) ON DELETE CASCADE,
    page_id UUID NOT NULL,
    wiki_id UUID NOT NULL,
    viewed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, page_id),
    FOREIGN KEY (wiki_id, page_id) REFERENCES thunderdome.wiki_page (wiki_id, id) ON DELETE CASCADE
);

CREATE INDEX wiki_page_view_recent_idx ON thunderdome.wiki_page_view (user_id, wiki_id, viewed_at DESC);

-- How the pages under a page are ordered, and whether they are listed below it
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN children_sort TEXT NOT NULL DEFAULT 'manual' CHECK (children_sort IN ('manual', 'title', 'changed')),
    ADD COLUMN show_children BOOLEAN NOT NULL DEFAULT false;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.wiki_page DROP COLUMN show_children, DROP COLUMN children_sort;
DROP TABLE thunderdome.wiki_page_view;
DROP TABLE thunderdome.wiki_pinned_page;
ALTER TABLE thunderdome.wiki DROP CONSTRAINT wiki_home_page_fk;
ALTER TABLE thunderdome.wiki DROP COLUMN home_page_id;
-- +goose StatementEnd
