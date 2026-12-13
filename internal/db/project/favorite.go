package project

import (
	"context"
	"fmt"
)

// IsProjectFavorite gets whether the user marked the project as a favorite
func (s *Service) IsProjectFavorite(ctx context.Context, projectID string, userID string) (bool, error) {
	var favorite bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_favorite WHERE project_id = $1 AND user_id = $2)`,
		projectID, userID,
	).Scan(&favorite); err != nil {
		return false, fmt.Errorf("get project favorite error: %w", err)
	}

	return favorite, nil
}

// SetProjectFavorite marks the project as a favorite of the user, or takes the mark back. Whether they can open the
// project is for the caller to have checked.
func (s *Service) SetProjectFavorite(ctx context.Context, projectID string, userID string, favorite bool) error {
	query := `DELETE FROM thunderdome.project_favorite WHERE project_id = $1 AND user_id = $2`
	if favorite {
		query = `INSERT INTO thunderdome.project_favorite (project_id, user_id) VALUES ($1, $2)
			ON CONFLICT (project_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, projectID, userID); err != nil {
		return fmt.Errorf("set project favorite error: %w", err)
	}

	return nil
}
