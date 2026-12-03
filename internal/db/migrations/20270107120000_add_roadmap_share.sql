-- +goose Up
-- +goose StatementBegin

-- A roadmap with a share token can be read by anyone who has the link, without signing in.
ALTER TABLE thunderdome.roadmap ADD COLUMN share_token TEXT;
CREATE UNIQUE INDEX roadmap_share_token_unique ON thunderdome.roadmap (share_token) WHERE share_token IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS thunderdome.roadmap_share_token_unique;
ALTER TABLE thunderdome.roadmap DROP COLUMN IF EXISTS share_token;

-- +goose StatementEnd
