-- +goose Up
-- +goose StatementBegin

-- A sketchboard belongs to exactly one project, team, department or organization.
CREATE TABLE thunderdome.sketchboard (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    -- goes up each time the elements are saved
    revision INTEGER NOT NULL DEFAULT 1,
    -- kept with each save, so listing boards doesn't count the elements of them all
    element_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_sketchboard_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    )
);

CREATE INDEX sketchboard_project_idx ON thunderdome.sketchboard (project_id) WHERE project_id IS NOT NULL;
CREATE INDEX sketchboard_team_idx ON thunderdome.sketchboard (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX sketchboard_department_idx ON thunderdome.sketchboard (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX sketchboard_organization_idx ON thunderdome.sketchboard (organization_id)
    WHERE organization_id IS NOT NULL;

-- One row per element, so saving a change writes what changed rather than the whole board.
CREATE TABLE thunderdome.sketchboard_element (
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    id VARCHAR(32) NOT NULL,
    -- stacking order, back to front
    position INTEGER NOT NULL,
    data JSONB NOT NULL,
    PRIMARY KEY (sketchboard_id, id)
);

-- a board is read back to front, and a thumbnail only its first elements
CREATE INDEX sketchboard_element_position_idx ON thunderdome.sketchboard_element (sketchboard_id, position, id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.sketchboard_element;
DROP TABLE IF EXISTS thunderdome.sketchboard;

-- +goose StatementEnd
