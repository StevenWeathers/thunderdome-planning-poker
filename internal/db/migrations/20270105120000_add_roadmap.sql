-- +goose Up
-- +goose StatementBegin

-- A roadmap belongs to exactly one project, team, department or organization.
CREATE TABLE thunderdome.roadmap (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_roadmap_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    )
);

-- names are unique within the owner, ignoring case
CREATE UNIQUE INDEX roadmap_project_name_unique ON thunderdome.roadmap (project_id, LOWER(name))
    WHERE project_id IS NOT NULL;
CREATE UNIQUE INDEX roadmap_team_name_unique ON thunderdome.roadmap (team_id, LOWER(name))
    WHERE team_id IS NOT NULL;
CREATE UNIQUE INDEX roadmap_department_name_unique ON thunderdome.roadmap (department_id, LOWER(name))
    WHERE department_id IS NOT NULL;
CREATE UNIQUE INDEX roadmap_organization_name_unique ON thunderdome.roadmap (organization_id, LOWER(name))
    WHERE organization_id IS NOT NULL;

-- A roadmap item refers to a work item or a release, so their dates and status stay in one place.
CREATE TABLE thunderdome.roadmap_item (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    roadmap_id UUID NOT NULL REFERENCES thunderdome.roadmap(id) ON DELETE CASCADE,
    item_id UUID REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    release_id UUID REFERENCES thunderdome.project_release(id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_roadmap_item_target CHECK (num_nonnulls(item_id, release_id) = 1)
);

CREATE UNIQUE INDEX roadmap_item_item_unique ON thunderdome.roadmap_item (roadmap_id, item_id)
    WHERE item_id IS NOT NULL;
CREATE UNIQUE INDEX roadmap_item_release_unique ON thunderdome.roadmap_item (roadmap_id, release_id)
    WHERE release_id IS NOT NULL;
CREATE INDEX roadmap_item_item_idx ON thunderdome.roadmap_item (item_id) WHERE item_id IS NOT NULL;
CREATE INDEX roadmap_item_release_idx ON thunderdome.roadmap_item (release_id) WHERE release_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.roadmap_item;
DROP TABLE IF EXISTS thunderdome.roadmap;

-- +goose StatementEnd
