-- +goose Up
-- +goose StatementBegin
-- A wiki page that is a runbook: the steps to follow for a known problem. severity is the worst incident it is for, empty
-- for any, and last_tested_on the day someone last followed it through. The services it is for are linked in
-- catalog_service_wiki_page, as for any page.
CREATE TABLE thunderdome.wiki_runbook (
    page_id UUID PRIMARY KEY REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    severity VARCHAR(4) NOT NULL DEFAULT '' CHECK (severity IN ('', 'sev1', 'sev2', 'sev3', 'sev4')),
    last_tested_on DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX wiki_runbook_wiki_idx ON thunderdome.wiki_runbook (wiki_id);

-- the runbooks that were used to respond to an incident
CREATE TABLE thunderdome.project_item_incident_runbook (
    incident_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (incident_id, page_id)
);

CREATE INDEX idx_project_item_incident_runbook_page_id ON thunderdome.project_item_incident_runbook(page_id);
-- +goose StatementEnd

-- +goose Down
DROP TABLE thunderdome.project_item_incident_runbook;
DROP TABLE thunderdome.wiki_runbook;
