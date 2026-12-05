-- +goose Up
-- +goose StatementBegin
-- what a new work item of a project can start with, a type or priority that is deleted leaves none
CREATE TABLE thunderdome.project_item_template (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    type_id UUID REFERENCES thunderdome.item_type(id) ON DELETE SET NULL,
    priority_id UUID REFERENCES thunderdome.item_priority(id) ON DELETE SET NULL,
    title_prefix VARCHAR(50) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    labels TEXT[] NOT NULL DEFAULT '{}',
    story_points VARCHAR(8) NOT NULL DEFAULT '',
    sub_items TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX idx_project_item_template_name ON thunderdome.project_item_template(project_id, lower(name));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_template;
-- +goose StatementEnd
