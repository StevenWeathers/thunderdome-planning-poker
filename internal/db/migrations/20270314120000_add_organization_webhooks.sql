-- +goose Up
-- +goose StatementBegin
-- organizations tell outbound webhooks of their people too, kept with a project's so that they are signed, sent and
-- tried again the same way. They have their own owner column, apart from the endpoints of the organization's wiki.
ALTER TABLE thunderdome.project_webhook
    ADD COLUMN people_organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    DROP CONSTRAINT project_webhook_owner_check,
    ADD CONSTRAINT project_webhook_owner_check CHECK (
        num_nonnulls(project_id, organization_id, department_id, team_id, people_organization_id) = 1);

CREATE INDEX idx_project_webhook_people_organization_id ON thunderdome.project_webhook(people_organization_id)
    WHERE people_organization_id IS NOT NULL;

-- the members, their roles and who they report to as the endpoints were last told, which what there is now is
-- compared with. There is one only while the organization has an endpoint that is on.
CREATE TABLE thunderdome.organization_webhook_snapshot (
    organization_id UUID PRIMARY KEY REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    members JSONB NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.organization_webhook_snapshot;
DELETE FROM thunderdome.project_webhook WHERE people_organization_id IS NOT NULL;
ALTER TABLE thunderdome.project_webhook
    DROP CONSTRAINT project_webhook_owner_check,
    DROP COLUMN people_organization_id,
    ADD CONSTRAINT project_webhook_owner_check
        CHECK (num_nonnulls(project_id, organization_id, department_id, team_id) = 1);
-- +goose StatementEnd
