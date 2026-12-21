-- +goose Up
-- +goose StatementBegin
-- the latest run of each background job, from whichever instance ran it last
CREATE TABLE thunderdome.background_job (
    name text PRIMARY KEY,
    last_started_at timestamptz,
    last_finished_at timestamptz,
    last_error text NOT NULL DEFAULT '',
    last_error_at timestamptz
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.background_job;
-- +goose StatementEnd
