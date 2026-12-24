-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.diagram ADD COLUMN description TEXT NOT NULL DEFAULT '';

-- the labels of a project's diagrams, which are apart from those of its work items
CREATE TABLE thunderdome.diagram_label (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    color VARCHAR(20) NOT NULL DEFAULT 'gray',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- a name is used once in a project, whatever its case
CREATE UNIQUE INDEX diagram_label_name_idx ON thunderdome.diagram_label (project_id, lower(name));

CREATE TABLE thunderdome.diagram_label_link (
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES thunderdome.diagram_label(id) ON DELETE CASCADE,
    PRIMARY KEY (diagram_id, label_id)
);

CREATE INDEX diagram_label_link_label_idx ON thunderdome.diagram_label_link (label_id);

-- who changed a diagram and when, each entry holding the drawing as it was left
CREATE TABLE thunderdome.diagram_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- the order entries were made in, which times alone don't give
    seq BIGINT GENERATED ALWAYS AS IDENTITY,
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    name TEXT NOT NULL,
    data JSONB NOT NULL,
    changes JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX diagram_history_diagram_idx ON thunderdome.diagram_history (diagram_id, seq);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_history;
DROP TABLE thunderdome.diagram_label_link;
DROP TABLE thunderdome.diagram_label;
ALTER TABLE thunderdome.diagram DROP COLUMN description;
-- +goose StatementEnd
