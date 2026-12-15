package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SetPageLook gives a page its icon and cover. It isn't a save of the page, so its version stays.
func (s *Service) SetPageLook(ctx context.Context, wikiID string, pageID string, look thunderdome.WikiPageLook) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET icon = $3, cover = $4
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID, look.Icon, look.Cover)
	if err != nil {
		return fmt.Errorf("set wiki page look error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrWikiPageNotFound
	}

	return nil
}
