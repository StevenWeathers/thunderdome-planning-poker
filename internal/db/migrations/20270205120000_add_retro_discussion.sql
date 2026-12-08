-- +goose Up
-- +goose StatementBegin
-- retros are given a discussion phase after voting unless they are set up without one
ALTER TABLE thunderdome.retro ADD COLUMN discussion_phase BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE thunderdome.retro_settings ADD COLUMN discussion_phase BOOLEAN NOT NULL DEFAULT true;
-- the retros there are did not have one, so they don't gain a phase in the middle of their flow
UPDATE thunderdome.retro SET discussion_phase = false;
-- the group the facilitator has everyone looking at while discussing
ALTER TABLE thunderdome.retro ADD COLUMN focus_group_id UUID REFERENCES thunderdome.retro_group(id) ON DELETE SET NULL;
ALTER TABLE thunderdome.retro_group ADD COLUMN discussed BOOLEAN NOT NULL DEFAULT false;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.retro_group DROP COLUMN discussed;
ALTER TABLE thunderdome.retro DROP COLUMN focus_group_id;
UPDATE thunderdome.retro SET phase = 'vote' WHERE phase = 'discuss';
ALTER TABLE thunderdome.retro_settings DROP COLUMN discussion_phase;
ALTER TABLE thunderdome.retro DROP COLUMN discussion_phase;
-- +goose StatementEnd
