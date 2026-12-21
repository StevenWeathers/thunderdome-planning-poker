-- +goose Up
-- +goose StatementBegin
-- projects created before time categories existed have none, so give them the ones new projects start with.
-- A project with any category of its own is left alone.
INSERT INTO thunderdome.project_time_category (project_id, name, color, sort_order)
SELECT p.id, d.name, d.color, d.sort_order
FROM thunderdome.project p
CROSS JOIN (VALUES
    ('Standup', 'blue', 1),
    ('Planning', 'green', 2),
    ('Refinement', 'teal', 3),
    ('Review', 'purple', 4),
    ('Retrospective', 'orange', 5),
    ('Meeting', 'gray', 6),
    ('Other', 'gray', 7)
) AS d(name, color, sort_order)
WHERE NOT EXISTS (SELECT 1 FROM thunderdome.project_time_category c WHERE c.project_id = p.id);
-- +goose StatementEnd

-- +goose Down
-- the categories stay, as time may have been logged against them
