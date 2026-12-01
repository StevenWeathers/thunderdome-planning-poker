-- +goose Up
-- +goose StatementBegin
-- images copied from another tool into an imported story's description, readable by those in the game
CREATE TABLE thunderdome.poker_imported_image (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    poker_id uuid NOT NULL REFERENCES thunderdome.poker(id) ON DELETE CASCADE,
    story_id uuid NOT NULL REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    source_url text NOT NULL,
    content_type varchar(32) NOT NULL,
    size integer NOT NULL,
    data bytea NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    -- fetching an image again, after a failure part way, finds the one already copied
    UNIQUE (story_id, source_url)
);
CREATE INDEX poker_imported_image_poker_id_idx ON thunderdome.poker_imported_image (poker_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.poker_imported_image;
-- +goose StatementEnd
