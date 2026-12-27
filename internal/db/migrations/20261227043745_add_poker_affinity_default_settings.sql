-- +goose Up
-- +goose StatementBegin
-- organizations, departments and teams can make Affinity Estimation their default, and choose how its sorting starts
ALTER TABLE thunderdome.poker_settings DROP CONSTRAINT IF EXISTS poker_settings_voting_mode_check;
ALTER TABLE thunderdome.poker_settings ALTER COLUMN voting_mode TYPE varchar(8);
ALTER TABLE thunderdome.poker_settings
    ADD CONSTRAINT poker_settings_voting_mode_check CHECK (voting_mode IN ('sync', 'async', 'affinity'));
ALTER TABLE thunderdome.poker_settings ADD COLUMN IF NOT EXISTS affinity_style varchar(5) NOT NULL DEFAULT 'free';
ALTER TABLE thunderdome.poker_settings
    ADD CONSTRAINT poker_settings_affinity_style_check CHECK (affinity_style IN ('free', 'turns'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker_settings DROP CONSTRAINT IF EXISTS poker_settings_affinity_style_check;
ALTER TABLE thunderdome.poker_settings DROP COLUMN IF EXISTS affinity_style;
ALTER TABLE thunderdome.poker_settings DROP CONSTRAINT IF EXISTS poker_settings_voting_mode_check;
UPDATE thunderdome.poker_settings SET voting_mode = 'sync' WHERE voting_mode = 'affinity';
ALTER TABLE thunderdome.poker_settings ALTER COLUMN voting_mode TYPE varchar(5);
ALTER TABLE thunderdome.poker_settings
    ADD CONSTRAINT poker_settings_voting_mode_check CHECK (voting_mode IN ('sync', 'async'));
-- +goose StatementEnd
