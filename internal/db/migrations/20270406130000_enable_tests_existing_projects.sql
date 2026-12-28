-- +goose Up
-- +goose StatementBegin
-- Tests are on for the projects that predate them. New projects still have to ask for them, and templates are left as is.
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'tests';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'tests' FROM thunderdome.project
ON CONFLICT DO NOTHING;
-- +goose StatementEnd
