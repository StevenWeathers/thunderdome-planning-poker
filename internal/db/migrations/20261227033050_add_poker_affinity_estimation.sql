-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.poker
    ALTER COLUMN voting_mode TYPE varchar(8),
    ADD COLUMN IF NOT EXISTS affinity_phase varchar(9);
ALTER TABLE thunderdome.poker
    DROP CONSTRAINT IF EXISTS poker_voting_mode_check;
ALTER TABLE thunderdome.poker
    ADD CONSTRAINT poker_voting_mode_check CHECK (voting_mode IN ('sync', 'async', 'affinity')),
    ADD CONSTRAINT poker_affinity_phase_check CHECK (affinity_phase IN ('setup', 'sorting', 'review', 'confirmed')),
    -- only affinity games have this phase
    ADD CONSTRAINT poker_affinity_phase_mode_check CHECK ((voting_mode = 'affinity') = (affinity_phase IS NOT NULL));
ALTER TABLE thunderdome.poker_story
    -- the size column the card is in, NULL while unsized
    ADD COLUMN IF NOT EXISTS affinity_column text,
    -- the column it was last sized in and who put it there, to count disagreements
    ADD COLUMN IF NOT EXISTS affinity_last_column text,
    ADD COLUMN IF NOT EXISTS affinity_moved_by uuid,
    ADD COLUMN IF NOT EXISTS affinity_contest_moves integer NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker_story
    DROP COLUMN IF EXISTS affinity_column,
    DROP COLUMN IF EXISTS affinity_last_column,
    DROP COLUMN IF EXISTS affinity_moved_by,
    DROP COLUMN IF EXISTS affinity_contest_moves;
ALTER TABLE thunderdome.poker
    DROP CONSTRAINT IF EXISTS poker_affinity_phase_mode_check,
    DROP CONSTRAINT IF EXISTS poker_voting_mode_check,
    DROP COLUMN IF EXISTS affinity_phase;
UPDATE thunderdome.poker SET voting_mode = 'sync' WHERE voting_mode = 'affinity';
ALTER TABLE thunderdome.poker
    ALTER COLUMN voting_mode TYPE varchar(5),
    ADD CONSTRAINT poker_voting_mode_check CHECK (voting_mode IN ('sync', 'async'));
-- +goose StatementEnd
