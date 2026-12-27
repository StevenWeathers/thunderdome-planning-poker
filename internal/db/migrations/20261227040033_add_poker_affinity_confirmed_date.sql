-- +goose Up
-- +goose StatementBegin
-- when an affinity game's estimates were first confirmed, a reopened game keeps its points and the columns they
-- came from
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_confirmed_date timestamp with time zone;
ALTER TABLE thunderdome.poker_story ADD COLUMN IF NOT EXISTS affinity_confirmed_column text;
UPDATE thunderdome.poker_story s SET affinity_confirmed_column = s.affinity_column
    FROM thunderdome.poker p WHERE p.id = s.poker_id AND p.affinity_phase = 'confirmed';
UPDATE thunderdome.poker SET affinity_confirmed_date = updated_date WHERE affinity_phase = 'confirmed';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker_story DROP COLUMN IF EXISTS affinity_confirmed_column;
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_confirmed_date;
-- +goose StatementEnd
