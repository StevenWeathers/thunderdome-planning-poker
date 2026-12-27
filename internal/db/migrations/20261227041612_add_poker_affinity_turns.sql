-- +goose Up
-- +goose StatementBegin
-- Affinity Estimation sorting is free or in turns. Turns keep the order people take them in, whose turn it is, and who
-- has passed since a card last moved. The count of changes lets pages drop one that arrives after a newer one.
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_style varchar(5) NOT NULL DEFAULT 'free';
ALTER TABLE thunderdome.poker ADD CONSTRAINT poker_affinity_style_check CHECK (affinity_style IN ('free', 'turns'));
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_turn_user uuid;
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_turn_order uuid[] NOT NULL DEFAULT '{}';
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_passed uuid[] NOT NULL DEFAULT '{}';
ALTER TABLE thunderdome.poker ADD COLUMN IF NOT EXISTS affinity_turn_seq bigint NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_turn_seq;
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_passed;
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_turn_order;
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_turn_user;
ALTER TABLE thunderdome.poker DROP CONSTRAINT IF EXISTS poker_affinity_style_check;
ALTER TABLE thunderdome.poker DROP COLUMN IF EXISTS affinity_style;
-- +goose StatementEnd
