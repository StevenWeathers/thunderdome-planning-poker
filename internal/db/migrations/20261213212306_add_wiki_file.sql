-- +goose Up
-- +goose StatementBegin
-- images uploaded into a wiki's pages, readable by those who can read the wiki. The bytes are in the row unless the
-- site keeps files elsewhere, as for project_image.
CREATE TABLE thunderdome.wiki_file (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki (id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    content_type VARCHAR(32) NOT NULL,
    size INTEGER NOT NULL,
    data BYTEA,
    storage TEXT NOT NULL DEFAULT 'database',
    storage_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT wiki_file_storage_check CHECK (
        (storage = 'database' AND data IS NOT NULL AND storage_key IS NULL)
        OR (storage <> 'database' AND data IS NULL AND storage_key IS NOT NULL))
);

CREATE INDEX wiki_file_wiki_id_idx ON thunderdome.wiki_file (wiki_id);
CREATE INDEX wiki_file_storage_key_idx ON thunderdome.wiki_file (storage, storage_key)
    WHERE storage_key IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.wiki_file;
-- +goose StatementEnd
