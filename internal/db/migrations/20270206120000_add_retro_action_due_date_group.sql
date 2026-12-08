-- +goose Up
-- +goose StatementBegin
-- when an action item is due, a date without a time of day
ALTER TABLE thunderdome.retro_action ADD COLUMN due_date DATE;
-- the group of feedback an action item came out of, kept if the group is later removed
ALTER TABLE thunderdome.retro_action ADD COLUMN group_id UUID REFERENCES thunderdome.retro_group(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS retro_action_group_id_idx ON thunderdome.retro_action USING btree (group_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS thunderdome.retro_action_group_id_idx;
ALTER TABLE thunderdome.retro_action DROP COLUMN group_id;
ALTER TABLE thunderdome.retro_action DROP COLUMN due_date;
-- +goose StatementEnd
