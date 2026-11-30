-- +goose Up
-- +goose StatementBegin
-- the work item a Poker Planning story was made from, which its final points are written back to
CREATE TABLE thunderdome.poker_story_item (
    story_id UUID PRIMARY KEY REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_poker_story_item_item_id ON thunderdome.poker_story_item (item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.poker_story_item;
-- +goose StatementEnd
