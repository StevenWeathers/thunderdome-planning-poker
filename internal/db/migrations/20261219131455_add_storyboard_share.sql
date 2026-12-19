-- +goose Up
-- +goose StatementBegin
-- the secret of a storyboard's view only link, NULL while it isn't shared
ALTER TABLE thunderdome.storyboard ADD COLUMN share_token TEXT;
CREATE UNIQUE INDEX idx_storyboard_share_token ON thunderdome.storyboard(share_token) WHERE share_token IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_storyboard_share_token;
ALTER TABLE thunderdome.storyboard DROP COLUMN share_token;
-- +goose StatementEnd
