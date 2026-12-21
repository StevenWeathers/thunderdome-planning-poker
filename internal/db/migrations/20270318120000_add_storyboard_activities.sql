-- +goose Up
-- +goose StatementBegin

-- an activity groups neighbouring columns of a goal under one heading, its goal is that of its columns
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_activity (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    name text NOT NULL,
    created_date timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_date timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS storyboard_activity_storyboard_idx
    ON thunderdome.storyboard_activity (storyboard_id);

ALTER TABLE thunderdome.storyboard_column ADD COLUMN IF NOT EXISTS activity_id uuid
    REFERENCES thunderdome.storyboard_activity(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS storyboard_column_activity_idx
    ON thunderdome.storyboard_column (activity_id);

-- the activity row of the journey becomes activities: neighbouring columns of a goal with the same text share one
WITH ordered AS (
    SELECT c.id AS column_id, c.storyboard_id, c.goal_id, btrim(COALESCE(j.text, ''), E' \t\r\n') AS name,
        row_number() OVER (PARTITION BY c.goal_id ORDER BY c.display_order) AS position
    FROM thunderdome.storyboard_column c
    LEFT JOIN thunderdome.storyboard_journey_cell j ON j.column_id = c.id AND j.row_kind = 'activity'
),
named AS (
    SELECT *, position - row_number() OVER (PARTITION BY goal_id, lower(name) ORDER BY position) AS run
    FROM ordered WHERE name <> ''
),
runs AS (
    SELECT gen_random_uuid() AS id, storyboard_id, (array_agg(name ORDER BY position))[1] AS name,
        array_agg(column_id) AS column_ids
    FROM named GROUP BY storyboard_id, goal_id, lower(name), run
),
added AS (
    INSERT INTO thunderdome.storyboard_activity (id, storyboard_id, name)
    SELECT id, storyboard_id, name FROM runs
)
UPDATE thunderdome.storyboard_column c SET activity_id = r.id FROM runs r WHERE c.id = ANY(r.column_ids);

DELETE FROM thunderdome.storyboard_journey_cell WHERE row_kind = 'activity';

UPDATE thunderdome.storyboard_template
    SET description = 'The stages a customer goes through, with journey rows for their steps, emotions and pain points.'
    WHERE is_public AND name = 'User journey';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- each column of an activity gets its name back in the journey row
INSERT INTO thunderdome.storyboard_journey_cell (storyboard_id, column_id, row_kind, text)
    SELECT c.storyboard_id, c.id, 'activity', left(a.name, 500)
    FROM thunderdome.storyboard_column c
    JOIN thunderdome.storyboard_activity a ON a.id = c.activity_id
    ON CONFLICT (column_id, row_kind) DO NOTHING;

ALTER TABLE thunderdome.storyboard_column DROP COLUMN IF EXISTS activity_id;
DROP TABLE IF EXISTS thunderdome.storyboard_activity;

-- +goose StatementEnd
