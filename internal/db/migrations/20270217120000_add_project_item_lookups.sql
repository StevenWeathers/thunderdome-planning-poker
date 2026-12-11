-- +goose Up
-- +goose StatementBegin
-- A project can have item types, statuses and priorities of its own, hide the ones it inherits and set workflow rules,
-- below the team, department and organization it belongs to. A row owned by a project names no other owner.
ALTER TABLE thunderdome.item_type
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_type_check,
    ADD CONSTRAINT item_type_check CHECK (
        (department_id IS NULL OR organization_id IS NOT NULL)
        AND (project_id IS NULL OR num_nonnulls(organization_id, department_id, team_id) = 0)),
    DROP CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key,
    ADD CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key
        UNIQUE NULLS NOT DISTINCT (type_key, organization_id, department_id, team_id, project_id);

ALTER TABLE thunderdome.item_status
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_status_check,
    ADD CONSTRAINT item_status_check CHECK (
        (department_id IS NULL OR organization_id IS NOT NULL)
        AND (project_id IS NULL OR num_nonnulls(organization_id, department_id, team_id) = 0)),
    DROP CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key,
    ADD CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key
        UNIQUE NULLS NOT DISTINCT (status_key, organization_id, department_id, team_id, project_id);

ALTER TABLE thunderdome.item_priority
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_priority_check,
    ADD CONSTRAINT item_priority_check CHECK (
        (department_id IS NULL OR organization_id IS NOT NULL)
        AND (project_id IS NULL OR num_nonnulls(organization_id, department_id, team_id) = 0)),
    DROP CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key,
    ADD CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key
        UNIQUE NULLS NOT DISTINCT (priority_key, organization_id, department_id, team_id, project_id),
    DROP CONSTRAINT item_priority_priority_level_organization_id_department_id__key,
    ADD CONSTRAINT item_priority_priority_level_organization_id_department_id__key
        UNIQUE NULLS NOT DISTINCT (priority_level, organization_id, department_id, team_id, project_id);

CREATE INDEX idx_item_type_project ON thunderdome.item_type(project_id) WHERE project_id IS NOT NULL;
CREATE INDEX idx_item_status_project ON thunderdome.item_status(project_id) WHERE project_id IS NOT NULL;
CREATE INDEX idx_item_priority_project ON thunderdome.item_priority(project_id) WHERE project_id IS NOT NULL;

ALTER TABLE thunderdome.item_lookup_hidden
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_lookup_hidden_one_owner,
    ADD CONSTRAINT item_lookup_hidden_one_owner CHECK (
        (project_id IS NOT NULL AND team_id IS NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (project_id IS NULL AND team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (project_id IS NULL AND team_id IS NULL AND organization_id IS NOT NULL)
    ),
    DROP CONSTRAINT item_lookup_hidden_unique,
    ADD CONSTRAINT item_lookup_hidden_unique
        UNIQUE NULLS NOT DISTINCT (type_id, status_id, priority_id, organization_id, department_id, team_id, project_id);

ALTER TABLE thunderdome.item_workflow_transition
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_workflow_transition_one_owner,
    ADD CONSTRAINT item_workflow_transition_one_owner CHECK (
        (project_id IS NOT NULL AND team_id IS NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (project_id IS NULL AND team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (project_id IS NULL AND team_id IS NULL AND organization_id IS NOT NULL)
    ),
    DROP CONSTRAINT item_workflow_transition_unique,
    ADD CONSTRAINT item_workflow_transition_unique
        UNIQUE NULLS NOT DISTINCT (organization_id, department_id, team_id, project_id, type_id, from_status_id, to_status_id);

ALTER TABLE thunderdome.item_workflow_requirement
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_workflow_requirement_one_owner,
    ADD CONSTRAINT item_workflow_requirement_one_owner CHECK (
        (project_id IS NOT NULL AND team_id IS NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (project_id IS NULL AND team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (project_id IS NULL AND team_id IS NULL AND organization_id IS NOT NULL)
    ),
    DROP CONSTRAINT item_workflow_requirement_unique,
    ADD CONSTRAINT item_workflow_requirement_unique
        UNIQUE NULLS NOT DISTINCT (organization_id, department_id, team_id, project_id, type_id, status_id, field);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.item_workflow_requirement WHERE project_id IS NOT NULL;
DELETE FROM thunderdome.item_workflow_transition WHERE project_id IS NOT NULL;
DELETE FROM thunderdome.item_lookup_hidden WHERE project_id IS NOT NULL;

ALTER TABLE thunderdome.item_workflow_requirement
    DROP CONSTRAINT item_workflow_requirement_unique,
    DROP CONSTRAINT item_workflow_requirement_one_owner,
    DROP COLUMN project_id,
    ADD CONSTRAINT item_workflow_requirement_one_owner CHECK (
        (team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (team_id IS NULL AND organization_id IS NOT NULL)
    ),
    ADD CONSTRAINT item_workflow_requirement_unique
        UNIQUE NULLS NOT DISTINCT (organization_id, department_id, team_id, type_id, status_id, field);

ALTER TABLE thunderdome.item_workflow_transition
    DROP CONSTRAINT item_workflow_transition_unique,
    DROP CONSTRAINT item_workflow_transition_one_owner,
    DROP COLUMN project_id,
    ADD CONSTRAINT item_workflow_transition_one_owner CHECK (
        (team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (team_id IS NULL AND organization_id IS NOT NULL)
    ),
    ADD CONSTRAINT item_workflow_transition_unique
        UNIQUE NULLS NOT DISTINCT (organization_id, department_id, team_id, type_id, from_status_id, to_status_id);

ALTER TABLE thunderdome.item_lookup_hidden
    DROP CONSTRAINT item_lookup_hidden_unique,
    DROP CONSTRAINT item_lookup_hidden_one_owner,
    DROP COLUMN project_id,
    ADD CONSTRAINT item_lookup_hidden_one_owner CHECK (
        (team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (team_id IS NULL AND organization_id IS NOT NULL)
    ),
    ADD CONSTRAINT item_lookup_hidden_unique
        UNIQUE NULLS NOT DISTINCT (type_id, status_id, priority_id, organization_id, department_id, team_id);

DROP INDEX thunderdome.idx_item_priority_project;
DROP INDEX thunderdome.idx_item_status_project;
DROP INDEX thunderdome.idx_item_type_project;

-- entries a project made for itself go, which fails while its items still use them
DELETE FROM thunderdome.item_priority WHERE project_id IS NOT NULL;
DELETE FROM thunderdome.item_status WHERE project_id IS NOT NULL;
DELETE FROM thunderdome.item_type WHERE project_id IS NOT NULL;

ALTER TABLE thunderdome.item_priority
    DROP CONSTRAINT item_priority_priority_level_organization_id_department_id__key,
    DROP CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key,
    DROP CONSTRAINT item_priority_check,
    DROP COLUMN project_id,
    ADD CONSTRAINT item_priority_check CHECK (department_id IS NULL OR organization_id IS NOT NULL),
    ADD CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key
        UNIQUE NULLS NOT DISTINCT (priority_key, organization_id, department_id, team_id),
    ADD CONSTRAINT item_priority_priority_level_organization_id_department_id__key
        UNIQUE NULLS NOT DISTINCT (priority_level, organization_id, department_id, team_id);
ALTER TABLE thunderdome.item_status
    DROP CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key,
    DROP CONSTRAINT item_status_check,
    DROP COLUMN project_id,
    ADD CONSTRAINT item_status_check CHECK (department_id IS NULL OR organization_id IS NOT NULL),
    ADD CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key
        UNIQUE NULLS NOT DISTINCT (status_key, organization_id, department_id, team_id);
ALTER TABLE thunderdome.item_type
    DROP CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key,
    DROP CONSTRAINT item_type_check,
    DROP COLUMN project_id,
    ADD CONSTRAINT item_type_check CHECK (department_id IS NULL OR organization_id IS NOT NULL),
    ADD CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key
        UNIQUE NULLS NOT DISTINCT (type_key, organization_id, department_id, team_id);
-- +goose StatementEnd
