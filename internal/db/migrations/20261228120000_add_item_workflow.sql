-- +goose Up
-- +goose StatementBegin
-- which status an item of a type can move to from another, owned by an organization, department or team. A status
-- with no rows here can move to any status.
CREATE TABLE thunderdome.item_workflow_transition (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    type_id UUID NOT NULL REFERENCES thunderdome.item_type(id) ON DELETE CASCADE,
    from_status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    to_status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT item_workflow_transition_one_owner CHECK (
        (team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (team_id IS NULL AND organization_id IS NOT NULL)
    ),
    CONSTRAINT item_workflow_transition_differs CHECK (from_status_id <> to_status_id),
    CONSTRAINT item_workflow_transition_unique
        UNIQUE NULLS NOT DISTINCT (organization_id, department_id, team_id, type_id, from_status_id, to_status_id)
);

-- the fields an item of a type needs filled in to enter a status
CREATE TABLE thunderdome.item_workflow_requirement (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    type_id UUID NOT NULL REFERENCES thunderdome.item_type(id) ON DELETE CASCADE,
    status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    field VARCHAR(32) NOT NULL CHECK (
        field IN ('assignee', 'storyPoints', 'priority', 'description', 'labels', 'startDate', 'endDate')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT item_workflow_requirement_one_owner CHECK (
        (team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (team_id IS NULL AND organization_id IS NOT NULL)
    ),
    CONSTRAINT item_workflow_requirement_unique
        UNIQUE NULLS NOT DISTINCT (organization_id, department_id, team_id, type_id, status_id, field)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.item_workflow_requirement;
DROP TABLE thunderdome.item_workflow_transition;
-- +goose StatementEnd
