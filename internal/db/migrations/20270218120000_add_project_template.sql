-- +goose Up
-- +goose StatementBegin
-- the setup of a project saved to start other projects from. It belongs to the organization, department or team that
-- owned the project, and to the projects created in it or below it. The content is a snapshot, with no link to the
-- project it was made from.
CREATE TABLE thunderdome.project_template (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    content JSONB NOT NULL,
    item_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT project_template_one_owner CHECK (num_nonnulls(organization_id, department_id, team_id) = 1)
);

CREATE UNIQUE INDEX idx_project_template_name
    ON thunderdome.project_template(COALESCE(organization_id, department_id, team_id), lower(name));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_template;
-- +goose StatementEnd
