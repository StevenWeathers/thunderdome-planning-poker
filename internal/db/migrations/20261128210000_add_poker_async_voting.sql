-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.poker
    ADD COLUMN IF NOT EXISTS voting_mode varchar(5) NOT NULL DEFAULT 'sync',
    ADD COLUMN IF NOT EXISTS async_phase varchar(6),
    ADD COLUMN IF NOT EXISTS voting_deadline timestamp with time zone;
ALTER TABLE thunderdome.poker
    ADD CONSTRAINT poker_voting_mode_check CHECK (voting_mode IN ('sync', 'async')),
    ADD CONSTRAINT poker_async_phase_check CHECK (async_phase IN ('setup', 'voting', 'review')),
    -- only async games have a phase
    ADD CONSTRAINT poker_async_phase_mode_check CHECK ((voting_mode = 'async') = (async_phase IS NOT NULL));
ALTER TABLE thunderdome.poker_settings
    ADD COLUMN IF NOT EXISTS voting_mode varchar(5) NOT NULL DEFAULT 'sync';
ALTER TABLE thunderdome.poker_settings
    ADD CONSTRAINT poker_settings_voting_mode_check CHECK (voting_mode IN ('sync', 'async'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker_settings DROP COLUMN IF EXISTS voting_mode;
ALTER TABLE thunderdome.poker
    DROP CONSTRAINT IF EXISTS poker_async_phase_mode_check,
    DROP COLUMN IF EXISTS voting_mode,
    DROP COLUMN IF EXISTS async_phase,
    DROP COLUMN IF EXISTS voting_deadline;
-- +goose StatementEnd
