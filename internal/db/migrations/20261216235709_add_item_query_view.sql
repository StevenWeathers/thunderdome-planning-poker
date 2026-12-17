-- +goose Up
-- +goose StatementBegin
-- a query over the work items of every project a person can open, their own or shared with the members of a team,
-- department or organization
CREATE TABLE thunderdome.item_query_view (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    query VARCHAR(1000) NOT NULL,
    group_by VARCHAR(20) NOT NULL DEFAULT '',
    include_archived_projects BOOLEAN NOT NULL DEFAULT false,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT item_query_view_one_scope CHECK (num_nonnulls(team_id, department_id, organization_id) <= 1)
);

CREATE UNIQUE INDEX idx_item_query_view_personal_name ON thunderdome.item_query_view(user_id, lower(name))
    WHERE num_nonnulls(team_id, department_id, organization_id) = 0;
CREATE UNIQUE INDEX idx_item_query_view_shared_name ON thunderdome.item_query_view(
    COALESCE(team_id, department_id, organization_id), lower(name))
    WHERE num_nonnulls(team_id, department_id, organization_id) = 1;
CREATE INDEX idx_item_query_view_team ON thunderdome.item_query_view(team_id) WHERE team_id IS NOT NULL;
CREATE INDEX idx_item_query_view_department ON thunderdome.item_query_view(department_id)
    WHERE department_id IS NOT NULL;
CREATE INDEX idx_item_query_view_organization ON thunderdome.item_query_view(organization_id)
    WHERE organization_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.item_query_view;
-- +goose StatementEnd
