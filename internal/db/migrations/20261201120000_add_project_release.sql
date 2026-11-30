-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.project_release (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    start_date DATE,
    target_date DATE,
    released_at TIMESTAMPTZ,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, id)
);
CREATE UNIQUE INDEX idx_project_release_name ON thunderdome.project_release (project_id, LOWER(name));

ALTER TABLE thunderdome.project_item ADD COLUMN release_id UUID;
-- naming the project too keeps an item out of another project's release
ALTER TABLE thunderdome.project_item ADD CONSTRAINT project_item_release_fkey
    FOREIGN KEY (project_id, release_id) REFERENCES thunderdome.project_release (project_id, id)
    ON DELETE SET NULL (release_id);
CREATE INDEX idx_project_item_release_id ON thunderdome.project_item (release_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item DROP COLUMN release_id;
DROP TABLE thunderdome.project_release;
-- +goose StatementEnd
