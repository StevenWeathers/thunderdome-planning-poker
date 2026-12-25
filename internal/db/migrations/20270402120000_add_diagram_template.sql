-- +goose Up
-- +goose StatementBegin
-- drawings a project keeps to start new diagrams from
CREATE TABLE thunderdome.diagram_template (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    data JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX diagram_template_name_idx ON thunderdome.diagram_template (project_id, lower(name));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_template;
-- +goose StatementEnd
