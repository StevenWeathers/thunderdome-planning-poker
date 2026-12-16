-- +goose Up
-- +goose StatementBegin
-- the tests of what done means for a work item, each met or not, with who met it and when
CREATE TABLE thunderdome.project_item_acceptance_criterion (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    text VARCHAR(255) NOT NULL,
    -- the optional Given / When / Then form
    given TEXT NOT NULL DEFAULT '',
    when_text TEXT NOT NULL DEFAULT '',
    then_text TEXT NOT NULL DEFAULT '',
    met BOOLEAN NOT NULL DEFAULT FALSE,
    met_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    met_at TIMESTAMPTZ,
    position INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_acceptance_criterion_item_id
    ON thunderdome.project_item_acceptance_criterion(item_id, position);

-- counts kept on the item, so that lists and boards show progress without counting criteria
ALTER TABLE thunderdome.project_item
    ADD COLUMN acceptance_total INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN acceptance_met INTEGER NOT NULL DEFAULT 0;

-- the criteria a new work item made from the template starts with, none of them met
ALTER TABLE thunderdome.project_item_template ADD COLUMN acceptance_criteria JSONB NOT NULL DEFAULT '[]';

-- a workflow can require every acceptance criterion of an item to be met
ALTER TABLE thunderdome.item_workflow_requirement
    DROP CONSTRAINT item_workflow_requirement_field_check,
    ADD CONSTRAINT item_workflow_requirement_field_check CHECK (
        field IN ('assignee', 'storyPoints', 'priority', 'description', 'labels', 'startDate', 'endDate',
            'acceptanceCriteria')
        OR field ~ '^cf\.[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.item_workflow_requirement WHERE field = 'acceptanceCriteria';
ALTER TABLE thunderdome.item_workflow_requirement
    DROP CONSTRAINT item_workflow_requirement_field_check,
    ADD CONSTRAINT item_workflow_requirement_field_check CHECK (
        field IN ('assignee', 'storyPoints', 'priority', 'description', 'labels', 'startDate', 'endDate')
        OR field ~ '^cf\.[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$');
ALTER TABLE thunderdome.project_item_template DROP COLUMN acceptance_criteria;
ALTER TABLE thunderdome.project_item DROP COLUMN acceptance_total, DROP COLUMN acceptance_met;
DROP TABLE thunderdome.project_item_acceptance_criterion;
DELETE FROM thunderdome.project_item_history WHERE field IN ('acceptance', 'acceptanceMet');
-- +goose StatementEnd
