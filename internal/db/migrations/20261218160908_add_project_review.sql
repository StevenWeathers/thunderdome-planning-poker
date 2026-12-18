-- +goose Up
-- +goose StatementBegin

-- a project's peer review is a cycle of self and peer reviews among those on it. One of a project outside any
-- organization has none.
ALTER TABLE thunderdome.review_cycle ALTER COLUMN organization_id DROP NOT NULL;
ALTER TABLE thunderdome.review_cycle ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE SET NULL;
-- whether the person reviewed is told who each peer was
ALTER TABLE thunderdome.review_cycle ADD COLUMN anonymous BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE thunderdome.review_cycle DROP CONSTRAINT review_cycle_scope_check;
ALTER TABLE thunderdome.review_cycle ADD CONSTRAINT review_cycle_scope_check
    CHECK (scope IN ('organization', 'department', 'team', 'project'));
ALTER TABLE thunderdome.review_cycle ADD CONSTRAINT review_cycle_organization_check
    CHECK (organization_id IS NOT NULL OR scope = 'project');
CREATE INDEX review_cycle_project_idx ON thunderdome.review_cycle(project_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM thunderdome.review_cycle WHERE scope = 'project';
ALTER TABLE thunderdome.review_cycle DROP CONSTRAINT review_cycle_organization_check;
ALTER TABLE thunderdome.review_cycle DROP CONSTRAINT review_cycle_scope_check;
ALTER TABLE thunderdome.review_cycle ADD CONSTRAINT review_cycle_scope_check
    CHECK (scope IN ('organization', 'department', 'team'));
ALTER TABLE thunderdome.review_cycle DROP COLUMN anonymous;
ALTER TABLE thunderdome.review_cycle DROP COLUMN project_id;
ALTER TABLE thunderdome.review_cycle ALTER COLUMN organization_id SET NOT NULL;

-- +goose StatementEnd
