-- +goose Up
-- +goose StatementBegin
-- which record of which tool something here came from or was sent to
CREATE TABLE thunderdome.external_link (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    provider text NOT NULL,
    -- the tool's site, not a connection, so that anyone can use their own connection to it
    base_url text NOT NULL,
    container_key text NOT NULL DEFAULT '',
    external_id text NOT NULL,
    external_key text NOT NULL,
    url text NOT NULL,
    origin text NOT NULL CHECK (origin IN ('imported', 'created')),
    created_by uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    poker_story_id uuid REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    retro_action_id uuid REFERENCES thunderdome.retro_action(id) ON DELETE CASCADE,
    storyboard_story_id uuid REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    project_item_id uuid REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    CHECK (num_nonnulls(poker_story_id, retro_action_id, storyboard_story_id, project_item_id) = 1)
);
-- a story comes from one issue
CREATE UNIQUE INDEX external_link_poker_story_idx ON thunderdome.external_link (poker_story_id);
CREATE INDEX external_link_retro_action_idx ON thunderdome.external_link (retro_action_id);
CREATE INDEX external_link_storyboard_story_idx ON thunderdome.external_link (storyboard_story_id);
CREATE INDEX external_link_project_item_idx ON thunderdome.external_link (project_item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.external_link;
-- +goose StatementEnd
