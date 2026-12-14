package wiki

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ImportPages saves pages brought from another tool, after those already at the top of the wiki, all of them or none.
// Each page comes after the one it is under. No one is told of what they mention.
func (s *Service) ImportPages(ctx context.Context, wikiID string, userID string, pages []thunderdome.WikiImportPage,
) error {
	bodies := make([]string, len(pages))
	for i, page := range pages {
		bodies[i] = s.HTMLSanitizerPolicy.Sanitize(page.BodyHTML)
	}

	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count wiki pages error: %w", err)
		}
		if count+len(pages) > thunderdome.WikiPagesMax {
			return thunderdome.ErrWikiFull
		}

		for i, page := range pages {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page
					(id, wiki_id, parent_id, position, title, body_html, created_by, updated_by, format)
				SELECT $1, $2, NULLIF($3, '')::uuid, COALESCE(MAX(position) + 1, 0), $4, $5, NULLIF($6, '')::uuid,
					NULLIF($6, '')::uuid, 'rich'
				FROM thunderdome.wiki_page
				WHERE wiki_id = $2 AND parent_id IS NOT DISTINCT FROM NULLIF($3, '')::uuid AND deleted_at IS NULL`,
				page.ID, wikiID, page.ParentID, page.Title, bodies[i], userID,
			); err != nil {
				return fmt.Errorf("import wiki page error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by, format)
				VALUES ($1, 1, $2, $3, NULLIF($4, '')::uuid, 'rich')`, page.ID, page.Title, bodies[i], userID,
			); err != nil {
				return fmt.Errorf("import wiki page version error: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}
	for i, page := range pages {
		s.saveItemLinks(ctx, page.ID, bodies[i])
	}

	return nil
}
