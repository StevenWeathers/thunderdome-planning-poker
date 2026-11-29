package project

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AssociateStoryboard associates a Storyboard with a project
func (s *Service) AssociateStoryboard(ctx context.Context, projectID string, storyboardID string) error {
	return s.associate(ctx,
		`INSERT INTO thunderdome.project_storyboard (storyboard_id, project_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		projectID, storyboardID)
}

// ListStoryboards retrieves a list of Storyboards associated with a project
func (s *Service) ListStoryboards(ctx context.Context, projectID string, limit int, offset int) ([]*thunderdome.Storyboard, error) {
	storyboards := make([]*thunderdome.Storyboard, 0)

	err := s.listSessions(ctx,
		`SELECT s.id, s.name
		FROM thunderdome.project_storyboard ps
		JOIN thunderdome.storyboard s ON s.id = ps.storyboard_id
		WHERE ps.project_id = $1
		ORDER BY s.created_date DESC
		LIMIT $2 OFFSET $3`,
		projectID, limit, offset,
		func(row rowScanner) error {
			storyboard := &thunderdome.Storyboard{}
			if err := row.Scan(&storyboard.ID, &storyboard.Name); err != nil {
				return err
			}
			storyboards = append(storyboards, storyboard)

			return nil
		})
	if err != nil {
		return nil, err
	}

	return storyboards, nil
}

// RemoveStoryboard removes the association of a Storyboard with a project
func (s *Service) RemoveStoryboard(ctx context.Context, projectID string, storyboardID string) error {
	return s.deleteOne(ctx, fmt.Errorf("no storyboard %s for project %s", storyboardID, projectID),
		`DELETE FROM thunderdome.project_storyboard WHERE project_id = $1 AND storyboard_id = $2`, projectID, storyboardID)
}
