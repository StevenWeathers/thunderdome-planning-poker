package wiki

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetPageShare gets a page's public link, with no token when it has none
func (s *Service) GetPageShare(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiShare, error) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	var token sql.NullString
	var lockedAt sql.NullTime
	var lockReason string
	share := &thunderdome.WikiShare{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT share_token, share_subpages, share_locked_at, share_lock_reason FROM thunderdome.wiki_page
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
		wikiID, pageID,
	).Scan(&token, &share.Subpages, &lockedAt, &lockReason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki page share error: %w", err)
	}
	share.Token = token.String
	share.Subpages = share.Subpages && share.Token != ""
	share.Lock = thunderdome.NewShareLock(lockedAt.Time, lockReason)

	return share, nil
}

// CreatePageShare gives a page a new public link, which replaces any it had. The link covers the pages below the page
// too when subpages is true.
func (s *Service) CreatePageShare(ctx context.Context, wikiID string, pageID string, subpages bool) (string, error) {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return "", err
	}
	if err := requireUnrestricted(ctx, s.DB, wikiID, pageID); err != nil {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("create wiki page share error: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	return token, s.setPageShare(ctx, wikiID, pageID, &token, subpages)
}

// DeletePageShare takes a page's public link away, so that it no longer works
func (s *Service) DeletePageShare(ctx context.Context, wikiID string, pageID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	return s.setPageShare(ctx, wikiID, pageID, nil, false)
}

func (s *Service) setPageShare(ctx context.Context, wikiID string, pageID string, token *string, subpages bool) error {
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET share_token = $3, share_subpages = $4
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL AND ($3::text IS NULL OR share_locked_at IS NULL)`,
		wikiID, pageID, token, subpages)
	if err != nil {
		return fmt.Errorf("set wiki page share error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		if err == nil && token != nil {
			var locked bool
			err = s.DB.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page
				WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL AND share_locked_at IS NOT NULL)`,
				wikiID, pageID,
			).Scan(&locked)
			if locked {
				return thunderdome.ErrPublicLinkLocked
			}
		}

		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}

	return nil
}

// sharedTreeDepthMax stops a tree that somehow loops, as the wiki doesn't allow
const sharedTreeDepthMax = 100

// GetSharedPage gets a page by the token of its public link, or when the link covers sub pages, one of those by its
// ID, along with the pages the link covers. Pages in the trash, of archived projects, and of projects with the wiki
// turned off, aren't given, nor any page that isn't the link's or below it as the tree is now.
func (s *Service) GetSharedPage(ctx context.Context, token string, pageID string) (*thunderdome.SharedWikiPage, error) {
	if len(token) != thunderdome.WikiShareTokenLength {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if pageID != "" {
		if _, err := uuid.Parse(pageID); err != nil {
			return nil, thunderdome.ErrWikiPageNotFound
		}
	}

	page := &thunderdome.SharedWikiPage{Tree: make([]*thunderdome.SharedWikiPageSummary, 0)}
	var subpages bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT p.id, p.title, p.icon, p.cover, p.body_html, p.updated_at, w.id, COALESCE(w.project_id::text, ''),
			p.share_subpages
		FROM thunderdome.wiki_page p
		JOIN thunderdome.wiki w ON w.id = p.wiki_id
		LEFT JOIN thunderdome.project ON project.id = w.project_id
		WHERE p.share_token = $1 AND p.deleted_at IS NULL AND p.share_locked_at IS NULL
			AND `+publicPage("p")+`
			AND (w.project_id IS NULL OR (`+project.Active+` AND NOT EXISTS (
				SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = w.project_id AND f.feature = '`+thunderdome.ProjectFeatureWiki+`')))`, token,
	).Scan(&page.ID, &page.Title, &page.Icon, &page.Cover, &page.BodyHTML, &page.UpdatedAt, &page.WikiID,
		&page.ProjectID, &subpages)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared wiki page error: %w", err)
	}
	page.RootID = page.ID
	if !subpages {
		if pageID != "" && pageID != page.ID {
			return nil, thunderdome.ErrWikiPageNotFound
		}

		return page, nil
	}

	if page.Tree, err = s.sharedTree(ctx, page.WikiID, page.RootID); err != nil {
		return nil, err
	}
	if pageID == "" || pageID == page.ID {
		return page, nil
	}
	if !slices.ContainsFunc(page.Tree, func(p *thunderdome.SharedWikiPageSummary) bool { return p.ID == pageID }) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	// the page asked for is in the tree, so it is in the wiki and not in the trash
	err = s.DB.QueryRowContext(ctx,
		`SELECT id, title, icon, cover, body_html, updated_at FROM thunderdome.wiki_page
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, page.WikiID, pageID,
	).Scan(&page.ID, &page.Title, &page.Icon, &page.Cover, &page.BodyHTML, &page.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared wiki sub page error: %w", err)
	}

	return page, nil
}

// sharedTree gets the page and the pages below it that aren't in the trash, those below one that is not included,
// each under its parent as they are shown in the wiki
func (s *Service) sharedTree(ctx context.Context, wikiID string, rootID string) ([]*thunderdome.SharedWikiPageSummary, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH RECURSIVE tree AS (
			SELECT id, NULL::uuid AS parent_id, title, icon, position, 0 AS depth
			FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
			UNION ALL
			SELECT c.id, c.parent_id, c.title, c.icon, c.position, t.depth + 1
			FROM thunderdome.wiki_page c JOIN tree t ON c.parent_id = t.id
			WHERE c.wiki_id = $1 AND c.deleted_at IS NULL AND c.share_locked_at IS NULL AND t.depth < $3
				AND `+publicPage("c")+`
		)
		SELECT id, parent_id, title, icon FROM tree ORDER BY depth, position, title, id LIMIT $4`,
		wikiID, rootID, sharedTreeDepthMax, thunderdome.WikiPagesMax)
	if err != nil {
		return nil, fmt.Errorf("get shared wiki tree error: %w", err)
	}
	defer rows.Close()

	tree := make([]*thunderdome.SharedWikiPageSummary, 0)
	for rows.Next() {
		p := &thunderdome.SharedWikiPageSummary{}
		if err := rows.Scan(&p.ID, &p.ParentID, &p.Title, &p.Icon); err != nil {
			return nil, fmt.Errorf("scan shared wiki tree error: %w", err)
		}
		tree = append(tree, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get shared wiki tree error: %w", err)
	}

	return tree, nil
}

// GetShareSettings gets the settings of a wiki's public links, which are the defaults for a wiki not made yet
func (s *Service) GetShareSettings(ctx context.Context, wikiID string) (*thunderdome.WikiShareSettings, error) {
	settings := &thunderdome.WikiShareSettings{}
	if wikiID == "" {
		return settings, nil
	}
	err := s.DB.QueryRowContext(ctx,
		`SELECT share_admin_only FROM thunderdome.wiki WHERE id = $1`, wikiID,
	).Scan(&settings.AdminOnly)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get wiki share settings error: %w", err)
	}

	return settings, nil
}

// SetShareSettings changes the settings of a wiki's public links, which apply to pages added from then on
func (s *Service) SetShareSettings(ctx context.Context, wikiID string, settings thunderdome.WikiShareSettings) error {
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki SET share_admin_only = $2 WHERE id = $1`, wikiID, settings.AdminOnly)
	if err != nil {
		return fmt.Errorf("set wiki share settings error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}

	return nil
}
