-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.retro_item_comment
    ADD COLUMN IF NOT EXISTS parent_id uuid REFERENCES thunderdome.retro_item_comment(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS retro_item_comment_parent_id_idx ON thunderdome.retro_item_comment USING btree (parent_id);

ALTER TABLE thunderdome.retro_action_comment
    ADD COLUMN IF NOT EXISTS parent_id uuid REFERENCES thunderdome.retro_action_comment(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS retro_action_comment_parent_id_idx ON thunderdome.retro_action_comment USING btree (parent_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS thunderdome.retro_action_comment_parent_id_idx;
ALTER TABLE thunderdome.retro_action_comment DROP COLUMN IF EXISTS parent_id;
DROP INDEX IF EXISTS thunderdome.retro_item_comment_parent_id_idx;
ALTER TABLE thunderdome.retro_item_comment DROP COLUMN IF EXISTS parent_id;
-- +goose StatementEnd
