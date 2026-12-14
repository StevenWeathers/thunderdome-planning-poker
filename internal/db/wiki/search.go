package wiki

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// readablePages is a query's FROM and WHERE for the pages, as wp, that can be read by the viewer the parameter names,
// who is a global admin when it is empty. Pages in the trash, of archived projects, and of projects with the wiki
// turned off, are left out.
func readablePages(viewer string) string {
	return `FROM thunderdome.wiki_page wp
		JOIN thunderdome.wiki r ON r.id = wp.wiki_id
		LEFT JOIN thunderdome.project ON project.id = r.project_id
		LEFT JOIN thunderdome.team tm ON tm.id = r.team_id
		LEFT JOIN thunderdome.organization_department dep ON dep.id = r.department_id
		LEFT JOIN thunderdome.organization org ON org.id = r.organization_id
		LEFT JOIN thunderdome.organization_department tmdep ON tmdep.id = tm.department_id
		WHERE wp.deleted_at IS NULL
			AND (` + viewer + `::text = '' OR ` + notification.OwnerReader("NULLIF("+viewer+"::text, '')::uuid") + `)
			AND ` + project.Active + `
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = r.project_id AND f.feature = '` + thunderdome.ProjectFeatureWiki + `')`
}

// SearchPages gets a page of the wiki pages, of every wiki the viewer can read, holding all the words searched for.
// Those with the words in their title come first. Pages of archived projects, and of projects with the wiki turned
// off, are left out. An empty viewer is a global admin.
func (s *Service) SearchPages(ctx context.Context, viewerID string, search string, limit int, offset int,
) ([]*thunderdome.WikiSearchResult, int, error) {
	results := make([]*thunderdome.WikiSearchResult, 0)
	terms := thunderdome.SearchTerms(search)
	if len(terms) == 0 {
		return results, 0, nil
	}

	from := readablePages("$2") + `
			AND NOT EXISTS (SELECT 1 FROM unnest($1::text[]) AS term
				WHERE strpos(lower(wp.title || ' ' || wp.search_text), term) = 0)`

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+from, terms, viewerID).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count wiki search results error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title, COALESCE(project.name, tm.name, dep.name, org.name, ''),
			COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
			COALESCE(r.department_id::text, tm.department_id::text, ''),
			COALESCE(r.organization_id::text, dep.organization_id::text, tm.organization_id::text,
				tmdep.organization_id::text, ''),
			wp.search_text
		`+from+`
		ORDER BY CASE
				WHEN NOT EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE strpos(lower(wp.title), term) = 0) THEN 0
				WHEN EXISTS (SELECT 1 FROM unnest($1::text[]) AS term WHERE strpos(lower(wp.title), term) > 0) THEN 1
				ELSE 2
			END, wp.updated_at DESC, wp.id
		LIMIT $3 OFFSET $4`, terms, viewerID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("search wiki pages error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		result := &thunderdome.WikiSearchResult{}
		var text string
		if err := rows.Scan(&result.ID, &result.Title, &result.OwnerName, &result.ProjectID, &result.TeamID,
			&result.DepartmentID, &result.OrganizationID, &text); err != nil {
			return nil, 0, fmt.Errorf("scan wiki search result error: %w", err)
		}
		title := strings.ToLower(result.Title)
		var elsewhere []string
		for _, term := range terms {
			if !strings.Contains(title, term) {
				elsewhere = append(elsewhere, term)
			}
		}
		result.Snippet = thunderdome.SearchExcerpt(text, elsewhere)
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("search wiki pages rows error: %w", err)
	}

	return results, count, nil
}
