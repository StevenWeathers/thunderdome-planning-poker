package project

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListOpenProjects gets the projects the viewer can open that something could be put into: not archived, and with the
// feature on when one is named. An empty viewer is a global admin. Whether the viewer may only look is left to the
// caller.
func (s *Service) ListOpenProjects(ctx context.Context, viewerID string, excludeID string,
	feature string) ([]*thunderdome.ProjectChoice, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT project.id, project.name, project.project_key FROM thunderdome.project
		WHERE project.id <> $2 AND project.archived_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = project.id AND f.feature = $3)
			AND `+OpenTo("$1")+`
		ORDER BY lower(project.name), project.id LIMIT 1000`, viewerID, excludeID, feature)
	if err != nil {
		return nil, fmt.Errorf("list open projects error: %w", err)
	}
	defer rows.Close()

	projects := make([]*thunderdome.ProjectChoice, 0)
	for rows.Next() {
		p := &thunderdome.ProjectChoice{}
		if err := rows.Scan(&p.ID, &p.Name, &p.ProjectKey); err != nil {
			return nil, fmt.Errorf("scan open project error: %w", err)
		}
		projects = append(projects, p)
	}

	return projects, rows.Err()
}
