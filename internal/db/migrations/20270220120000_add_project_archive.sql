-- +goose Up
-- +goose StatementBegin
-- an archived project is read only and leaves the way of active work, it is restored by clearing the columns
ALTER TABLE thunderdome.project ADD COLUMN archived_at TIMESTAMPTZ;
ALTER TABLE thunderdome.project ADD COLUMN archived_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project DROP COLUMN archived_by;
ALTER TABLE thunderdome.project DROP COLUMN archived_at;
-- +goose StatementEnd
