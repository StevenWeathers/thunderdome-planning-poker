-- +goose Up
-- +goose StatementBegin

-- a template of review questions, owned by one organization, department or team. Deleting only marks it, as review
-- cycles keep the version they started with.
CREATE TABLE thunderdome.review_template (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    version INTEGER NOT NULL DEFAULT 1,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_date TIMESTAMPTZ,
    CONSTRAINT review_template_one_owner CHECK (num_nonnulls(organization_id, department_id, team_id) = 1)
);
CREATE INDEX review_template_organization_idx ON thunderdome.review_template(organization_id);
CREATE INDEX review_template_department_idx ON thunderdome.review_template(department_id);
CREATE INDEX review_template_team_idx ON thunderdome.review_template(team_id);

-- what a template held at each save, never changed afterwards
CREATE TABLE thunderdome.review_template_version (
    template_id UUID NOT NULL REFERENCES thunderdome.review_template(id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    content JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (template_id, version)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.review_template_version;
DROP TABLE IF EXISTS thunderdome.review_template;

-- +goose StatementEnd
