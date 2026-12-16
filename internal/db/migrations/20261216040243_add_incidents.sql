-- +goose Up
-- +goose StatementBegin
-- an incident is a work item type with its own key prefix, and with the severity and times kept apart from the item
ALTER TABLE thunderdome.item_type ADD COLUMN is_incident BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO thunderdome.item_type (name, type_key, description, color, hierarchy_level, is_incident, key_prefix)
VALUES ('incident', 'incident', 'An unplanned disruption to a service', 'red', 1, TRUE, 'INC');

INSERT INTO thunderdome.item_status (name, status_key, description, color, is_initial, category, sort_order) VALUES
('investigating', 'investigating', 'Incident is being investigated', 'red', FALSE, 'in_progress', 40),
('mitigated', 'mitigated', 'Incident is contained but not yet resolved', 'amber', FALSE, 'in_progress', 48),
('resolved', 'resolved', 'Incident is resolved', 'emerald', FALSE, 'done', 86);

CREATE TABLE thunderdome.project_item_incident (
    item_id UUID PRIMARY KEY REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    -- sev1 is the worst
    severity VARCHAR(4) NOT NULL DEFAULT 'sev3' CHECK (severity IN ('sev1', 'sev2', 'sev3', 'sev4')),
    -- when the disruption began, and when it was noticed
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    detected_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resolved_at TIMESTAMPTZ,
    lead_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    postmortem_page_id UUID REFERENCES thunderdome.wiki_page(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_incident_project_id ON thunderdome.project_item_incident(project_id, detected_at);
CREATE INDEX idx_project_item_incident_postmortem ON thunderdome.project_item_incident(postmortem_page_id)
    WHERE postmortem_page_id IS NOT NULL;

-- the notes of what happened, each at the time it happened
CREATE TABLE thunderdome.project_item_incident_event (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    occurred_at TIMESTAMPTZ NOT NULL,
    note VARCHAR(1000) NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_incident_event_item_id ON thunderdome.project_item_incident_event(item_id, occurred_at);

-- the work items made from a postmortem to keep the incident from happening again
CREATE TABLE thunderdome.project_item_incident_action (
    incident_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (incident_id, item_id)
);

CREATE INDEX idx_project_item_incident_action_item_id ON thunderdome.project_item_incident_action(item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_incident_action;
DROP TABLE thunderdome.project_item_incident_event;
DROP TABLE thunderdome.project_item_incident;

DELETE FROM thunderdome.item_status
WHERE status_key IN ('investigating', 'mitigated', 'resolved')
    AND organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;
DELETE FROM thunderdome.project_item WHERE type_id IN (SELECT id FROM thunderdome.item_type WHERE is_incident);
DELETE FROM thunderdome.item_type WHERE is_incident;

-- the deferred item type and status checks of the deleted items run before the table changes
SET CONSTRAINTS ALL IMMEDIATE;
ALTER TABLE thunderdome.item_type DROP COLUMN is_incident;
-- +goose StatementEnd
