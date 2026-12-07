-- +goose Up
-- +goose StatementBegin
-- labels a project offers its work items, which hold the names
CREATE TABLE thunderdome.project_label (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    color VARCHAR(20) NOT NULL DEFAULT 'gray',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_project_label_name ON thunderdome.project_label(project_id, lower(name));

-- every label typed so far becomes a managed one, written as the first item that used it did
INSERT INTO thunderdome.project_label (project_id, name, created_at)
SELECT DISTINCT ON (used.project_id, lower(used.label)) used.project_id, used.label, used.created_at
FROM (
    SELECT i.project_id, l.label, i.created_at, i.id
    FROM thunderdome.project_item i, unnest(i.labels) AS l(label)
    WHERE l.label <> ''
) used
ORDER BY used.project_id, lower(used.label), used.created_at, used.id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_label;
-- +goose StatementEnd
