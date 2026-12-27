-- +goose Up
-- +goose StatementBegin

-- What shipped in a release, written by project admins. published_at is set while the notes are public on the feedback
-- portal, first_published_at once they ever were.
CREATE TABLE thunderdome.project_release_notes (
    release_id UUID PRIMARY KEY REFERENCES thunderdome.project_release(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    version INTEGER NOT NULL DEFAULT 1,
    published_at TIMESTAMPTZ,
    first_published_at TIMESTAMPTZ,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX project_release_notes_project_idx ON thunderdome.project_release_notes (project_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.project_release_notes;

-- +goose StatementEnd
