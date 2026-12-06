-- +goose Up
-- +goose StatementBegin

-- who added a story and whether it is still hidden from the others, for brainstorming
ALTER TABLE thunderdome.storyboard_story ADD COLUMN IF NOT EXISTS hidden boolean DEFAULT false NOT NULL;
ALTER TABLE thunderdome.storyboard_story ADD COLUMN IF NOT EXISTS author_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL;

-- the state of the workshop the facilitator runs, a row for each storyboard that has had one
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_workshop (
    storyboard_id uuid NOT NULL PRIMARY KEY REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    timer_ends_at timestamp with time zone,
    timer_seconds integer DEFAULT 0 NOT NULL,
    editing_paused boolean DEFAULT false NOT NULL,
    brainstorm boolean DEFAULT false NOT NULL,
    dot_state character varying(16) DEFAULT 'off' NOT NULL CHECK (dot_state IN ('off', 'voting', 'revealed')),
    dots_per_user integer DEFAULT 5 NOT NULL CHECK (dots_per_user BETWEEN 1 AND 20),
    updated_date timestamp with time zone DEFAULT now() NOT NULL
);

-- the dots a person has put on a story in the current round of dot voting
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_dot (
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    dots integer NOT NULL CHECK (dots > 0),
    PRIMARY KEY (story_id, user_id)
);

CREATE INDEX IF NOT EXISTS storyboard_story_dot_storyboard_id_idx ON thunderdome.storyboard_story_dot USING btree (storyboard_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.storyboard_story_dot;
DROP TABLE IF EXISTS thunderdome.storyboard_workshop;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN IF EXISTS author_id;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN IF EXISTS hidden;

-- +goose StatementEnd
