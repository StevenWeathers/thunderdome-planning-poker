// Package publiclink provides what admins do with the public links of wiki pages, storyboards, roadmaps, diagrams,
// sketchboards and feedback portals
package publiclink

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the public link data service
type Service struct {
	DB *sql.DB
}

// tables are where each kind of content is kept, and the column it is known by
var tables = map[string]struct{ name, key string }{
	thunderdome.PublicLinkWikiPage:       {"thunderdome.wiki_page", "id"},
	thunderdome.PublicLinkStoryboard:     {"thunderdome.storyboard", "id"},
	thunderdome.PublicLinkRoadmap:        {"thunderdome.roadmap", "id"},
	thunderdome.PublicLinkDiagram:        {"thunderdome.diagram", "id"},
	thunderdome.PublicLinkSketchboard:    {"thunderdome.sketchboard", "id"},
	thunderdome.PublicLinkFeedbackPortal: {"thunderdome.feedback_portal", "project_id"},
}

// links selects everything that is public or that sharing is locked of, narrowed by the filter in $1 to $3
const links = `WITH links AS (
		SELECT '` + thunderdome.PublicLinkWikiPage + `' AS type, p.id, p.title::text AS name, w.project_id, w.team_id,
			w.department_id, w.organization_id, NULL::uuid AS user_id, p.share_token,
			p.share_token IS NOT NULL AND p.share_subpages AS subpages, p.share_locked_at, p.share_locked_by,
			p.share_lock_reason, NULL::text AS portal_title, FALSE AS require_login, FALSE AS moderated
		FROM thunderdome.wiki_page p JOIN thunderdome.wiki w ON w.id = p.wiki_id
		WHERE p.share_token IS NOT NULL OR p.share_locked_at IS NOT NULL
		UNION ALL
		SELECT '` + thunderdome.PublicLinkStoryboard + `', s.id, COALESCE(s.name, '')::text, NULL::uuid, s.team_id,
			NULL::uuid, NULL::uuid, s.owner_id, s.share_token, FALSE, s.share_locked_at, s.share_locked_by,
			s.share_lock_reason, NULL::text, FALSE, FALSE
		FROM thunderdome.storyboard s
		WHERE s.share_token IS NOT NULL OR s.share_locked_at IS NOT NULL
		UNION ALL
		SELECT '` + thunderdome.PublicLinkRoadmap + `', r.id, r.name::text, r.project_id, r.team_id, r.department_id,
			r.organization_id, NULL::uuid, r.share_token, FALSE, r.share_locked_at, r.share_locked_by,
			r.share_lock_reason, NULL::text, FALSE, FALSE
		FROM thunderdome.roadmap r
		WHERE r.share_token IS NOT NULL OR r.share_locked_at IS NOT NULL
		UNION ALL
		SELECT '` + thunderdome.PublicLinkDiagram + `', dg.id, dg.name::text, dg.project_id, dg.team_id, dg.department_id,
			dg.organization_id, NULL::uuid, dg.share_token, FALSE, dg.share_locked_at, dg.share_locked_by, dg.share_lock_reason,
			NULL::text, FALSE, FALSE
		FROM thunderdome.diagram dg
		WHERE dg.share_token IS NOT NULL OR dg.share_locked_at IS NOT NULL
		UNION ALL
		SELECT '` + thunderdome.PublicLinkSketchboard + `', sk.id, sk.name::text, sk.project_id, sk.team_id,
			sk.department_id, sk.organization_id, NULL::uuid, sk.share_token, FALSE, sk.share_locked_at,
			sk.share_locked_by, sk.share_lock_reason, NULL::text, FALSE, FALSE
		FROM thunderdome.sketchboard sk
		WHERE sk.share_token IS NOT NULL OR sk.share_locked_at IS NOT NULL
		UNION ALL
		SELECT '` + thunderdome.PublicLinkFeedbackPortal + `', f.project_id, p.name::text, f.project_id, NULL::uuid,
			NULL::uuid, NULL::uuid, NULL::uuid, f.slug, FALSE, f.share_locked_at, f.share_locked_by,
			f.share_lock_reason, f.title::text, f.require_login, f.moderate
		FROM thunderdome.feedback_portal f JOIN thunderdome.project p ON p.id = f.project_id
		WHERE f.enabled OR f.share_locked_at IS NOT NULL
	), filtered AS (
		SELECT * FROM links
		WHERE ($1::text = '' OR type = $1)
			AND ($2::boolean IS NULL OR (share_locked_at IS NOT NULL) = $2)
			AND ($3::text = '' OR name ILIKE $3 ESCAPE '\')
	) `

// ListPublicLinks lists what is public or is locked, the locked first, along with how many there are
func (s *Service) ListPublicLinks(ctx context.Context, filter thunderdome.PublicLinkFilter, limit int, offset int,
) ([]*thunderdome.PublicLink, int, error) {
	args := []any{filter.Type, filter.Locked, searchPattern(filter.Search)}

	var count int
	if err := s.DB.QueryRowContext(ctx, links+`SELECT COUNT(*) FROM filtered`, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count public links error: %w", err)
	}

	// what a project owns is listed as its organization's, department's or team's
	rows, err := s.DB.QueryContext(ctx, links+`
		SELECT l.type, l.id, l.name,
			CASE WHEN t.id IS NOT NULL THEN '`+thunderdome.PublicLinkOwnerTeam+`'
				WHEN d.id IS NOT NULL THEN '`+thunderdome.PublicLinkOwnerDepartment+`'
				WHEN o.id IS NOT NULL THEN '`+thunderdome.PublicLinkOwnerOrganization+`'
				ELSE '`+thunderdome.PublicLinkOwnerUser+`' END,
			COALESCE(t.name, d.name, o.name, u.name, ''), COALESCE(l.share_token, ''), l.subpages,
			l.share_locked_at, l.share_lock_reason, COALESCE(locker.name, ''), l.portal_title, l.require_login,
			l.moderated,
			CASE WHEN l.portal_title IS NULL THEN 0 ELSE (SELECT COUNT(*) FROM thunderdome.feedback_post fp
				WHERE fp.project_id = l.id AND fp.state <> '`+thunderdome.FeedbackStateMerged+`') END
		FROM filtered l
		LEFT JOIN thunderdome.project pj ON pj.id = l.project_id
		LEFT JOIN thunderdome.team t ON t.id = COALESCE(l.team_id, pj.team_id)
		LEFT JOIN thunderdome.organization_department d ON d.id = COALESCE(l.department_id, pj.department_id)
		LEFT JOIN thunderdome.organization o ON o.id = COALESCE(l.organization_id, pj.organization_id)
		LEFT JOIN thunderdome.users u ON u.id = l.user_id
		LEFT JOIN thunderdome.users locker ON locker.id = l.share_locked_by
		ORDER BY l.share_locked_at DESC NULLS LAST, LOWER(l.name), l.id
		LIMIT $4 OFFSET $5`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list public links error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.PublicLink, 0)
	for rows.Next() {
		item := &thunderdome.PublicLink{}
		var lockedAt sql.NullTime
		var reason string
		var portalTitle sql.NullString
		var portal thunderdome.PublicLinkPortal
		if err := rows.Scan(&item.Type, &item.ID, &item.Name, &item.OwnerType, &item.OwnerName, &item.Token,
			&item.Subpages, &lockedAt, &reason, &item.LockedByName, &portalTitle, &portal.RequireLogin,
			&portal.Moderated, &portal.Posts); err != nil {
			return nil, 0, fmt.Errorf("scan public link error: %w", err)
		}
		item.Lock = thunderdome.NewShareLock(lockedAt.Time, reason)
		if portalTitle.Valid {
			portal.Title = portalTitle.String
			item.Portal = &portal
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list public links error: %w", err)
	}

	return items, count, nil
}

// LockPublicLink locks public sharing of something, for the reason given. Its link is left, and isn't served while it
// is locked.
func (s *Service) LockPublicLink(ctx context.Context, linkType string, id string, adminID string, reason string) error {
	table, ok := tables[linkType]
	if !ok {
		return thunderdome.ErrPublicLinkNotFound
	}

	return s.change(ctx, "lock public link",
		`UPDATE `+table.name+` SET share_locked_at = NOW(), share_locked_by = $2, share_lock_reason = $3
		WHERE `+table.key+` = $1`,
		id, adminID, reason)
}

// UnlockPublicLink lets something be shared again. A link it still has works from then on.
func (s *Service) UnlockPublicLink(ctx context.Context, linkType string, id string) error {
	table, ok := tables[linkType]
	if !ok {
		return thunderdome.ErrPublicLinkNotFound
	}

	return s.change(ctx, "unlock public link",
		`UPDATE `+table.name+` SET share_locked_at = NULL, share_locked_by = NULL, share_lock_reason = ''
		WHERE `+table.key+` = $1`, id)
}

func (s *Service) change(ctx context.Context, action string, query string, args ...any) error {
	result, err := s.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s error: %w", action, err)
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		return errors.Join(thunderdome.ErrPublicLinkNotFound, err)
	}

	return nil
}

// searchPattern matches names that hold the text, in which nothing is a wildcard
func searchPattern(text string) string {
	if text == "" {
		return ""
	}

	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}
