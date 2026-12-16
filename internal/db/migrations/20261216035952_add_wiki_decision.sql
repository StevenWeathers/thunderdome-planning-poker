-- +goose Up
-- +goose StatementBegin
-- A wiki page that is a decision record. number counts the records of the wiki from 1 and is not reused, decision_seq
-- being the last given. supersedes_page_id is the record this one replaces, the replaced record's status being
-- superseded. decided_on is the day the decision was made, empty until it is.
ALTER TABLE thunderdome.wiki ADD COLUMN decision_seq INTEGER NOT NULL DEFAULT 0;

CREATE TABLE thunderdome.wiki_decision (
    page_id UUID PRIMARY KEY REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    number INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'proposed'
        CHECK (status IN ('proposed', 'accepted', 'rejected', 'deprecated', 'superseded')),
    decided_on DATE,
    supersedes_page_id UUID REFERENCES thunderdome.wiki_page(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (wiki_id, number)
);

CREATE INDEX wiki_decision_supersedes_idx ON thunderdome.wiki_decision (supersedes_page_id)
    WHERE supersedes_page_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
DROP TABLE thunderdome.wiki_decision;
ALTER TABLE thunderdome.wiki DROP COLUMN decision_seq;
