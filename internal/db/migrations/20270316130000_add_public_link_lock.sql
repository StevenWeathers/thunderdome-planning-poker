-- +goose Up
-- +goose StatementBegin

-- An admin's lock on public sharing, kept apart from share_token so that it outlasts what clears the token. While
-- share_locked_at is set the content isn't served by a public link and none can be made.
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN share_locked_at TIMESTAMPTZ,
    ADD COLUMN share_locked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN share_lock_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE thunderdome.storyboard
    ADD COLUMN share_locked_at TIMESTAMPTZ,
    ADD COLUMN share_locked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN share_lock_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE thunderdome.roadmap
    ADD COLUMN share_locked_at TIMESTAMPTZ,
    ADD COLUMN share_locked_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN share_lock_reason TEXT NOT NULL DEFAULT '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.wiki_page
    DROP COLUMN share_locked_at, DROP COLUMN share_locked_by, DROP COLUMN share_lock_reason;
ALTER TABLE thunderdome.storyboard
    DROP COLUMN share_locked_at, DROP COLUMN share_locked_by, DROP COLUMN share_lock_reason;
ALTER TABLE thunderdome.roadmap
    DROP COLUMN share_locked_at, DROP COLUMN share_locked_by, DROP COLUMN share_lock_reason;

-- +goose StatementEnd
