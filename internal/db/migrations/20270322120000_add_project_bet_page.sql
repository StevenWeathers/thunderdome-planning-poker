-- +goose Up
-- +goose StatementBegin
-- a scope of a pitch that can be cut
ALTER TABLE thunderdome.project_item ADD COLUMN nice_to_have boolean NOT NULL DEFAULT false;

-- when work first began on a pitch since it was bet on, which its appetite is counted from
ALTER TABLE thunderdome.project_item_pitch ADD COLUMN started_at timestamp with time zone;

ALTER TABLE thunderdome.project_setting ADD COLUMN big_appetite_weeks integer NOT NULL DEFAULT 6
    CHECK (big_appetite_weeks BETWEEN 1 AND 26);
ALTER TABLE thunderdome.project_setting ADD COLUMN small_appetite_weeks integer NOT NULL DEFAULT 2
    CHECK (small_appetite_weeks BETWEEN 1 AND 26);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_setting DROP COLUMN small_appetite_weeks;
ALTER TABLE thunderdome.project_setting DROP COLUMN big_appetite_weeks;
ALTER TABLE thunderdome.project_item_pitch DROP COLUMN started_at;
ALTER TABLE thunderdome.project_item DROP COLUMN nice_to_have;
-- +goose StatementEnd
