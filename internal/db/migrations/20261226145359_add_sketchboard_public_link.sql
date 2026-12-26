-- +goose Up
-- +goose StatementBegin
-- a board's view only public link, and the lock an admin can put on sharing it
ALTER TABLE thunderdome.sketchboard
    ADD COLUMN share_token TEXT,
    -- the published version shown, the newest when null
    ADD COLUMN share_version INTEGER,
    ADD COLUMN share_locked_at TIMESTAMPTZ,
    ADD COLUMN share_locked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN share_lock_reason TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX sketchboard_share_token_idx ON thunderdome.sketchboard (share_token);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.sketchboard
    DROP COLUMN share_token,
    DROP COLUMN share_version,
    DROP COLUMN share_locked_at,
    DROP COLUMN share_locked_by,
    DROP COLUMN share_lock_reason;
-- +goose StatementEnd
