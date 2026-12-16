-- +goose Up
-- +goose StatementBegin

-- Whether posting and voting on a portal needs an account. Existing portals stay open to anyone.
ALTER TABLE thunderdome.feedback_portal ADD COLUMN require_login BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.feedback_portal DROP COLUMN require_login;

-- +goose StatementEnd
