-- +goose Up
-- +goose StatementBegin
-- how long the gap after each sprint is, for projects with cooldown turned on
ALTER TABLE thunderdome.project_setting
    ADD COLUMN cooldown_weeks SMALLINT NOT NULL DEFAULT 2 CHECK (cooldown_weeks BETWEEN 1 AND 26);

-- cooldown is opt in: features are on unless listed as turned off, so list it for what already exists
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'cooldown' FROM thunderdome.project
ON CONFLICT DO NOTHING;

UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', CASE
        WHEN jsonb_typeof(content->'disabledFeatures') = 'array' THEN content->'disabledFeatures'
        ELSE '[]'::jsonb
    END || '"cooldown"'::jsonb)
WHERE NOT COALESCE(content->'disabledFeatures' ? 'cooldown', FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', (content->'disabledFeatures') - 'cooldown')
WHERE jsonb_typeof(content->'disabledFeatures') = 'array';
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'cooldown';
ALTER TABLE thunderdome.project_setting DROP COLUMN cooldown_weeks;
-- +goose StatementEnd
