-- +goose Up
-- labels are kept per wiki, and a page has some of them
CREATE TABLE thunderdome.wiki_label (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (wiki_id, id)
);

-- a name is used once in a wiki, whatever its case
CREATE UNIQUE INDEX wiki_label_name_unique ON thunderdome.wiki_label (wiki_id, lower(name));

CREATE TABLE thunderdome.wiki_page_label (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES thunderdome.wiki_label(id) ON DELETE CASCADE,
    PRIMARY KEY (page_id, label_id)
);

CREATE INDEX wiki_page_label_label_idx ON thunderdome.wiki_page_label (label_id);

-- A page's owner is who made it until someone is chosen, so no owner is kept for most pages and one whose account is
-- gone is its creator's again. The review date is the day the page should next be checked, and review_notified_for the
-- date the owner was last told was due, so that they are told once for each.
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN owner_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN review_by DATE,
    ADD COLUMN review_notified_for DATE;

CREATE INDEX wiki_page_review_idx ON thunderdome.wiki_page (review_by)
    WHERE review_by IS NOT NULL AND deleted_at IS NULL;

-- +goose Down
DROP INDEX thunderdome.wiki_page_review_idx;
ALTER TABLE thunderdome.wiki_page
    DROP COLUMN review_notified_for,
    DROP COLUMN review_by,
    DROP COLUMN owner_id;
DROP TABLE thunderdome.wiki_page_label;
DROP TABLE thunderdome.wiki_label;
