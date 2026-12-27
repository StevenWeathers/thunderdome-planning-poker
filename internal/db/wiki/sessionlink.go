package wiki

import (
	"context"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// saveLinks keeps what a page names, so that each of them can list the pages that do
func (s *Service) saveLinks(ctx context.Context, pageID string, body string) {
	s.saveItemLinks(ctx, pageID, body)
	s.saveSessionLinks(ctx, pageID, body)
}

// saveSessionLinks keeps which retros, storyboards and Planning Poker games a page links to. The page is saved by
// then, so a failure is logged rather than returned.
func (s *Service) saveSessionLinks(ctx context.Context, pageID string, body string) {
	ids := map[string][]string{}
	for _, ref := range thunderdome.PageLinkRefs(body) {
		ids[ref.Kind] = append(ids[ref.Kind], ref.ID)
	}
	if _, err := s.DB.ExecContext(ctx,
		`WITH named AS (
			SELECT id AS retro_id, NULL::uuid AS storyboard_id, NULL::uuid AS poker_id
			FROM thunderdome.retro WHERE id = ANY($2::text[]::uuid[])
			UNION ALL SELECT NULL, id, NULL FROM thunderdome.storyboard WHERE id = ANY($3::text[]::uuid[])
			UNION ALL SELECT NULL, NULL, id FROM thunderdome.poker WHERE id = ANY($4::text[]::uuid[])
		), dropped AS (
			DELETE FROM thunderdome.wiki_page_session_link l
			WHERE l.page_id = $1 AND NOT EXISTS (SELECT 1 FROM named n
				WHERE (n.retro_id, n.storyboard_id, n.poker_id)
					IS NOT DISTINCT FROM (l.retro_id, l.storyboard_id, l.poker_id))
		)
		INSERT INTO thunderdome.wiki_page_session_link (page_id, retro_id, storyboard_id, poker_id)
		SELECT $1, retro_id, storyboard_id, poker_id FROM named
		ON CONFLICT DO NOTHING`, pageID, ids[thunderdome.WikiLinkRetro], ids[thunderdome.WikiLinkStoryboard],
		ids[thunderdome.WikiLinkGame],
	); err != nil {
		s.Logger.Ctx(ctx).Error("save wiki session links error", zap.Error(err), zap.String("wiki_page_id", pageID))
	}
}
