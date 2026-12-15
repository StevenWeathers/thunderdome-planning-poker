package wiki

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListWatchedPages gets the pages the user watches, of those they can still read, by title. The viewer is the user,
// or empty when they are a global admin.
func (s *Service) ListWatchedPages(ctx context.Context, userID string, viewerID string,
) ([]*thunderdome.WikiPageWatchEntry, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, (SELECT w.include_children FROM thunderdome.wiki_page_watcher w
			WHERE w.page_id = wp.id AND w.user_id = $2) `+readablePages("$1")+`
			AND EXISTS (SELECT 1 FROM thunderdome.wiki_page_watcher w WHERE w.page_id = wp.id AND w.user_id = $2 AND w.watching)
		ORDER BY wp.title, wp.id`, viewerID, userID)
	if err != nil {
		return nil, fmt.Errorf("list watched wiki pages error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiPageWatchEntry, 0)
	for rows.Next() {
		page := &thunderdome.WikiPageWatchEntry{}
		if err := rows.Scan(&page.ID, &page.Title, &page.IncludeChildren); err != nil {
			return nil, fmt.Errorf("scan watched wiki page error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list watched wiki pages error: %w", err)
	}

	return pages, nil
}

// SetPageWatch starts or stops the user watching a page, which they must be able to read. Stopping is kept, so that
// writing on the page or being mentioned in it doesn't start it again.
func (s *Service) SetPageWatch(ctx context.Context, userID string, viewerID string, pageID string,
	watch thunderdome.WikiPageWatch,
) error {
	var readable bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 `+readablePages("$1")+` AND wp.id = $2)`, viewerID, pageID,
	).Scan(&readable); err != nil {
		return fmt.Errorf("check wiki page watch error: %w", err)
	}
	if !readable {
		return thunderdome.ErrWikiPageNotFound
	}

	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_watcher (page_id, user_id, watching, include_children)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (page_id, user_id) DO UPDATE SET watching = EXCLUDED.watching,
			include_children = EXCLUDED.include_children, updated_at = NOW()`,
		pageID, userID, watch.Watching, watch.Watching && watch.IncludeChildren,
	); err != nil {
		return fmt.Errorf("set wiki page watch error: %w", err)
	}

	return nil
}

// autoWatch starts people watching a page they wrote, commented on or were mentioned in, those who haven't turned that
// off in their notification settings. One who stopped watching the page stays stopped.
func (s *Service) autoWatch(ctx context.Context, pageID string, userIDs []string) {
	if len(userIDs) == 0 {
		return
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_watcher (page_id, user_id)
		SELECT $1, u.id FROM thunderdome.users u
		WHERE u.id = ANY($2::text[]::uuid[]) AND u.type <> 'GUEST'
			AND COALESCE((SELECT p.wiki_auto_watch FROM thunderdome.user_item_email_preference p
				WHERE p.user_id = u.id), true)
		ON CONFLICT (page_id, user_id) DO NOTHING`, pageID, userIDs,
	); err != nil {
		s.Logger.Ctx(ctx).Error("watch wiki page error", zap.Error(err), zap.String("wiki_page_id", pageID))
	}
}

// pageWatchers gets who is told of a change to the page: those watching it, and those watching a page above it with
// the pages under. With below, those watching a page under it too, as when a page and all under it are deleted.
func (s *Service) pageWatchers(ctx context.Context, pageID string, below bool) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH RECURSIVE above AS (
			SELECT id, parent_id FROM thunderdome.wiki_page WHERE id = $1
			UNION SELECT p.id, p.parent_id FROM thunderdome.wiki_page p JOIN above a ON p.id = a.parent_id
		), under AS (
			SELECT id FROM thunderdome.wiki_page WHERE id = $1
			UNION SELECT c.id FROM thunderdome.wiki_page c JOIN under b ON c.parent_id = b.id
		)
		SELECT DISTINCT w.user_id FROM thunderdome.wiki_page_watcher w
		WHERE w.watching AND (w.page_id = $1
			OR (w.include_children AND w.page_id IN (SELECT id FROM above))
			OR ($2::boolean AND w.page_id IN (SELECT id FROM under)))`, pageID, below)
	if err != nil {
		return nil, fmt.Errorf("list wiki page watchers error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan wiki page watcher error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page watchers error: %w", err)
	}

	return ids, nil
}

// tellWatchers tells the page's watchers, other than those named, of a change to it, never the one who made it. The
// change is saved by then, so a failure is logged rather than returned.
func (s *Service) tellWatchers(ctx context.Context, kind string, pageID string, actorID string, below bool,
	told ...[]string,
) {
	ctx = context.WithoutCancel(ctx)
	err := func() error {
		ids, err := s.pageWatchers(ctx, pageID, below)
		if err != nil {
			return err
		}
		ids = notification.Without(ids, told...)
		if len(ids) == 0 {
			return nil
		}
		notice, err := s.pageNotice(ctx, pageID)
		if err != nil {
			return err
		}
		notice.Type, notice.ActorID = kind, actorID

		return notification.Notify(ctx, s.DB, notice, ids)
	}()
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify wiki page watchers error", zap.Error(err), zap.String("type", kind),
			zap.String("wiki_page_id", pageID))
	}
}
