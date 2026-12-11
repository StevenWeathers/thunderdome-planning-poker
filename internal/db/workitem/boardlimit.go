package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetBoardLimits gets the work in progress limits of a project's board columns, those of the categories by their name
// and those of the statuses by their ID
func (s *Service) GetBoardLimits(ctx context.Context, projectID string) (thunderdome.BoardLimits, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT category, wip_limit FROM thunderdome.project_board_limit WHERE project_id = $1
		UNION ALL
		SELECT status_id::text, wip_limit FROM thunderdome.project_board_status_limit WHERE project_id = $1`,
		projectID)
	if err != nil {
		return nil, fmt.Errorf("get board limits error: %w", err)
	}
	defer rows.Close()

	limits := make(thunderdome.BoardLimits)
	for rows.Next() {
		var column string
		var limit int
		if err := rows.Scan(&column, &limit); err != nil {
			return nil, fmt.Errorf("scan board limit error: %w", err)
		}
		limits[column] = limit
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get board limits error: %w", err)
	}

	return limits, nil
}

// SetBoardLimits replaces the limits of a project's board, columns left out have none. The limits must be normalized.
// A status has to be one the project offers.
func (s *Service) SetBoardLimits(ctx context.Context, projectID string, limits thunderdome.BoardLimits) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if len(limits) > 0 {
			lookups, err := s.projectLookups(ctx, tx, projectID)
			if err != nil {
				return err
			}
			for column := range limits {
				if thunderdome.IsStatusColumn(column) && findEntry(lookups.Statuses, column) == nil {
					return thunderdome.ErrBoardLimitInvalid
				}
			}
		}

		for _, table := range []string{"project_board_limit", "project_board_status_limit"} {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.`+table+` WHERE project_id = $1`, projectID); err != nil {
				return fmt.Errorf("clear board limits error: %w", err)
			}
		}
		for column, limit := range limits {
			query := `INSERT INTO thunderdome.project_board_limit (project_id, category, wip_limit) VALUES ($1, $2, $3)`
			if thunderdome.IsStatusColumn(column) {
				query = `INSERT INTO thunderdome.project_board_status_limit (project_id, status_id, wip_limit)
					VALUES ($1, $2, $3)`
			}
			if _, err := tx.ExecContext(ctx, query, projectID, column, limit); err != nil {
				return fmt.Errorf("set board limit error: %w", err)
			}
		}

		return nil
	})
}

// GetBoardSettings gets how a project's board is laid out, with the defaults for a project that never set it
func (s *Service) GetBoardSettings(ctx context.Context, projectID string) (thunderdome.BoardSettings, error) {
	days := thunderdome.BoardHideDoneDefaultDays
	settings := thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeCategory, HideDoneAfterDays: &days}

	var exists bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE id = $1)`, projectID).Scan(&exists); err != nil {
		return settings, fmt.Errorf("get board settings error: %w", err)
	}
	if !exists {
		return settings, thunderdome.ErrProjectNotFound
	}

	err := s.DB.QueryRowContext(ctx,
		`SELECT board_column_mode, board_hide_done_after_days FROM thunderdome.project_setting WHERE project_id = $1`,
		projectID,
	).Scan(&settings.ColumnMode, &days)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return settings, fmt.Errorf("get board settings error: %w", err)
	}

	settings.BacklogStatusIDs = make([]string, 0)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT b.status_id FROM thunderdome.project_backlog_status b
		JOIN thunderdome.item_status st ON st.id = b.status_id AND st.category = $2
		WHERE b.project_id = $1
		ORDER BY st.sort_order, b.status_id`,
		projectID, thunderdome.ItemCategoryToDo,
	)
	if err != nil {
		return settings, fmt.Errorf("get backlog statuses error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return settings, fmt.Errorf("scan backlog status error: %w", err)
		}
		settings.BacklogStatusIDs = append(settings.BacklogStatusIDs, id)
	}
	if err := rows.Err(); err != nil {
		return settings, fmt.Errorf("get backlog statuses error: %w", err)
	}

	return settings, nil
}

// SetBoardSettings sets how a project's board is laid out. The settings must be normalized.
func (s *Service) SetBoardSettings(ctx context.Context, projectID string, settings thunderdome.BoardSettings) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_setting (project_id, board_column_mode, board_hide_done_after_days)
			VALUES ($1, $2, COALESCE($3::int, $4))
			ON CONFLICT (project_id) DO UPDATE SET board_column_mode = EXCLUDED.board_column_mode,
				board_hide_done_after_days = COALESCE($3::int, project_setting.board_hide_done_after_days),
				updated_at = NOW()`,
			projectID, settings.ColumnMode, settings.HideDoneAfterDays,
			thunderdome.BoardHideDoneDefaultDays); err != nil {
			return fmt.Errorf("set board settings error: %w", err)
		}

		if settings.BacklogStatusIDs == nil {
			return nil
		}

		return s.setBacklogStatuses(ctx, tx, projectID, settings.BacklogStatusIDs)
	})
}

// setBacklogStatuses replaces a project's backlog statuses, which have to be To do statuses it offers, leaving at
// least one that isn't for work that is ready to start
func (s *Service) setBacklogStatuses(ctx context.Context, tx *sql.Tx, projectID string, ids []string) error {
	if len(ids) > 0 {
		lookups, err := s.projectLookups(ctx, tx, projectID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if status := findEntry(lookups.Statuses, id); status == nil || status.Category != thunderdome.ItemCategoryToDo {
				return thunderdome.ErrBoardBacklogStatusInvalid
			}
		}
		if !slices.ContainsFunc(lookups.Statuses, func(status *thunderdome.ItemLookup) bool {
			return status.Category == thunderdome.ItemCategoryToDo && !status.Hidden && !slices.Contains(ids, status.ID)
		}) {
			return thunderdome.ErrBoardBacklogStatusInvalid
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_backlog_status WHERE project_id = $1`, projectID); err != nil {
		return fmt.Errorf("clear backlog statuses error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_backlog_status (project_id, status_id)
		SELECT $1, unnest($2::text[]::uuid[])`, projectID, ids); err != nil {
		return fmt.Errorf("set backlog statuses error: %w", err)
	}

	return nil
}
