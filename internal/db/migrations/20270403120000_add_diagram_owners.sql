-- +goose Up
-- +goose StatementBegin

-- A diagram, its labels and its templates belong to exactly one project, team, department or organization.
ALTER TABLE thunderdome.diagram
    ALTER COLUMN project_id DROP NOT NULL,
    ADD COLUMN team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    ADD COLUMN department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    ADD COLUMN organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    ADD CONSTRAINT check_diagram_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    );
CREATE INDEX diagram_team_idx ON thunderdome.diagram (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX diagram_department_idx ON thunderdome.diagram (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX diagram_organization_idx ON thunderdome.diagram (organization_id) WHERE organization_id IS NOT NULL;

ALTER TABLE thunderdome.diagram_label
    ALTER COLUMN project_id DROP NOT NULL,
    ADD COLUMN team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    ADD COLUMN department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    ADD COLUMN organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    ADD CONSTRAINT check_diagram_label_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    );
DROP INDEX thunderdome.diagram_label_name_idx;
CREATE UNIQUE INDEX diagram_label_name_idx ON thunderdome.diagram_label
    (COALESCE(project_id, team_id, department_id, organization_id), lower(name));

ALTER TABLE thunderdome.diagram_template
    ALTER COLUMN project_id DROP NOT NULL,
    ADD COLUMN team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    ADD COLUMN department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    ADD COLUMN organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    ADD CONSTRAINT check_diagram_template_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    );
DROP INDEX thunderdome.diagram_template_name_idx;
CREATE UNIQUE INDEX diagram_template_name_idx ON thunderdome.diagram_template
    (COALESCE(project_id, team_id, department_id, organization_id), lower(name));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- those of teams, departments and organizations have nowhere to go
DELETE FROM thunderdome.diagram WHERE project_id IS NULL;
DELETE FROM thunderdome.diagram_label WHERE project_id IS NULL;
DELETE FROM thunderdome.diagram_template WHERE project_id IS NULL;

DROP INDEX thunderdome.diagram_template_name_idx;
ALTER TABLE thunderdome.diagram_template
    DROP CONSTRAINT check_diagram_template_owner,
    DROP COLUMN team_id, DROP COLUMN department_id, DROP COLUMN organization_id,
    ALTER COLUMN project_id SET NOT NULL;
CREATE UNIQUE INDEX diagram_template_name_idx ON thunderdome.diagram_template (project_id, lower(name));

DROP INDEX thunderdome.diagram_label_name_idx;
ALTER TABLE thunderdome.diagram_label
    DROP CONSTRAINT check_diagram_label_owner,
    DROP COLUMN team_id, DROP COLUMN department_id, DROP COLUMN organization_id,
    ALTER COLUMN project_id SET NOT NULL;
CREATE UNIQUE INDEX diagram_label_name_idx ON thunderdome.diagram_label (project_id, lower(name));

ALTER TABLE thunderdome.diagram
    DROP CONSTRAINT check_diagram_owner,
    DROP COLUMN team_id, DROP COLUMN department_id, DROP COLUMN organization_id,
    ALTER COLUMN project_id SET NOT NULL;

-- +goose StatementEnd
