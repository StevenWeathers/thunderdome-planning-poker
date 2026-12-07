-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.storyboard_goal
    ADD COLUMN IF NOT EXISTS description text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.storyboard_goal
    DROP COLUMN IF EXISTS description;
-- +goose StatementEnd
