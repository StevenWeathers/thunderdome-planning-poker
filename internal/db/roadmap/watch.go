package roadmap

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsRoadmapWatched gets whether the user follows the status updates of one of an owner's roadmaps
func (s *Service) IsRoadmapWatched(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	userID string,
) (bool, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return false, err
	}

	var watching bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.roadmap_watcher WHERE roadmap_id = $1 AND user_id = $2)`,
		roadmapID, userID,
	).Scan(&watching); err != nil {
		return false, fmt.Errorf("get roadmap watch error: %w", err)
	}

	return watching, nil
}

// SetRoadmapWatch starts or stops the user following the status updates of one of an owner's roadmaps
func (s *Service) SetRoadmapWatch(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	userID string, watching bool,
) error {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return err
	}

	query := `DELETE FROM thunderdome.roadmap_watcher WHERE roadmap_id = $1 AND user_id = $2`
	if watching {
		query = `INSERT INTO thunderdome.roadmap_watcher (roadmap_id, user_id) VALUES ($1, $2)
			ON CONFLICT (roadmap_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, roadmapID, userID); err != nil {
		return fmt.Errorf("set roadmap watch error: %w", err)
	}

	return nil
}
