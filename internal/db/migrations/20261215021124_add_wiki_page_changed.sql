-- +goose Up
-- +goose StatementBegin
-- the last change of a page, for the wiki's recent changes. A move or restore isn't a save, so updated_at can't hold it
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN change_kind TEXT NOT NULL DEFAULT 'created'
        CHECK (change_kind IN ('created', 'edited', 'moved', 'restored')),
    ADD COLUMN changed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- left empty for a page only created, which is by whoever made it
    ADD COLUMN changed_by UUID REFERENCES thunderdome.users (id) ON DELETE SET NULL;

UPDATE thunderdome.wiki_page SET changed_at = created_at WHERE version = 1;
UPDATE thunderdome.wiki_page SET change_kind = 'edited', changed_at = updated_at, changed_by = updated_by
WHERE version > 1;

CREATE INDEX wiki_page_changed_idx ON thunderdome.wiki_page (wiki_id, changed_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.wiki_page_changed_idx;
ALTER TABLE thunderdome.wiki_page DROP COLUMN change_kind, DROP COLUMN changed_at, DROP COLUMN changed_by;
-- +goose StatementEnd
