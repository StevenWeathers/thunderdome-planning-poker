-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_release (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    name character varying(128) NOT NULL,
    description text NOT NULL DEFAULT '',
    target_date date,
    display_order text COLLATE "C" NOT NULL,
    created_date timestamp with time zone DEFAULT now(),
    updated_date timestamp with time zone DEFAULT now(),
    UNIQUE (storyboard_id, display_order) DEFERRABLE
);

CREATE INDEX IF NOT EXISTS storyboard_release_storyboard_id_idx ON thunderdome.storyboard_release USING btree (storyboard_id);

-- deleting a release returns its stories to unscheduled
ALTER TABLE thunderdome.storyboard_story
    ADD COLUMN release_id uuid REFERENCES thunderdome.storyboard_release(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS storyboard_story_release_id_idx ON thunderdome.storyboard_story USING btree (release_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.storyboard_story DROP COLUMN release_id;
DROP TABLE IF EXISTS thunderdome.storyboard_release;
-- +goose StatementEnd
