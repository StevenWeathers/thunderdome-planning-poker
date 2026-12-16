-- +goose Up
-- +goose StatementBegin
-- the wikis of teams, departments and organizations tell outbound webhooks too, which are kept with a project's so
-- that they are signed, sent and tried again the same way. An endpoint belongs to one owner.
ALTER TABLE thunderdome.project_webhook ALTER COLUMN project_id DROP NOT NULL;
ALTER TABLE thunderdome.project_webhook
    ADD COLUMN organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    ADD COLUMN department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    ADD COLUMN team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    ADD CONSTRAINT project_webhook_owner_check
        CHECK (num_nonnulls(project_id, organization_id, department_id, team_id) = 1);

CREATE INDEX idx_project_webhook_organization_id ON thunderdome.project_webhook(organization_id)
    WHERE organization_id IS NOT NULL;
CREATE INDEX idx_project_webhook_department_id ON thunderdome.project_webhook(department_id)
    WHERE department_id IS NOT NULL;
CREATE INDEX idx_project_webhook_team_id ON thunderdome.project_webhook(team_id) WHERE team_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.project_webhook WHERE project_id IS NULL;
ALTER TABLE thunderdome.project_webhook
    DROP CONSTRAINT project_webhook_owner_check,
    DROP COLUMN organization_id,
    DROP COLUMN department_id,
    DROP COLUMN team_id;
ALTER TABLE thunderdome.project_webhook ALTER COLUMN project_id SET NOT NULL;
-- +goose StatementEnd
