package wiki

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetPageShare gets the token of a page's public link, empty when it has none
func (s *Service) GetPageShare(ctx context.Context, wikiID string, pageID string) (string, error) {
	var token sql.NullString
	err := s.DB.QueryRowContext(ctx,
		`SELECT share_token FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
		wikiID, pageID,
	).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get wiki page share error: %w", err)
	}

	return token.String, nil
}

// CreatePageShare gives a page a new public link, which replaces any it had
func (s *Service) CreatePageShare(ctx context.Context, wikiID string, pageID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("create wiki page share error: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	return token, s.setPageShare(ctx, wikiID, pageID, &token)
}

// DeletePageShare takes a page's public link away, so that it no longer works
func (s *Service) DeletePageShare(ctx context.Context, wikiID string, pageID string) error {
	return s.setPageShare(ctx, wikiID, pageID, nil)
}

func (s *Service) setPageShare(ctx context.Context, wikiID string, pageID string, token *string) error {
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET share_token = $3 WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
		wikiID, pageID, token)
	if err != nil {
		return fmt.Errorf("set wiki page share error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}

	return nil
}

// GetSharedPage gets a page by the token of its public link. Pages in the trash, of archived projects, and of projects
// with the wiki turned off, aren't given.
func (s *Service) GetSharedPage(ctx context.Context, token string) (*thunderdome.SharedWikiPage, error) {
	if len(token) != thunderdome.WikiShareTokenLength {
		return nil, thunderdome.ErrWikiPageNotFound
	}

	page := &thunderdome.SharedWikiPage{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT p.title, p.icon, p.cover, p.body_html, p.updated_at, w.id, COALESCE(w.project_id::text, '')
		FROM thunderdome.wiki_page p
		JOIN thunderdome.wiki w ON w.id = p.wiki_id
		LEFT JOIN thunderdome.project ON project.id = w.project_id
		WHERE p.share_token = $1 AND p.deleted_at IS NULL
			AND (w.project_id IS NULL OR (`+project.Active+` AND NOT EXISTS (
				SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = w.project_id AND f.feature = '`+thunderdome.ProjectFeatureWiki+`')))`, token,
	).Scan(&page.Title, &page.Icon, &page.Cover, &page.BodyHTML, &page.UpdatedAt, &page.WikiID, &page.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared wiki page error: %w", err)
	}

	return page, nil
}
