package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Diagrams lists what a page of the wiki can show: the diagrams of the projects of its owner that the viewer can open
func (s *Service) Diagrams(ctx context.Context, wikiID string, viewerID string,
) ([]*thunderdome.WikiDiagram, error) {
	diagrams := make([]*thunderdome.WikiDiagram, 0)
	if wikiID == "" {
		return diagrams, nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT d.id, project.id, project.name, d.name,
			COALESCE((SELECT MAX(v.version) FROM thunderdome.diagram_version v WHERE v.diagram_id = d.id), 0)
		FROM thunderdome.wiki w
		JOIN thunderdome.project ON `+ownerProjects+`
		JOIN thunderdome.diagram d ON d.project_id = project.id
		WHERE w.id = $1 AND project.archived_at IS NULL AND `+project.VisibleTo("$2")+`
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = project.id AND f.feature = $3)
		ORDER BY lower(project.name), project.id, lower(d.name), d.id LIMIT 500`,
		wikiID, viewerID, thunderdome.ProjectFeatureDiagrams)
	if err != nil {
		return nil, fmt.Errorf("get wiki diagrams error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		d := &thunderdome.WikiDiagram{}
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.ProjectName, &d.Name, &d.Version); err != nil {
			return nil, fmt.Errorf("scan wiki diagram error: %w", err)
		}
		diagrams = append(diagrams, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki diagrams rows error: %w", err)
	}

	return diagrams, nil
}
