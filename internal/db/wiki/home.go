package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetHome gets the page a wiki opens on and the pages pinned to it, leaving out those in the trash
func (s *Service) GetHome(ctx context.Context, wikiID string) (*thunderdome.WikiHome, error) {
	home := &thunderdome.WikiHome{PinnedIDs: make([]string, 0)}
	visible, visibleArgs := accessOf(ctx).can("p", false, 2)
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(p.id::text, '') FROM thunderdome.wiki w
		LEFT JOIN thunderdome.wiki_page p ON p.id = w.home_page_id AND p.wiki_id = w.id AND p.deleted_at IS NULL
			AND `+visible+`
		WHERE w.id = $1`, append([]any{wikiID}, visibleArgs...)...,
	).Scan(&home.HomePageID); err != nil {
		return nil, fmt.Errorf("get wiki home error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT pin.page_id FROM thunderdome.wiki_pinned_page pin
		JOIN thunderdome.wiki_page p ON p.id = pin.page_id AND p.deleted_at IS NULL
		WHERE pin.wiki_id = $1 AND `+visible+`
		ORDER BY pin.pinned_at, pin.page_id`, append([]any{wikiID}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("list wiki pinned pages error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan wiki pinned page error: %w", err)
		}
		home.PinnedIDs = append(home.PinnedIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki pinned pages error: %w", err)
	}

	return home, nil
}

// pageExists says whether the wiki has the page, which isn't in the trash
func (s *Service) pageExists(ctx context.Context, wikiID string, pageID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return err
	}
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL)`,
		wikiID, pageID,
	).Scan(&found); err != nil {
		return fmt.Errorf("check wiki page error: %w", err)
	}
	if !found {
		return thunderdome.ErrWikiPageNotFound
	}

	return nil
}

// SetHomePage chooses the page a wiki opens on, or none when the ID is empty. It isn't a save of the page.
func (s *Service) SetHomePage(ctx context.Context, wikiID string, pageID string) error {
	if pageID == "" {
		if _, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.wiki SET home_page_id = NULL WHERE id = $1`, wikiID); err != nil {
			return fmt.Errorf("clear wiki home error: %w", err)
		}

		return nil
	}
	if err := s.pageExists(ctx, wikiID, pageID); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.wiki SET home_page_id = $2 WHERE id = $1`, wikiID, pageID); err != nil {
		return fmt.Errorf("set wiki home error: %w", err)
	}

	return nil
}

// SetPagePinned pins a page to the top of the wiki, last among those pinned, or takes it off. A wiki holds only so many.
func (s *Service) SetPagePinned(ctx context.Context, wikiID string, pageID string, userID string, pinned bool) error {
	if !pinned {
		if _, err := s.DB.ExecContext(ctx,
			`DELETE FROM thunderdome.wiki_pinned_page WHERE wiki_id = $1 AND page_id = $2`, wikiID, pageID,
		); err != nil {
			return fmt.Errorf("unpin wiki page error: %w", err)
		}

		return nil
	}
	if err := s.pageExists(ctx, wikiID, pageID); err != nil {
		return err
	}

	// the count and the insert are one statement, so that pins made together can't go over
	result, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_pinned_page (wiki_id, page_id, pinned_by)
		SELECT $1, $2, NULLIF($3, '')::uuid
		WHERE (SELECT COUNT(*) FROM thunderdome.wiki_pinned_page WHERE wiki_id = $1) < $4
			OR EXISTS (SELECT 1 FROM thunderdome.wiki_pinned_page WHERE page_id = $2)
		ON CONFLICT (page_id) DO NOTHING`, wikiID, pageID, userID, thunderdome.WikiPinnedMax)
	if err != nil {
		return fmt.Errorf("pin wiki page error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		var already bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_pinned_page WHERE page_id = $1)`, pageID,
		).Scan(&already); err != nil {
			return fmt.Errorf("check wiki pinned page error: %w", err)
		}
		if !already {
			return thunderdome.ErrWikiPinnedFull
		}
	}

	return nil
}

// RecordPageView notes that a person opened a page, keeping the last few of those they opened in the wiki
func (s *Service) RecordPageView(ctx context.Context, wikiID string, pageID string, userID string) error {
	if err := s.pageExists(ctx, wikiID, pageID); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_view (user_id, page_id, wiki_id) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, page_id) DO UPDATE SET viewed_at = CURRENT_TIMESTAMP`, userID, pageID, wikiID,
	); err != nil {
		return fmt.Errorf("record wiki page view error: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_page_view
		WHERE user_id = $1 AND wiki_id = $2 AND page_id NOT IN (
			SELECT page_id FROM thunderdome.wiki_page_view WHERE user_id = $1 AND wiki_id = $2
			ORDER BY viewed_at DESC, page_id LIMIT $3)`, userID, wikiID, thunderdome.WikiRecentKept,
	); err != nil {
		return fmt.Errorf("trim wiki page views error: %w", err)
	}

	return nil
}

// ListRecentPages gets the pages a person opened last in a wiki, newest first, leaving out those in the trash
func (s *Service) ListRecentPages(ctx context.Context, wikiID string, userID string) ([]*thunderdome.WikiRecentPage, error) {
	visible, visibleArgs := accessOf(ctx).can("p", false, 4)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT p.id, p.title, p.icon, v.viewed_at FROM thunderdome.wiki_page_view v
		JOIN thunderdome.wiki_page p ON p.id = v.page_id AND p.deleted_at IS NULL
		WHERE v.wiki_id = $1 AND v.user_id = $2 AND `+visible+`
		ORDER BY v.viewed_at DESC, p.id LIMIT $3`,
		append([]any{wikiID, userID, thunderdome.WikiRecentShown}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("list recent wiki pages error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiRecentPage, 0)
	for rows.Next() {
		page := &thunderdome.WikiRecentPage{}
		if err := rows.Scan(&page.ID, &page.Title, &page.Icon, &page.ViewedAt); err != nil {
			return nil, fmt.Errorf("scan recent wiki page error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list recent wiki pages error: %w", err)
	}

	return pages, nil
}

// SetPageDisplay says how a page orders the pages under it and whether it lists them. It isn't a save of the page, so
// its version stays.
func (s *Service) SetPageDisplay(ctx context.Context, wikiID string, pageID string, display thunderdome.WikiPageDisplay,
) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET children_sort = $3, show_children = $4
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID, display.ChildrenSort, display.ShowChildren)
	if err != nil {
		return fmt.Errorf("set wiki page display error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrWikiPageNotFound
	}

	return nil
}
