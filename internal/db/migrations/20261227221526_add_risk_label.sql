-- +goose Up
-- labels a risk is grouped by. Each is defined by one organization, department, team or project, whose own risks and
-- those below it may have it.
CREATE TABLE thunderdome.risk_label (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id uuid REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id uuid REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id uuid REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name text NOT NULL,
    color text NOT NULL,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    CONSTRAINT check_risk_label_scope CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    )
);
-- a name is used once where it is defined, whatever its case
CREATE UNIQUE INDEX risk_label_name_unique ON thunderdome.risk_label
    (COALESCE(project_id, team_id, department_id, organization_id), lower(name));
CREATE INDEX risk_label_project_idx ON thunderdome.risk_label (project_id) WHERE project_id IS NOT NULL;
CREATE INDEX risk_label_team_idx ON thunderdome.risk_label (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX risk_label_department_idx ON thunderdome.risk_label (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX risk_label_organization_idx ON thunderdome.risk_label (organization_id) WHERE organization_id IS NOT NULL;

CREATE TABLE thunderdome.risk_label_link (
    risk_id uuid NOT NULL REFERENCES thunderdome.risk(id) ON DELETE CASCADE,
    label_id uuid NOT NULL REFERENCES thunderdome.risk_label(id) ON DELETE CASCADE,
    PRIMARY KEY (risk_id, label_id)
);
CREATE INDEX risk_label_link_label_idx ON thunderdome.risk_label_link (label_id);

-- +goose Down
DROP TABLE thunderdome.risk_label_link;
DROP TABLE thunderdome.risk_label;
