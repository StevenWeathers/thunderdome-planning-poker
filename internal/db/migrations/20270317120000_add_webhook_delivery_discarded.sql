-- +goose Up
-- +goose StatementBegin
-- an app admin can stop a delivery being tried, it stays in its webhook's log as failed
ALTER TABLE thunderdome.project_webhook_delivery ADD COLUMN discarded_at TIMESTAMPTZ;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_webhook_delivery DROP COLUMN discarded_at;
-- +goose StatementEnd
