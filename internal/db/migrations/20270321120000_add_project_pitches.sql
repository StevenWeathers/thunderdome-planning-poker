-- +goose Up
-- +goose StatementBegin
-- a pitch is a work item type at the epic level, with the rest of what is pitched kept apart from the item. Its problem
-- is the item's description.
ALTER TABLE thunderdome.item_type ADD COLUMN is_pitch BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO thunderdome.item_type (name, type_key, description, color, hierarchy_level, is_pitch)
VALUES ('pitch', 'pitch', 'Work shaped before it is bet on', 'indigo', 0, TRUE);

CREATE TABLE thunderdome.project_item_pitch (
    item_id UUID PRIMARY KEY REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    solution TEXT NOT NULL DEFAULT '',
    rabbit_holes TEXT NOT NULL DEFAULT '',
    no_gos TEXT NOT NULL DEFAULT '',
    appetite VARCHAR(5) NOT NULL DEFAULT '' CHECK (appetite IN ('', 'small', 'big')),
    -- a pitch in a sprint is bet, whatever is stored here
    bet_state VARCHAR(8) NOT NULL DEFAULT 'shaping' CHECK (bet_state IN ('shaping', 'ready', 'notBet')),
    search_text TEXT GENERATED ALWAYS AS (
        thunderdome.plain_text(solution || ' ' || rabbit_holes || ' ' || no_gos)) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- pitches are opt in: features are on unless listed as turned off, so list it for what already exists
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'pitches' FROM thunderdome.project
ON CONFLICT DO NOTHING;

UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', CASE
        WHEN jsonb_typeof(content->'disabledFeatures') = 'array' THEN content->'disabledFeatures'
        ELSE '[]'::jsonb
    END || '"pitches"'::jsonb)
WHERE NOT COALESCE(content->'disabledFeatures' ? 'pitches', FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', (content->'disabledFeatures') - 'pitches')
WHERE jsonb_typeof(content->'disabledFeatures') = 'array';
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'pitches';
DELETE FROM thunderdome.project_item_history WHERE field IN ('solution', 'rabbitHoles', 'noGos', 'appetite', 'betState');
DROP TABLE thunderdome.project_item_pitch;

-- the pitches become epics, so that nothing is lost but what only a pitch has
UPDATE thunderdome.project_item SET type_id = (SELECT id FROM thunderdome.item_type
        WHERE type_key = 'epic' AND organization_id IS NULL AND department_id IS NULL AND team_id IS NULL)
WHERE type_id IN (SELECT id FROM thunderdome.item_type WHERE is_pitch);
DELETE FROM thunderdome.item_type WHERE is_pitch;

-- the deferred item type checks of the changed items run before the table changes
SET CONSTRAINTS ALL IMMEDIATE;
ALTER TABLE thunderdome.item_type DROP COLUMN is_pitch;
-- +goose StatementEnd
