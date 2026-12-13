// Package wiki stores wikis and their pages
package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the wiki database service. Every page is read and written by its wiki as well as its ID, so a
// page can't be reached through a wiki it isn't in.
type Service struct {
	DB                  *sql.DB
	Logger              *otelzap.Logger
	HTMLSanitizerPolicy *bluemonday.Policy
}

// ProjectWikiID gets the ID of the project's wiki, empty when nothing has been written in it yet
func (s *Service) ProjectWikiID(ctx context.Context, projectID string) (string, error) {
	var id string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM thunderdome.wiki WHERE project_id = $1`, projectID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get project wiki error: %w", err)
	}

	return id, nil
}

// EnsureProjectWiki gets the ID of the project's wiki, making it if there is none
func (s *Service) EnsureProjectWiki(ctx context.Context, projectID string) (string, error) {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki (project_id) VALUES ($1) ON CONFLICT (project_id) DO NOTHING`, projectID,
	); err != nil {
		return "", fmt.Errorf("create project wiki error: %w", err)
	}

	return s.ProjectWikiID(ctx, projectID)
}

// ListPages gets the wiki's pages, in order among their siblings
func (s *Service) ListPages(ctx context.Context, wikiID string) ([]*thunderdome.WikiPageSummary, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, parent_id, title, position FROM thunderdome.wiki_page
		WHERE wiki_id = $1 AND deleted_at IS NULL ORDER BY position, created_at, id`, wikiID)
	if err != nil {
		return nil, fmt.Errorf("list wiki pages error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiPageSummary, 0)
	for rows.Next() {
		page := &thunderdome.WikiPageSummary{}
		if err := rows.Scan(&page.ID, &page.ParentID, &page.Title, &page.Position); err != nil {
			return nil, fmt.Errorf("scan wiki page error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki pages error: %w", err)
	}

	return pages, nil
}

// GetPage gets one of the wiki's pages
func (s *Service) GetPage(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiPage, error) {
	page := &thunderdome.WikiPage{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT p.id, p.parent_id, p.title, p.position, p.body_html, p.version, COALESCE(p.created_by::text, ''),
			COALESCE(u.name, ''), p.updated_at
		FROM thunderdome.wiki_page p
		LEFT JOIN thunderdome.users u ON u.id = p.updated_by
		WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL`, wikiID, pageID,
	).Scan(&page.ID, &page.ParentID, &page.Title, &page.Position, &page.BodyHTML, &page.Version, &page.CreatedByID,
		&page.UpdatedByName, &page.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki page error: %w", err)
	}

	return page, nil
}

// changeTree makes a change to where pages are, one at a time for a wiki so that two can't make a loop between them
func (s *Service) changeTree(ctx context.Context, wikiID string, change func(tx *sql.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin wiki change error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM thunderdome.wiki WHERE id = $1 FOR UPDATE`, wikiID); err != nil {
		return fmt.Errorf("lock wiki error: %w", err)
	}
	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit wiki change error: %w", err)
	}

	return nil
}

// siblings gets the IDs of the pages under a parent, or at the top when it is nil, in order
func siblings(ctx context.Context, tx *sql.Tx, wikiID string, parentID *string) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM thunderdome.wiki_page
		WHERE wiki_id = $1 AND parent_id IS NOT DISTINCT FROM $2::uuid AND deleted_at IS NULL
		ORDER BY position, created_at, id`, wikiID, parentID)
	if err != nil {
		return nil, fmt.Errorf("list wiki siblings error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan wiki sibling error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki siblings error: %w", err)
	}

	return ids, nil
}

func requireParent(ctx context.Context, tx *sql.Tx, wikiID string, parentID *string) error {
	if parentID == nil {
		return nil
	}
	var found bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL)`,
		wikiID, *parentID,
	).Scan(&found); err != nil {
		return fmt.Errorf("get wiki parent error: %w", err)
	}
	if !found {
		return thunderdome.ErrWikiParentInvalid
	}

	return nil
}

// CreatePage adds a page after those under the parent, or at the top when it is nil. The input must be normalized.
func (s *Service) CreatePage(ctx context.Context, wikiID string, userID string, parentID *string,
	input thunderdome.WikiPageInput,
) (string, error) {
	body := s.HTMLSanitizerPolicy.Sanitize(input.BodyHTML)
	var id string

	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count wiki pages error: %w", err)
		}
		if count >= thunderdome.WikiPagesMax {
			return thunderdome.ErrWikiFull
		}
		if err := requireParent(ctx, tx, wikiID, parentID); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.wiki_page (wiki_id, parent_id, position, title, body_html, created_by, updated_by)
			SELECT $1, $2::uuid, COALESCE(MAX(position) + 1, 0), $3, $4, NULLIF($5, '')::uuid, NULLIF($5, '')::uuid
			FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND parent_id IS NOT DISTINCT FROM $2::uuid AND deleted_at IS NULL
			RETURNING id`,
			wikiID, parentID, input.Title, body, userID,
		).Scan(&id); err != nil {
			return fmt.Errorf("create wiki page error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by)
			VALUES ($1, 1, $2, $3, NULLIF($4, '')::uuid)`, id, input.Title, body, userID,
		); err != nil {
			return fmt.Errorf("create wiki page version error: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return id, nil
}

// UpdatePage saves over the version of a page it started from, keeping what it saved as a new version. When someone
// else has saved the page since, nothing is changed. The input must be normalized.
func (s *Service) UpdatePage(ctx context.Context, wikiID string, pageID string, userID string, version int,
	input thunderdome.WikiPageInput,
) error {
	body := s.HTMLSanitizerPolicy.Sanitize(input.BodyHTML)

	result, err := s.DB.ExecContext(ctx,
		`WITH saved AS (
			UPDATE thunderdome.wiki_page
			SET title = $4, body_html = $5, version = version + 1, updated_by = NULLIF($6, '')::uuid,
				updated_at = CURRENT_TIMESTAMP
			WHERE wiki_id = $1 AND id = $2 AND version = $3 AND deleted_at IS NULL
			RETURNING id, version, title, body_html, updated_by
		)
		INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by)
		SELECT id, version, title, body_html, updated_by FROM saved`,
		wikiID, pageID, version, input.Title, body, userID)
	if err != nil {
		return fmt.Errorf("update wiki page error: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("update wiki page error: %w", err)
	} else if n == 0 {
		if _, err := s.GetPage(ctx, wikiID, pageID); err != nil {
			return err
		}
		return thunderdome.ErrWikiPageChanged
	}

	return nil
}

// MovePage puts a page under a parent, or at the top when it is nil, as that one of its siblings
func (s *Service) MovePage(ctx context.Context, wikiID string, pageID string, parentID *string, position int) error {
	return s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requireParent(ctx, tx, wikiID, parentID); err != nil {
			return err
		}
		if parentID != nil {
			var below bool
			if err := tx.QueryRowContext(ctx,
				`WITH RECURSIVE subtree AS (
					SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2
					UNION SELECT c.id FROM thunderdome.wiki_page c JOIN subtree s ON c.parent_id = s.id
				)
				SELECT EXISTS (SELECT 1 FROM subtree WHERE id = $3)`, wikiID, pageID, *parentID,
			).Scan(&below); err != nil {
				return fmt.Errorf("check wiki parent error: %w", err)
			}
			if below {
				return thunderdome.ErrWikiParentInvalid
			}
		}

		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET parent_id = $3::uuid
			WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID, parentID)
		if err != nil {
			return fmt.Errorf("move wiki page error: %w", err)
		}
		if n, err := result.RowsAffected(); err == nil && n == 0 {
			return thunderdome.ErrWikiPageNotFound
		}

		ids, err := siblings(ctx, tx, wikiID, parentID)
		if err != nil {
			return err
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == pageID })
		ids = slices.Insert(ids, max(0, min(position, len(ids))), pageID)
		for i, id := range ids {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.wiki_page SET position = $3 WHERE wiki_id = $1 AND id = $2`, wikiID, id, i,
			); err != nil {
				return fmt.Errorf("order wiki pages error: %w", err)
			}
		}

		return nil
	})
}

// DeletePage moves a page and those below it to the trash. Unless they are an admin, all of them have to be ones the
// person made.
func (s *Service) DeletePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error {
	const subtree = `WITH RECURSIVE subtree AS (
		SELECT id, created_by FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
		UNION SELECT c.id, c.created_by FROM thunderdome.wiki_page c JOIN subtree s ON c.parent_id = s.id
		WHERE c.deleted_at IS NULL
	) `

	return s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		var pages, others int
		if err := tx.QueryRowContext(ctx,
			subtree+`SELECT COUNT(*), COUNT(*) FILTER (WHERE created_by IS DISTINCT FROM NULLIF($3, '')::uuid)
			FROM subtree`, wikiID, pageID, userID,
		).Scan(&pages, &others); err != nil {
			return fmt.Errorf("get wiki subtree error: %w", err)
		}
		if pages == 0 {
			return thunderdome.ErrWikiPageNotFound
		}
		if !admin && others > 0 {
			return thunderdome.ErrWikiPageForbidden
		}
		if _, err := tx.ExecContext(ctx,
			subtree+`UPDATE thunderdome.wiki_page SET deleted_at = CURRENT_TIMESTAMP
			WHERE wiki_id = $1 AND id IN (SELECT id FROM subtree)`, wikiID, pageID,
		); err != nil {
			return fmt.Errorf("delete wiki page error: %w", err)
		}

		return nil
	})
}
