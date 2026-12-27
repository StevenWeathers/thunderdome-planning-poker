package roadmap

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/riskref"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListRoadmapUpdates gets the latest status updates of a roadmap, newest first
func (s *Service) ListRoadmapUpdates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	viewer thunderdome.ItemViewer) ([]*thunderdome.RoadmapUpdate, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	updates, err := s.listUpdates(ctx, roadmapID, thunderdome.RoadmapUpdatesLimit)
	if err != nil || s.RisksOff {
		return updates, err
	}
	ids := make([]string, 0, len(updates))
	for _, u := range updates {
		ids = append(ids, u.ID)
	}
	linked, err := riskref.List(ctx, s.DB, "roadmap_update_risk", "update_id", ids, s.riskFilter(viewer))
	if err != nil {
		return nil, err
	}
	for _, u := range updates {
		u.Risks = linked[u.ID]
	}

	return updates, nil
}

func (s *Service) riskFilter(viewer thunderdome.ItemViewer) riskref.Filter {
	filter := riskref.Filter{Viewer: viewer.UserID, ProjectsOff: s.ProjectsOff}
	if viewer.IsAdmin {
		filter.Viewer = ""
	}

	return filter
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
	viewer thunderdome.ItemViewer, input thunderdome.RoadmapUpdateInput,
) (*thunderdome.RoadmapUpdate, error) {
	if _, err := s.GetRoadmap(ctx, scope, roadmapID); err != nil {
		return nil, err
	}

	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create roadmap update error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	update := &thunderdome.RoadmapUpdate{}
	if err := tx.QueryRowContext(ctx,
		`WITH posted AS (
			INSERT INTO thunderdome.roadmap_update (roadmap_id, health, body, created_by)
			VALUES ($1, $2, $3, $4) RETURNING id, health, body, created_at
		)
		SELECT posted.id, posted.health, posted.body, COALESCE((SELECT name FROM thunderdome.users WHERE id = $4), ''),
			posted.created_at FROM posted`,
		roadmapID, input.Health, input.Body, viewer.UserID,
	).Scan(&update.ID, &update.Health, &update.Body, &update.AuthorName, &update.CreatedAt); err != nil {
		return nil, fmt.Errorf("create roadmap update error: %w", err)
	}

	if !s.RisksOff {
		for _, riskID := range input.RiskIDs {
			if err := riskref.Link(ctx, tx, "roadmap_update_risk", "update_id", update.ID, column, ownerID, riskID, true,
				s.riskFilter(viewer)); err != nil {
				return nil, err
			}
		}
		linked, err := riskref.List(ctx, tx, "roadmap_update_risk", "update_id", []string{update.ID},
			s.riskFilter(viewer))
		if err != nil {
			return nil, err
		}
		update.Risks = linked[update.ID]
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create roadmap update error: %w", err)
	}

	return update, nil
}
