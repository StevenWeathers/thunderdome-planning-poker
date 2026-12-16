-- +goose Up
-- +goose StatementBegin
-- the instances of the app that are running, each saying so every few seconds, so one that starts can tell whether it
-- is the only one. UNLOGGED as a row lasts seconds, and losing the table in a crash only means every instance is gone.
CREATE UNLOGGED TABLE thunderdome.instance (
    instance_id TEXT PRIMARY KEY,
    beat_at     TIMESTAMPTZ NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.instance;
-- +goose StatementEnd
