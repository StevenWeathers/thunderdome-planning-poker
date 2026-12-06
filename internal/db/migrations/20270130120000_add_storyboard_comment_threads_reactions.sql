-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.storyboard_story_comment
    ADD COLUMN IF NOT EXISTS parent_id uuid REFERENCES thunderdome.storyboard_story_comment(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS storyboard_story_comment_parent_id_idx ON thunderdome.storyboard_story_comment USING btree (parent_id);

CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_comment_reaction (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    comment_id uuid NOT NULL REFERENCES thunderdome.storyboard_story_comment(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction text NOT NULL,
    created_date timestamp with time zone DEFAULT now(),
    updated_date timestamp with time zone DEFAULT now(),
    UNIQUE (user_id, comment_id, reaction)
);

CREATE INDEX IF NOT EXISTS storyboard_story_comment_reaction_comment_id_idx ON thunderdome.storyboard_story_comment_reaction USING btree (comment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.storyboard_story_comment_reaction;
DROP INDEX IF EXISTS thunderdome.storyboard_story_comment_parent_id_idx;
ALTER TABLE thunderdome.storyboard_story_comment DROP COLUMN IF EXISTS parent_id;
-- +goose StatementEnd
