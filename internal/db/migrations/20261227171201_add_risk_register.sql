-- +goose Up
-- +goose StatementBegin

-- A risk belongs to exactly one project, team, department or organization.
CREATE TABLE thunderdome.risk (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    likelihood SMALLINT NOT NULL CHECK (likelihood BETWEEN 1 AND 5),
    impact SMALLINT NOT NULL CHECK (impact BETWEEN 1 AND 5),
    response VARCHAR(10) NOT NULL DEFAULT '' CHECK (response IN ('', 'avoid', 'mitigate', 'transfer', 'accept')),
    mitigation_plan TEXT NOT NULL DEFAULT '',
    owner_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    review_date DATE,
    closed_at TIMESTAMPTZ,
    closed_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_risk_owner_scope CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    )
);

CREATE INDEX risk_project_idx ON thunderdome.risk (project_id) WHERE project_id IS NOT NULL;
CREATE INDEX risk_team_idx ON thunderdome.risk (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX risk_department_idx ON thunderdome.risk (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX risk_organization_idx ON thunderdome.risk (organization_id) WHERE organization_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.risk;

-- +goose StatementEnd
