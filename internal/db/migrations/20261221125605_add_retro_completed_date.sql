-- +goose Up
-- +goose StatementBegin
-- when the retro reached its completed phase, which updated_date stops saying once the retro is edited
ALTER TABLE thunderdome.retro ADD COLUMN completed_date TIMESTAMPTZ;
UPDATE thunderdome.retro SET completed_date = updated_date WHERE phase = 'completed';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.retro DROP COLUMN completed_date;
-- +goose StatementEnd
