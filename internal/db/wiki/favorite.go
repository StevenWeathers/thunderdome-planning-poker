package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListFavoritePages gets the pages the user marked as favorites, of those they can still read, by title. The viewer is
// the user, or empty when they are a global admin.
func (s *Service) ListFavoritePages(ctx context.Context, userID string, viewerID string,
) ([]*thunderdome.WikiPageLink, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title `+readablePages("$1")+`
			AND EXISTS (SELECT 1 FROM thunderdome.wiki_page_favorite fav WHERE fav.page_id = wp.id AND fav.user_id = $2)
		ORDER BY wp.title, wp.id`, viewerID, userID)
	if err != nil {
		return nil, fmt.Errorf("list wiki favorites error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiPageLink, 0)
	for rows.Next() {
		page := &thunderdome.WikiPageLink{}
		if err := rows.Scan(&page.ID, &page.Title); err != nil {
			return nil, fmt.Errorf("scan wiki favorite error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki favorites error: %w", err)
	}

	return pages, nil
}

// SetPageFavorite marks a page as a favorite of the user, who must be able to read it, or takes the mark back
func (s *Service) SetPageFavorite(ctx context.Context, userID string, viewerID string, pageID string, favorite bool,
) error {
	if !favorite {
		if _, err := s.DB.ExecContext(ctx,
			`DELETE FROM thunderdome.wiki_page_favorite WHERE page_id = $1 AND user_id = $2`, pageID, userID,
		); err != nil {
			return fmt.Errorf("remove wiki favorite error: %w", err)
		}
		return nil
	}

	var readable bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 `+readablePages("$1")+` AND wp.id = $2)`, viewerID, pageID,
	).Scan(&readable); err != nil {
		return fmt.Errorf("check wiki favorite error: %w", err)
	}
	if !readable {
		return thunderdome.ErrWikiPageNotFound
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_favorite (page_id, user_id) VALUES ($1, $2)
		ON CONFLICT (page_id, user_id) DO NOTHING`, pageID, userID,
	); err != nil {
		return fmt.Errorf("add wiki favorite error: %w", err)
	}

	return nil
}
