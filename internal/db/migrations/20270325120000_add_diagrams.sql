-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.diagram (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    data JSONB NOT NULL,
    -- goes up with each save, which must say the one it started from
    revision INTEGER NOT NULL DEFAULT 1,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX diagram_project_idx ON thunderdome.diagram (project_id);

-- published copies, which never change, so what points to one stays as it was
CREATE TABLE thunderdome.diagram_version (
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    name TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    data JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (diagram_id, version)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_version;
DROP TABLE thunderdome.diagram;
-- +goose StatementEnd
