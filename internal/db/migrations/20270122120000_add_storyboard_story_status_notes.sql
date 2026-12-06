-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.storyboard_story
    ADD COLUMN status character varying(16) NOT NULL DEFAULT 'todo'
        CONSTRAINT storyboard_story_status_check CHECK (status IN ('todo', 'in_progress', 'done'));

-- the project status the story was given, whose category status holds; unset for the default statuses
ALTER TABLE thunderdome.storyboard_story
    ADD COLUMN status_id uuid REFERENCES thunderdome.item_status(id) ON DELETE SET NULL;

UPDATE thunderdome.storyboard_story SET status = 'done' WHERE closed;

-- closed stays in the story payload and exports, derived so it can't drift from status
ALTER TABLE thunderdome.storyboard_story DROP COLUMN closed;
ALTER TABLE thunderdome.storyboard_story
    ADD COLUMN closed boolean GENERATED ALWAYS AS (status = 'done') STORED;

-- annotations was never written, so it holds no data to carry over
ALTER TABLE thunderdome.storyboard_story DROP COLUMN annotations;

CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_note (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    kind character varying(16) NOT NULL CHECK (kind IN ('risk', 'question', 'dependency', 'assumption')),
    text text NOT NULL,
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_date timestamp with time zone DEFAULT now()
);

CREATE INDEX IF NOT EXISTS storyboard_story_note_story_id_idx ON thunderdome.storyboard_story_note USING btree (story_id);
CREATE INDEX IF NOT EXISTS storyboard_story_note_storyboard_id_idx ON thunderdome.storyboard_story_note USING btree (storyboard_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.storyboard_story_note;

ALTER TABLE thunderdome.storyboard_story ADD COLUMN annotations jsonb DEFAULT '[]'::jsonb NOT NULL;

ALTER TABLE thunderdome.storyboard_story ADD COLUMN closed_plain boolean DEFAULT false;
UPDATE thunderdome.storyboard_story SET closed_plain = closed;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN closed;
ALTER TABLE thunderdome.storyboard_story RENAME COLUMN closed_plain TO closed;

ALTER TABLE thunderdome.storyboard_story DROP COLUMN status_id;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN status;
-- +goose StatementEnd
