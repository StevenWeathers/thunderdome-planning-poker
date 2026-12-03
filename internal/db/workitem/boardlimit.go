package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetBoardLimits gets the work in progress limits of a project's board columns
func (s *Service) GetBoardLimits(ctx context.Context, projectID string) (thunderdome.BoardLimits, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT category, wip_limit FROM thunderdome.project_board_limit WHERE project_id = $1`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get board limits error: %w", err)
	}
	defer rows.Close()

	limits := make(thunderdome.BoardLimits)
	for rows.Next() {
		var category string
		var limit int
		if err := rows.Scan(&category, &limit); err != nil {
			return nil, fmt.Errorf("scan board limit error: %w", err)
		}
		limits[category] = limit
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get board limits error: %w", err)
	}

	return limits, nil
}

// SetBoardLimits replaces the limits of a project's board, columns left out have none. The limits must be normalized.
func (s *Service) SetBoardLimits(ctx context.Context, projectID string, limits thunderdome.BoardLimits) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_board_limit WHERE project_id = $1`, projectID); err != nil {
			return fmt.Errorf("clear board limits error: %w", err)
		}
		for category, limit := range limits {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.project_board_limit (project_id, category, wip_limit) VALUES ($1, $2, $3)`,
				projectID, category, limit); err != nil {
				return fmt.Errorf("set board limit error: %w", err)
			}
		}

		return nil
	})
}
