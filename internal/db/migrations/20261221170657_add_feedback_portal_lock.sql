-- +goose Up
-- +goose StatementBegin

-- An admin's lock on a feedback portal, kept apart from enabled so that the project can't undo it. While
-- share_locked_at is set the portal isn't served to the public and can't be turned on. The columns are named as those
-- of the other things that are shared publicly.
ALTER TABLE thunderdome.feedback_portal
    ADD COLUMN share_locked_at TIMESTAMPTZ,
    ADD COLUMN share_locked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN share_lock_reason TEXT NOT NULL DEFAULT '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.feedback_portal
    DROP COLUMN share_locked_at, DROP COLUMN share_locked_by, DROP COLUMN share_lock_reason;

-- +goose StatementEnd
