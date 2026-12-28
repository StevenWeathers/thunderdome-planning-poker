package project

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AssociateRetro associates a sprint retrospective with a project
func (s *Service) AssociateRetro(ctx context.Context, projectID string, retroID string) error {
	return s.associate(ctx,
		`INSERT INTO thunderdome.project_retro (retro_id, project_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		projectID, retroID)
}

// ListRetros retrieves a list of retrospectives associated with a project, or those of one of its sprints, each told
// with its sprint while the project has sprints on
func (s *Service) ListRetros(ctx context.Context, projectID string, sprintID string, limit int, offset int) ([]*thunderdome.Retro, error) {
	retros := make([]*thunderdome.Retro, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.name, COALESCE(sp.id::text, ''), COALESCE(sp.name, '')
		FROM thunderdome.project_retro pr
		JOIN thunderdome.retro r ON r.id = pr.retro_id
		LEFT JOIN thunderdome.project_sprint sp ON sp.id = pr.sprint_id AND `+sprintsShown("pr.project_id")+`
		WHERE pr.project_id = $1 AND ($4::text = '' OR pr.sprint_id = NULLIF($4::text, '')::uuid)
		ORDER BY r.created_date DESC
		LIMIT $2 OFFSET $3`,
		projectID, limit, offset, sprintID)
	if err != nil {
		return nil, fmt.Errorf("list project retros error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		retro := &thunderdome.Retro{}
		if err := rows.Scan(&retro.ID, &retro.Name, &retro.SprintID, &retro.SprintName); err != nil {
			return nil, fmt.Errorf("scan project retro error: %w", err)
		}
		retros = append(retros, retro)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project retros error: %w", err)
	}

	return retros, nil
}

// RemoveRetro removes the association of a retrospective with a project
func (s *Service) RemoveRetro(ctx context.Context, projectID string, retroID string) error {
	return s.deleteOne(ctx, fmt.Errorf("no retro %s for project %s", retroID, projectID),
		`DELETE FROM thunderdome.project_retro WHERE project_id = $1 AND retro_id = $2`, projectID, retroID)
}
