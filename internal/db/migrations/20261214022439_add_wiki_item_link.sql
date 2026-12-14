-- +goose Up
CREATE TABLE thunderdome.wiki_page_item_link (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    PRIMARY KEY (page_id, item_id)
);
CREATE INDEX idx_wiki_page_item_link_item ON thunderdome.wiki_page_item_link (item_id);

-- +goose Down
DROP TABLE thunderdome.wiki_page_item_link;
