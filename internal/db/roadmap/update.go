package roadmap

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListRoadmapUpdates gets the latest status updates of a roadmap, newest first
func (s *Service) ListRoadmapUpdates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
) ([]*thunderdome.RoadmapUpdate, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	return s.listUpdates(ctx, roadmapID, thunderdome.RoadmapUpdatesLimit)
}

func (s *Service) listUpdates(ctx context.Context, roadmapID string, limit int) ([]*thunderdome.RoadmapUpdate, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.health, u.body, COALESCE(author.name, ''), u.created_at
		FROM thunderdome.roadmap_update u
		LEFT JOIN thunderdome.users author ON author.id = u.created_by
		WHERE u.roadmap_id = $1
		ORDER BY u.created_at DESC, u.id LIMIT $2`, roadmapID, limit)
	if err != nil {
		return nil, fmt.Errorf("list roadmap updates error: %w", err)
	}
	defer rows.Close()

	updates := make([]*thunderdome.RoadmapUpdate, 0)
	for rows.Next() {
		update := &thunderdome.RoadmapUpdate{}
		if err := rows.Scan(&update.ID, &update.Health, &update.Body, &update.AuthorName, &update.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan roadmap update error: %w", err)
		}
		updates = append(updates, update)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list roadmap updates error: %w", err)
	}

	return updates, nil
}

// CreateRoadmapUpdate posts a status update on a roadmap. The input must be normalized.
func (s *Service) CreateRoadmapUpdate(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	userID string, input thunderdome.RoadmapUpdateInput,
) (*thunderdome.RoadmapUpdate, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	update := &thunderdome.RoadmapUpdate{}
	if err := s.DB.QueryRowContext(ctx,
		`WITH posted AS (
			INSERT INTO thunderdome.roadmap_update (roadmap_id, health, body, created_by)
			VALUES ($1, $2, $3, $4) RETURNING id, health, body, created_at
		)
		SELECT posted.id, posted.health, posted.body, COALESCE((SELECT name FROM thunderdome.users WHERE id = $4), ''),
			posted.created_at FROM posted`,
		roadmapID, input.Health, input.Body, userID,
	).Scan(&update.ID, &update.Health, &update.Body, &update.AuthorName, &update.CreatedAt); err != nil {
		return nil, fmt.Errorf("create roadmap update error: %w", err)
	}

	return update, nil
}
