-- +goose Up
-- +goose StatementBegin
-- how long a cycle is suggested to be when there is none before it
ALTER TABLE thunderdome.project_setting
    ADD COLUMN cycle_weeks SMALLINT NOT NULL DEFAULT 6 CHECK (cycle_weeks BETWEEN 1 AND 26);

-- cycles are opt in: features are on unless listed as turned off, so list it for what already exists
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'cycles' FROM thunderdome.project
ON CONFLICT DO NOTHING;

UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', CASE
        WHEN jsonb_typeof(content->'disabledFeatures') = 'array' THEN content->'disabledFeatures'
        ELSE '[]'::jsonb
    END || '"cycles"'::jsonb)
WHERE NOT COALESCE(content->'disabledFeatures' ? 'cycles', FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', (content->'disabledFeatures') - 'cycles')
WHERE jsonb_typeof(content->'disabledFeatures') = 'array';
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'cycles';
ALTER TABLE thunderdome.project_setting DROP COLUMN cycle_weeks;
-- +goose StatementEnd
