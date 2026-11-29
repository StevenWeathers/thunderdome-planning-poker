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

// ListRetros retrieves a list of retrospectives associated with a project
func (s *Service) ListRetros(ctx context.Context, projectID string, limit int, offset int) ([]*thunderdome.Retro, error) {
	retros := make([]*thunderdome.Retro, 0)

	err := s.listSessions(ctx,
		`SELECT r.id, r.name
		FROM thunderdome.project_retro pr
		JOIN thunderdome.retro r ON r.id = pr.retro_id
		WHERE pr.project_id = $1
		ORDER BY r.created_date DESC
		LIMIT $2 OFFSET $3`,
		projectID, limit, offset,
		func(row rowScanner) error {
			retro := &thunderdome.Retro{}
			if err := row.Scan(&retro.ID, &retro.Name); err != nil {
				return err
			}
			retros = append(retros, retro)

			return nil
		})
	if err != nil {
		return nil, err
	}

	return retros, nil
}

// RemoveRetro removes the association of a retrospective with a project
func (s *Service) RemoveRetro(ctx context.Context, projectID string, retroID string) error {
	return s.deleteOne(ctx, fmt.Errorf("no retro %s for project %s", retroID, projectID),
		`DELETE FROM thunderdome.project_retro WHERE project_id = $1 AND retro_id = $2`, projectID, retroID)
}
