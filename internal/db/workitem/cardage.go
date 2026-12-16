package workitem

import (
	"context"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetCardAges gets how long ago the items in progress first started, as cycle time counts it, and the age past which
// one is slow for the project
func (s *Service) GetCardAges(ctx context.Context, projectID string) (*thunderdome.CardAges, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, EXTRACT(EPOCH FROM NOW() - times.started_at)::float8 / 86400
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id AND st.category = $2
		CROSS JOIN LATERAL (
			SELECT MIN(h.created_at) AS started_at FROM thunderdome.project_item_history h
			WHERE h.item_id = i.id AND h.field = ANY($3::text[]) AND h.new_value->0->>'category' = $2
		) times
		WHERE i.project_id = $1 AND i.archived_at IS NULL AND times.started_at IS NOT NULL`,
		projectID, thunderdome.ItemCategoryInProgress,
		[]string{thunderdome.ItemHistoryCreated, thunderdome.ItemHistoryStatus},
	)
	if err != nil {
		return nil, fmt.Errorf("list card ages error: %w", err)
	}
	defer rows.Close()

	ages := &thunderdome.CardAges{AgeDays: make(map[string]float64)}
	for rows.Next() {
		var id string
		var days float64
		if err := rows.Scan(&id, &days); err != nil {
			return nil, fmt.Errorf("scan card age error: %w", err)
		}
		ages.AgeDays[id] = days
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list card ages error: %w", err)
	}

	finished, err := s.ListCycleTimes(ctx, projectID, thunderdome.ReportFilter{Days: thunderdome.CardAgeHistoryDays})
	if err != nil {
		return nil, err
	}
	ages.SlowAfterDays = slowAfter(finished)

	return ages, nil
}

// slowAfter is the cycle time that CardAgeSlowPercent of the finished items didn't exceed, nil when too few have one
func slowAfter(finished []*thunderdome.CycleTimeItem) *float64 {
	taken := make([]float64, 0, len(finished))
	for _, item := range finished {
		if item.CycleDays != nil {
			taken = append(taken, *item.CycleDays)
		}
	}
	if len(taken) < thunderdome.CardAgeMinFinished {
		return nil
	}
	slices.Sort(taken)
	// the nearest rank, rounding up, as the cycle time report does
	rank := (len(taken)*thunderdome.CardAgeSlowPercent + 99) / 100

	return &taken[rank-1]
}
