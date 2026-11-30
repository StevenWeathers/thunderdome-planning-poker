-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.project_sprint (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    goal TEXT NOT NULL DEFAULT '',
    start_date DATE,
    end_date DATE,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, id)
);
CREATE UNIQUE INDEX idx_project_sprint_name ON thunderdome.project_sprint (project_id, LOWER(name));
-- a project runs one sprint at a time
CREATE UNIQUE INDEX idx_project_sprint_active ON thunderdome.project_sprint (project_id)
    WHERE started_at IS NOT NULL AND completed_at IS NULL;

ALTER TABLE thunderdome.project_item ADD COLUMN sprint_id UUID;
-- naming the project too keeps an item out of another project's sprint
ALTER TABLE thunderdome.project_item ADD CONSTRAINT project_item_sprint_fkey
    FOREIGN KEY (project_id, sprint_id) REFERENCES thunderdome.project_sprint (project_id, id)
    ON DELETE SET NULL (sprint_id);
CREATE INDEX idx_project_item_sprint_id ON thunderdome.project_item (sprint_id);

-- what was in a sprint when it started and when it was completed, kept so its figures don't change afterwards. The
-- points are those counted then, null when skipped or not a number.
CREATE TABLE thunderdome.project_sprint_item (
    sprint_id UUID NOT NULL REFERENCES thunderdome.project_sprint(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    at_start BOOLEAN NOT NULL DEFAULT FALSE,
    start_points NUMERIC,
    at_end BOOLEAN NOT NULL DEFAULT FALSE,
    end_points NUMERIC,
    end_unestimated BOOLEAN NOT NULL DEFAULT FALSE,
    end_category TEXT,
    PRIMARY KEY (sprint_id, item_id)
);
CREATE INDEX idx_project_sprint_item_item_id ON thunderdome.project_sprint_item (item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_sprint_item;
ALTER TABLE thunderdome.project_item DROP COLUMN sprint_id;
DROP TABLE thunderdome.project_sprint;
-- +goose StatementEnd
