-- +goose Up
-- +goose StatementBegin

-- A diagram's public link. share_version is the published version it shows, the newest one when NULL. The lock is an
-- admin's, as the other content with public links has it: while share_locked_at is set the diagram isn't served and no
-- link can be made.
ALTER TABLE thunderdome.diagram
    ADD COLUMN share_token TEXT,
    ADD COLUMN share_version INTEGER,
    ADD COLUMN share_locked_at TIMESTAMPTZ,
    ADD COLUMN share_locked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN share_lock_reason TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX diagram_share_token_unique ON thunderdome.diagram (share_token) WHERE share_token IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX thunderdome.diagram_share_token_unique;
ALTER TABLE thunderdome.diagram
    DROP COLUMN share_token, DROP COLUMN share_version, DROP COLUMN share_locked_at,
    DROP COLUMN share_locked_by, DROP COLUMN share_lock_reason;

-- +goose StatementEnd
