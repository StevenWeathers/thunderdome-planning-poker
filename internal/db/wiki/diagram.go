package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Diagrams lists what a page of the wiki can show: the diagrams of the wiki's owner and of what is under it that the
// viewer can open. An empty viewer is a global admin.
func (s *Service) Diagrams(ctx context.Context, wikiID string, viewerID string,
) ([]*thunderdome.WikiDiagram, error) {
	diagrams := make([]*thunderdome.WikiDiagram, 0)
	// an owner has no wiki until something is put in it
	if wikiID == "" {
		return diagrams, nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT r.id, COALESCE(r.project_id::text, ''), COALESCE(rp.name, ''),
			COALESCE(rp.name, rt.name, rd.name, ro.name, ''), r.name,
			COALESCE((SELECT max(v.version) FROM thunderdome.diagram_version v WHERE v.diagram_id = r.id), 0)
		FROM thunderdome.wiki w
		JOIN thunderdome.diagram r ON r.team_id = w.team_id OR r.department_id = w.department_id
			OR r.organization_id = w.organization_id
			OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND `+ownerProjects+`
				AND `+project.Active+` AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
					WHERE f.project_id = r.project_id AND f.feature = $3))
			OR EXISTS (SELECT 1 FROM thunderdome.team t
				LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
				WHERE t.id = r.team_id AND (t.department_id = w.department_id
					OR COALESCE(t.organization_id, od.organization_id) = w.organization_id))
			OR EXISTS (SELECT 1 FROM thunderdome.organization_department od
				WHERE od.id = r.department_id AND od.organization_id = w.organization_id)
		LEFT JOIN thunderdome.project rp ON rp.id = r.project_id
		LEFT JOIN thunderdome.team rt ON rt.id = r.team_id
		LEFT JOIN thunderdome.organization_department rd ON rd.id = r.department_id
		LEFT JOIN thunderdome.organization ro ON ro.id = r.organization_id
		WHERE w.id = $1 AND ($2::text = '' OR `+notification.OwnerReader("NULLIF($2::text, '')::uuid")+`)
		ORDER BY 4, lower(r.name), r.id LIMIT 500`,
		wikiID, viewerID, thunderdome.ProjectFeatureDiagrams)
	if err != nil {
		return nil, fmt.Errorf("get wiki diagrams error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		d := &thunderdome.WikiDiagram{}
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.ProjectName, &d.OwnerName, &d.Name, &d.Version); err != nil {
			return nil, fmt.Errorf("scan wiki diagram error: %w", err)
		}
		diagrams = append(diagrams, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki diagrams rows error: %w", err)
	}

	return diagrams, nil
}
