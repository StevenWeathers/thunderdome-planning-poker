-- +goose Up
-- +goose StatementBegin
-- the retros, storyboards and Planning Poker games a wiki page links to, so that each can list its pages
CREATE TABLE thunderdome.wiki_page_session_link (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    retro_id UUID REFERENCES thunderdome.retro(id) ON DELETE CASCADE,
    storyboard_id UUID REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    poker_id UUID REFERENCES thunderdome.poker(id) ON DELETE CASCADE,
    CONSTRAINT wiki_page_session_link_one_session CHECK (num_nonnulls(retro_id, storyboard_id, poker_id) = 1),
    CONSTRAINT wiki_page_session_link_once UNIQUE NULLS NOT DISTINCT (page_id, retro_id, storyboard_id, poker_id)
);

CREATE INDEX idx_wiki_page_session_link_retro ON thunderdome.wiki_page_session_link (retro_id);
CREATE INDEX idx_wiki_page_session_link_storyboard ON thunderdome.wiki_page_session_link (storyboard_id);
CREATE INDEX idx_wiki_page_session_link_poker ON thunderdome.wiki_page_session_link (poker_id);

-- pages already written
WITH linked AS (
    SELECT wp.id AS page_id, lower(found[1]) AS kind, found[2]::uuid AS session_id
    FROM thunderdome.wiki_page wp
    CROSS JOIN LATERAL regexp_matches(wp.body_html,
        'href="(?:[^"]*/)?(retro|storyboard|game|battle)/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})(?=["/?#])',
        'gi') AS found
    WHERE wp.body_html LIKE '%<a %'
)
INSERT INTO thunderdome.wiki_page_session_link (page_id, retro_id, storyboard_id, poker_id)
SELECT l.page_id, r.id, s.id, p.id
FROM linked l
LEFT JOIN thunderdome.retro r ON l.kind = 'retro' AND r.id = l.session_id
LEFT JOIN thunderdome.storyboard s ON l.kind = 'storyboard' AND s.id = l.session_id
LEFT JOIN thunderdome.poker p ON l.kind IN ('game', 'battle') AND p.id = l.session_id
WHERE num_nonnulls(r.id, s.id, p.id) = 1
ON CONFLICT DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.wiki_page_session_link;
-- +goose StatementEnd
