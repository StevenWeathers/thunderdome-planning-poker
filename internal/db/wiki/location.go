package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// PageLocation gets a page's title with the IDs that say where it is, to link to it from outside its wiki
func (s *Service) PageLocation(ctx context.Context, pageID string) (*thunderdome.WikiItemPage, error) {
	page := &thunderdome.WikiItemPage{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT wp.id, wp.title, COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
			COALESCE(r.department_id::text, tm.department_id::text, ''),
			COALESCE(r.organization_id::text, dep.organization_id::text, tm.organization_id::text,
				tmdep.organization_id::text, '')
		FROM thunderdome.wiki_page wp
		JOIN thunderdome.wiki r ON r.id = wp.wiki_id
		LEFT JOIN thunderdome.team tm ON tm.id = r.team_id
		LEFT JOIN thunderdome.organization_department dep ON dep.id = r.department_id
		LEFT JOIN thunderdome.organization_department tmdep ON tmdep.id = tm.department_id
		WHERE wp.id = $1 AND wp.deleted_at IS NULL`, pageID,
	).Scan(&page.ID, &page.Title, &page.ProjectID, &page.TeamID, &page.DepartmentID, &page.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki page location error: %w", err)
	}

	return page, nil
}
