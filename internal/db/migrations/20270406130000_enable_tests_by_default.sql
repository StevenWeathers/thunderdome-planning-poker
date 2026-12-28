-- +goose Up
-- +goose StatementBegin
-- Tests are on unless turned off, as most features are, for the projects and templates that predate this too
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'tests';
UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', (content->'disabledFeatures') - 'tests')
WHERE content->'disabledFeatures' ? 'tests';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'tests' FROM thunderdome.project
ON CONFLICT DO NOTHING;

UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', CASE
        WHEN jsonb_typeof(content->'disabledFeatures') = 'array' THEN content->'disabledFeatures'
        ELSE '[]'::jsonb
    END || '"tests"'::jsonb)
WHERE NOT COALESCE(content->'disabledFeatures' ? 'tests', FALSE);
-- +goose StatementEnd
