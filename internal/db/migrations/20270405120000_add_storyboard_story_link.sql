-- +goose Up
-- +goose StatementBegin
-- storyboard stories have wiki pages, diagrams and sketchboards linked to them too
ALTER TABLE thunderdome.session_link
    ADD COLUMN storyboard_story_id UUID REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE;
ALTER TABLE thunderdome.session_link
    DROP CONSTRAINT session_link_session_check,
    ADD CONSTRAINT session_link_session_check
        CHECK (num_nonnulls(retro_id, storyboard_id, poker_story_id, storyboard_story_id) = 1),
    DROP CONSTRAINT session_link_unique,
    ADD CONSTRAINT session_link_unique UNIQUE NULLS NOT DISTINCT
        (retro_id, storyboard_id, poker_story_id, storyboard_story_id, wiki_page_id, diagram_id, sketchboard_id);

CREATE INDEX session_link_storyboard_story_idx ON thunderdome.session_link (storyboard_story_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.session_link WHERE storyboard_story_id IS NOT NULL;
ALTER TABLE thunderdome.session_link
    DROP CONSTRAINT session_link_session_check,
    DROP CONSTRAINT session_link_unique,
    DROP COLUMN storyboard_story_id,
    ADD CONSTRAINT session_link_session_check CHECK (num_nonnulls(retro_id, storyboard_id, poker_story_id) = 1),
    ADD CONSTRAINT session_link_unique UNIQUE NULLS NOT DISTINCT
        (retro_id, storyboard_id, poker_story_id, wiki_page_id, diagram_id, sketchboard_id);
-- +goose StatementEnd
