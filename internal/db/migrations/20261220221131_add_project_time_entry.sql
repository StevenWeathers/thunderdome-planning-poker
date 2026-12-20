-- +goose Up
-- +goose StatementBegin
-- what a project's time is logged against when it isn't a work item, such as a standup or a retro
CREATE TABLE thunderdome.project_time_category (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name VARCHAR(50) NOT NULL,
    color VARCHAR(20) NOT NULL DEFAULT 'gray',
    sort_order INTEGER NOT NULL DEFAULT 0,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (project_id, id)
);
CREATE UNIQUE INDEX idx_project_time_category_name ON thunderdome.project_time_category (project_id, LOWER(name));

-- time people spent on a project that isn't tied to a work item
CREATE TABLE thunderdome.project_time_entry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    category_id UUID NOT NULL,
    sprint_id UUID,
    minutes INTEGER NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
    started_at TIMESTAMPTZ NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    -- what the time came from, such as a scheduled ceremony or a game, kept so it isn't logged twice
    ceremony_id UUID,
    source_type VARCHAR(20),
    source_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- naming the project too keeps an entry out of another project's category or sprint
    FOREIGN KEY (project_id, category_id) REFERENCES thunderdome.project_time_category (project_id, id),
    FOREIGN KEY (project_id, sprint_id) REFERENCES thunderdome.project_sprint (project_id, id)
        ON DELETE SET NULL (sprint_id),
    CHECK ((source_type IS NULL) = (source_id IS NULL))
);
CREATE INDEX idx_project_time_entry_project ON thunderdome.project_time_entry (project_id, started_at);
CREATE INDEX idx_project_time_entry_user ON thunderdome.project_time_entry (user_id, started_at);
CREATE INDEX idx_project_time_entry_category ON thunderdome.project_time_entry (category_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_time_entry;
DROP TABLE thunderdome.project_time_category;
-- +goose StatementEnd
