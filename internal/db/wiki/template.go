package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListTemplates gets the names of the wiki's templates
func (s *Service) ListTemplates(ctx context.Context, wikiID string) ([]*thunderdome.WikiTemplateSummary, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name FROM thunderdome.wiki_template WHERE wiki_id = $1 ORDER BY lower(name), id`, wikiID)
	if err != nil {
		return nil, fmt.Errorf("list wiki templates error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.WikiTemplateSummary, 0)
	for rows.Next() {
		template := &thunderdome.WikiTemplateSummary{}
		if err := rows.Scan(&template.ID, &template.Name); err != nil {
			return nil, fmt.Errorf("scan wiki template error: %w", err)
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki templates error: %w", err)
	}

	return templates, nil
}

// GetTemplate gets one of the wiki's templates
func (s *Service) GetTemplate(ctx context.Context, wikiID string, templateID string) (*thunderdome.WikiTemplate, error) {
	template := &thunderdome.WikiTemplate{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, name, format, markdown, body_html FROM thunderdome.wiki_template WHERE wiki_id = $1 AND id = $2`,
		wikiID, templateID,
	).Scan(&template.ID, &template.Name, &template.Format, &template.Markdown, &template.BodyHTML)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiTemplateNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki template error: %w", err)
	}

	return template, nil
}

// CreateTemplate copies one of the wiki's pages as a template of the name
func (s *Service) CreateTemplate(ctx context.Context, wikiID string, pageID string, name string) (string, error) {
	var id string
	// the lock the pages are changed under keeps two saves from passing the limit
	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_template WHERE wiki_id = $1`, wikiID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count wiki templates error: %w", err)
		}
		if count >= thunderdome.WikiTemplatesMax {
			return thunderdome.ErrWikiTemplatesFull
		}
		if err := requireUnrestricted(ctx, tx, wikiID, pageID); err != nil {
			return err
		}

		err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.wiki_template (wiki_id, name, format, markdown, body_html)
			SELECT wiki_id, $3, format, markdown, body_html FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
			RETURNING id`, wikiID, pageID, name,
		).Scan(&id)
		var pgErr *pgconn.PgError
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return thunderdome.ErrWikiPageNotFound
		case errors.As(err, &pgErr) && pgErr.Code == "23505":
			return thunderdome.ErrWikiTemplateNameTaken
		case err != nil:
			return fmt.Errorf("create wiki template error: %w", err)
		}

		return nil
	})

	return id, err
}

// DeleteTemplate removes one of the wiki's templates
func (s *Service) DeleteTemplate(ctx context.Context, wikiID string, templateID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_template WHERE wiki_id = $1 AND id = $2`, wikiID, templateID)
	if err != nil {
		return fmt.Errorf("delete wiki template error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrWikiTemplateNotFound
	}

	return nil
}

// UpdateTemplate changes one of the wiki's templates to the name and body, which is rendered and sanitized as a page's
// is. Pages made from it are left as they are.
func (s *Service) UpdateTemplate(ctx context.Context, wikiID string, templateID string, name string,
	input thunderdome.WikiPageInput,
) error {
	body, _, err := s.RenderPage(input)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_template SET name = $3, format = $4, markdown = $5, body_html = $6
		WHERE wiki_id = $1 AND id = $2`,
		wikiID, templateID, name, input.Format, input.Markdown, body)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return thunderdome.ErrWikiTemplateNameTaken
	case err != nil:
		return fmt.Errorf("update wiki template error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrWikiTemplateNotFound
	}

	return nil
}
