-- +goose Up
-- +goose StatementBegin
-- where an item is on the hill: 0 nothing figured out, 50 the top, 100 done
ALTER TABLE thunderdome.project_item
    ADD COLUMN hill_position SMALLINT NOT NULL DEFAULT 0 CHECK (hill_position BETWEEN 0 AND 100);

CREATE TABLE thunderdome.project_item_hill_move (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    position SMALLINT NOT NULL CHECK (position BETWEEN 0 AND 100),
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX project_item_hill_move_item_idx ON thunderdome.project_item_hill_move (item_id, created_at);

-- hill charts are opt in: features are on unless listed as turned off, so list it for what already exists
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'hillCharts' FROM thunderdome.project
ON CONFLICT DO NOTHING;

UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', CASE
        WHEN jsonb_typeof(content->'disabledFeatures') = 'array' THEN content->'disabledFeatures'
        ELSE '[]'::jsonb
    END || '"hillCharts"'::jsonb)
WHERE NOT COALESCE(content->'disabledFeatures' ? 'hillCharts', FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', (content->'disabledFeatures') - 'hillCharts')
WHERE jsonb_typeof(content->'disabledFeatures') = 'array';
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'hillCharts';
DROP TABLE thunderdome.project_item_hill_move;
ALTER TABLE thunderdome.project_item DROP COLUMN hill_position;
-- +goose StatementEnd
