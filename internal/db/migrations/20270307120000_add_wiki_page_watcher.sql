-- +goose Up
-- +goose StatementBegin

-- who follows a wiki page, and whether the pages under it too. A row with watching false is a choice to stop, which
-- writing, commenting or being mentioned doesn't undo.
CREATE TABLE thunderdome.wiki_page_watcher (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    watching BOOLEAN NOT NULL DEFAULT TRUE,
    include_children BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (page_id, user_id)
);

CREATE INDEX wiki_page_watcher_user_idx ON thunderdome.wiki_page_watcher (user_id);

-- whether a person wants changes to the wiki pages they watch emailed, and to start watching the pages they write,
-- comment on or are mentioned in
ALTER TABLE thunderdome.user_item_email_preference ADD COLUMN wiki boolean NOT NULL DEFAULT true;
ALTER TABLE thunderdome.user_item_email_preference ADD COLUMN wiki_auto_watch boolean NOT NULL DEFAULT true;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.user_item_email_preference DROP COLUMN IF EXISTS wiki_auto_watch;
ALTER TABLE thunderdome.user_item_email_preference DROP COLUMN IF EXISTS wiki;
DROP TABLE IF EXISTS thunderdome.wiki_page_watcher;

-- +goose StatementEnd
