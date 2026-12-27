-- +goose Up
-- +goose StatementBegin
-- when an affinity game's estimates were first confirmed, a reopened game keeps its points
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_confirmed_date timestamp with time zone;
UPDATE thunderdome.poker SET affinity_confirmed_date = updated_date WHERE affinity_phase = 'confirmed';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_confirmed_date;
-- +goose StatementEnd
