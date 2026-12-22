-- +goose Up
-- +goose StatementBegin
-- how long a new sprint is suggested to be, for projects without cycles turned on
ALTER TABLE thunderdome.project_setting
    ADD COLUMN sprint_weeks SMALLINT NOT NULL DEFAULT 2 CHECK (sprint_weeks BETWEEN 1 AND 26);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_setting DROP COLUMN sprint_weeks;
-- +goose StatementEnd
