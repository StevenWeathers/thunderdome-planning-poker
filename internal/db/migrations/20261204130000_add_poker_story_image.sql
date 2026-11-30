-- +goose Up
-- +goose StatementBegin
-- the project images a Poker Planning story shows, which are kept for as long as it does
CREATE TABLE thunderdome.poker_story_image (
    story_id UUID NOT NULL REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    image_id UUID NOT NULL REFERENCES thunderdome.project_image(id) ON DELETE CASCADE,
    PRIMARY KEY (story_id, image_id)
);
CREATE INDEX idx_poker_story_image_image_id ON thunderdome.poker_story_image (image_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.poker_story_image;
-- +goose StatementEnd
