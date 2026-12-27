-- +goose Up
-- +goose StatementBegin
-- the wiki pages, diagrams and sketchboards attached to a retro, a storyboard or a Planning Poker story
CREATE TABLE thunderdome.session_attachment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    retro_id UUID REFERENCES thunderdome.retro(id) ON DELETE CASCADE,
    storyboard_id UUID REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    poker_story_id UUID REFERENCES thunderdome.poker_story(id) ON DELETE CASCADE,
    wiki_page_id UUID REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    diagram_id UUID REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    sketchboard_id UUID REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT session_attachment_session_check CHECK (num_nonnulls(retro_id, storyboard_id, poker_story_id) = 1),
    CONSTRAINT session_attachment_target_check CHECK (num_nonnulls(wiki_page_id, diagram_id, sketchboard_id) = 1),
    CONSTRAINT session_attachment_unique UNIQUE NULLS NOT DISTINCT
        (retro_id, storyboard_id, poker_story_id, wiki_page_id, diagram_id, sketchboard_id)
);

CREATE INDEX session_attachment_storyboard_idx ON thunderdome.session_attachment (storyboard_id);
CREATE INDEX session_attachment_poker_story_idx ON thunderdome.session_attachment (poker_story_id);
CREATE INDEX session_attachment_wiki_page_idx ON thunderdome.session_attachment (wiki_page_id);
CREATE INDEX session_attachment_diagram_idx ON thunderdome.session_attachment (diagram_id);
CREATE INDEX session_attachment_sketchboard_idx ON thunderdome.session_attachment (sketchboard_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.session_attachment;
-- +goose StatementEnd
