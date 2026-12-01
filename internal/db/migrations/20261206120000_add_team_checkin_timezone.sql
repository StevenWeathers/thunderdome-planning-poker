-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.team ADD COLUMN checkin_timezone TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.team DROP COLUMN checkin_timezone;
-- +goose StatementEnd
