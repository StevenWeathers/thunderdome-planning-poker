-- +goose Up
-- +goose StatementBegin
-- NULL while the change awaits the current address, set while it awaits proof of the new one
ALTER TABLE thunderdome.user_email_change ADD COLUMN IF NOT EXISTS new_email character varying(320);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.user_email_change DROP COLUMN IF EXISTS new_email;
-- +goose StatementEnd
