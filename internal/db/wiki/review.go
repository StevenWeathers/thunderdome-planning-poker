package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SetPageOwner gives a page to someone who can read it, for its owner or an admin, as the owner of a page is let in
// to it whatever restricts it and decides who else is. Who it belonged to is told nothing.
func (s *Service) SetPageOwner(ctx context.Context, wikiID string, pageID string, ownerID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	if err := requireOwnerOrAdmin(ctx, s.DB, wikiID, pageID); err != nil {
		return err
	}
	var readable bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 `+readablePages("$1")+` AND wp.wiki_id = $2 AND wp.id = $3)`, ownerID, wikiID, pageID,
	).Scan(&readable); err != nil {
		return fmt.Errorf("check wiki page owner error: %w", err)
	}
	if !readable {
		// a page that isn't there is told apart from a person who can't read it
		var found bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL)`,
			wikiID, pageID,
		).Scan(&found); err != nil {
			return fmt.Errorf("find wiki page error: %w", err)
		}
		if !found {
			return thunderdome.ErrWikiPageNotFound
		}

		return thunderdome.ErrWikiOwnerInvalid
	}
	// a guest or a disabled account isn't one who reviews
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page p SET owner_id = u.id, review_notified_for = NULL
		FROM thunderdome.users u
		WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL AND u.id = $3
			AND u.type <> 'GUEST' AND u.disabled IS NOT TRUE`, wikiID, pageID, ownerID)
	if err != nil {
		return fmt.Errorf("set wiki page owner error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiOwnerInvalid, err)
	}

	return nil
}

// SetPageReviewDate sets the day a page is to be reviewed by, or takes it away when the date is empty. Its owner is
// told once the day comes, and again for another.
func (s *Service) SetPageReviewDate(ctx context.Context, wikiID string, pageID string, date string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	parsed, err := thunderdome.ParseWikiReviewDate(date)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET review_by = $3, review_notified_for = NULL
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID, parsed)
	if err != nil {
		return fmt.Errorf("set wiki page review date error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}

	return nil
}

// NotifyDueReviews tells the owner of each page whose review day has come, once for each day, that it is due. It gives
// the number of pages told of. Owners who can no longer read a page aren't told, and the page is not left to be told
// of again, so that it doesn't wait for them.
func (s *Service) NotifyDueReviews(ctx context.Context) (int, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT p.id, COALESCE(p.owner_id, p.created_by)::text FROM thunderdome.wiki_page p
		WHERE p.review_by IS NOT NULL AND p.review_by <= CURRENT_DATE AND p.deleted_at IS NULL
			AND p.review_notified_for IS DISTINCT FROM p.review_by
		ORDER BY p.review_by, p.id LIMIT 500`)
	if err != nil {
		return 0, fmt.Errorf("list wiki pages due for review error: %w", err)
	}
	type due struct{ pageID, ownerID string }
	var pages []due
	for rows.Next() {
		var page due
		var owner sql.NullString
		if err := rows.Scan(&page.pageID, &owner); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("scan wiki page due for review error: %w", err)
		}
		page.ownerID = owner.String
		pages = append(pages, page)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return 0, fmt.Errorf("list wiki pages due for review error: %w", err)
	}

	told := 0
	for _, page := range pages {
		if ctx.Err() != nil {
			return told, ctx.Err()
		}
		if page.ownerID != "" {
			notice, err := s.pageNotice(ctx, page.pageID)
			if err == nil {
				notice.Type = thunderdome.NotificationTypeWikiPageReviewDue
				err = notification.Notify(ctx, s.DB, notice, []string{page.ownerID})
			}
			if err != nil {
				// left as it is, so that the next run tries again
				s.Logger.Ctx(ctx).Error("notify wiki page review due error", zap.Error(err),
					zap.String("wiki_page_id", page.pageID))
				continue
			}
			told++
		}
		if _, err := s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET review_notified_for = review_by WHERE id = $1`, page.pageID,
		); err != nil {
			return told, fmt.Errorf("mark wiki page review notified error: %w", err)
		}
	}

	return told, nil
}
