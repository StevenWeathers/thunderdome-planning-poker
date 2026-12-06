-- +goose Up
-- +goose StatementBegin

-- the poker stories made from storyboard stories, which the points they are finalized with are written back to
CREATE TABLE IF NOT EXISTS thunderdome.poker_story_storyboard (
    story_id uuid PRIMARY KEY REFERENCES thunderdome.poker_story (id) ON DELETE CASCADE,
    poker_id uuid NOT NULL REFERENCES thunderdome.poker (id) ON DELETE CASCADE,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard (id) ON DELETE CASCADE,
    storyboard_story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story (id) ON DELETE CASCADE,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE (poker_id, storyboard_story_id)
);

CREATE INDEX IF NOT EXISTS poker_story_storyboard_story_idx
    ON thunderdome.poker_story_storyboard (storyboard_story_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.poker_story_storyboard;

-- +goose StatementEnd
