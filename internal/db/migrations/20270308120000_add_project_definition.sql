-- +goose Up
-- +goose StatementBegin
-- the criteria every work item of a project is held to before it is done, or ready to be planned into a sprint
CREATE TABLE thunderdome.project_definition_criterion (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    kind VARCHAR(5) NOT NULL CHECK (kind IN ('done', 'ready')),
    -- the item type it applies to, every type when empty
    type_id UUID REFERENCES thunderdome.item_type(id) ON DELETE CASCADE,
    text VARCHAR(255) NOT NULL,
    position INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_definition_criterion_project_id ON thunderdome.project_definition_criterion(project_id, kind, position);

-- what happens when an item enters a status, or a sprint for a definition of ready, with criteria unticked
CREATE TABLE thunderdome.project_definition_rule (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    kind VARCHAR(5) NOT NULL CHECK (kind IN ('done', 'ready')),
    -- the status a definition of done is checked for, empty for a definition of ready, which is checked for sprints
    status_id UUID REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    mode VARCHAR(5) NOT NULL CHECK (mode IN ('warn', 'block')),
    CHECK ((kind = 'done') = (status_id IS NOT NULL))
);

CREATE UNIQUE INDEX idx_project_definition_rule_status ON thunderdome.project_definition_rule(project_id, status_id)
    WHERE status_id IS NOT NULL;
CREATE UNIQUE INDEX idx_project_definition_rule_ready ON thunderdome.project_definition_rule(project_id)
    WHERE status_id IS NULL;

-- the checklist entries an item has for a criterion, which stay entries of the item if the criterion is removed
ALTER TABLE thunderdome.project_item_checklist_entry
    ADD COLUMN criterion_id UUID REFERENCES thunderdome.project_definition_criterion(id) ON DELETE SET NULL;

CREATE INDEX idx_project_item_checklist_entry_criterion_id ON thunderdome.project_item_checklist_entry(criterion_id)
    WHERE criterion_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item_checklist_entry DROP COLUMN criterion_id;
DROP TABLE thunderdome.project_definition_rule;
DROP TABLE thunderdome.project_definition_criterion;
-- +goose StatementEnd
