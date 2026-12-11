package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetWorkSummary counts a project's active items by the category of their status. As for a release, every story point
// that is a number is added up.
func (s *Service) GetWorkSummary(ctx context.Context, projectID string) (*thunderdome.ItemProgress, error) {
	progress := &thunderdome.ItemProgress{}
	if err := s.DB.QueryRowContext(ctx,
		progressOf+`
		FROM (
			SELECT s.category, s.not_delivered AS dropped,
				CASE WHEN i.story_points ~ '`+pointsText+`' THEN i.story_points::numeric END AS points,
				i.story_points IS NULL OR i.story_points !~ '`+pointsText+`' AS unestimated
			FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND i.archived_at IS NULL
		) counted
		WHERE NOT counted.dropped`,
		projectID,
	).Scan(&progress.ToDo, &progress.InProgress, &progress.Done, &progress.Points, &progress.DonePoints,
		&progress.Unestimated); err != nil {
		return nil, fmt.Errorf("get work summary error: %w", err)
	}

	return progress, nil
}
