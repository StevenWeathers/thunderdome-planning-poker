package sketchboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the projects the board `w` is of, or whose owner it is of: what its shapes can be tied to
const linkProjects = wiki.OwnerProjects

// SketchboardLinkTargets gets what of a kind the viewer can open, by name, among what belongs to the board's owner or
// to the projects under it. An empty viewer is a global admin.
func (s *Service) SketchboardLinkTargets(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	viewerID string, kind string, search string,
) ([]*thunderdome.SketchboardLinkTarget, error) {
	if err := s.owned(ctx, scope, id); err != nil {
		return nil, err
	}
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(search)) + "%"
	// the projects of the board's owner the viewer can open
	from := `FROM thunderdome.sketchboard w
		JOIN thunderdome.project ON ` + linkProjects + ` AND ` + project.Active + ` AND ` + project.OpenTo("$2")

	var query string
	switch kind {
	case thunderdome.SketchboardLinkWorkItem:
		query = `SELECT i.id, i.item_key, '/projects/' || i.project_id || '/items/' || i.id ` + from + `
			JOIN thunderdome.project_item i ON i.project_id = project.id AND i.archived_at IS NULL
			WHERE w.id = $1 AND (i.item_key || ' ' || i.title) ILIKE $3
			ORDER BY i.updated_at DESC, i.id LIMIT $4`
	case thunderdome.SketchboardLinkDiagram:
		// those of the board's owner, and of the projects under it
		query = `SELECT id, name, path FROM (
				SELECT d.id, d.name, '/projects/' || d.project_id || '/diagrams/' || d.id AS path ` + from + `
				JOIN thunderdome.diagram d ON d.project_id = project.id
				WHERE w.id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
					WHERE f.project_id = d.project_id AND f.feature = 'diagrams')
				UNION ALL
				SELECT r.id, r.name, '/diagrams/' || r.id
				FROM thunderdome.sketchboard w
				JOIN thunderdome.diagram r ON r.team_id = w.team_id OR r.department_id = w.department_id
					OR r.organization_id = w.organization_id
				WHERE w.id = $1 AND ($2::text = '' OR ` + notification.OwnerReader("NULLIF($2::text, '')::uuid") + `)
			) found WHERE name ILIKE $3 ORDER BY lower(name), id LIMIT $4`
	case thunderdome.SketchboardLinkService:
		query = `SELECT c.id, c.name, CASE
				WHEN c.team_id IS NOT NULL THEN '/team/' || c.team_id
				WHEN c.department_id IS NOT NULL THEN '/organization/' || od.organization_id || '/department/' || od.id
				ELSE '/organization/' || c.organization_id END || '/services/' || c.id
			FROM thunderdome.catalog_service c
			LEFT JOIN thunderdome.organization_department od ON od.id = c.department_id
			WHERE c.name ILIKE $3 AND EXISTS (SELECT 1 ` + from + `
				JOIN thunderdome.catalog_service_project sp ON sp.project_id = project.id
				WHERE w.id = $1 AND sp.service_id = c.id)
			ORDER BY lower(c.name), c.id LIMIT $4`
	case thunderdome.SketchboardLinkBoard:
		query = `SELECT r.id, r.name, '/sketchboards/' || r.id
			FROM thunderdome.sketchboard w
			JOIN thunderdome.sketchboard r ON r.id <> w.id AND (r.team_id = w.team_id
				OR r.department_id = w.department_id OR r.organization_id = w.organization_id
				OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id
					AND ` + linkProjects + ` AND ` + project.Active + `))
			WHERE w.id = $1 AND r.name ILIKE $3
				AND ($2::text = '' OR ` + notification.OwnerReader("NULLIF($2::text, '')::uuid") + `)
			ORDER BY lower(r.name), r.id LIMIT $4`
	default:
		return nil, thunderdome.ErrSketchboardInvalid
	}

	rows, err := s.DB.QueryContext(ctx, query, id, viewerID, pattern, thunderdome.SketchboardLinkTargetsMax)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard link targets error: %w", err)
	}
	defer rows.Close()

	targets := make([]*thunderdome.SketchboardLinkTarget, 0)
	for rows.Next() {
		target := &thunderdome.SketchboardLinkTarget{Type: kind}
		if err := rows.Scan(&target.ID, &target.Label, &target.Path); err != nil {
			return nil, fmt.Errorf("scan sketchboard link target error: %w", err)
		}
		targets = append(targets, target)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard link targets error: %w", err)
	}

	return targets, nil
}

// FindSketchboard gets where a board the viewer can open now is. An empty viewer is a global admin.
func (s *Service) FindSketchboard(ctx context.Context, id string, viewerID string,
) (*thunderdome.SketchboardLocation, error) {
	found := &thunderdome.SketchboardLocation{ID: id}
	var page, api string
	err := s.DB.QueryRowContext(ctx,
		`SELECT r.name, CASE
				WHEN r.project_id IS NOT NULL THEN '/projects/' || r.project_id
				WHEN r.team_id IS NOT NULL THEN '/team/' || r.team_id
				WHEN r.department_id IS NOT NULL THEN '/organization/' || od.organization_id || '/department/' || od.id
				ELSE '/organization/' || r.organization_id END,
			CASE
				WHEN r.project_id IS NOT NULL THEN '/api/projects/' || r.project_id
				WHEN r.team_id IS NOT NULL THEN '/api/teams/' || r.team_id
				WHEN r.department_id IS NOT NULL
					THEN '/api/organizations/' || od.organization_id || '/departments/' || od.id
				ELSE '/api/organizations/' || r.organization_id END
		FROM thunderdome.sketchboard r
		LEFT JOIN thunderdome.organization_department od ON od.id = r.department_id
		WHERE r.id = $1 AND ($2::text = '' OR `+notification.OwnerReader("NULLIF($2::text, '')::uuid")+`)`,
		id, viewerID).Scan(&found.Name, &page, &api)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find sketchboard error: %w", err)
	}
	found.Path = page + "/sketchboards/" + id
	found.APIPath = api + "/sketchboards/" + id

	return found, nil
}
