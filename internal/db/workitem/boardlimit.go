package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetBoardLimits gets the work in progress limits of a board's columns, those of the categories by their name and
// those of the statuses by their ID. The default board when none is named.
func (s *Service) GetBoardLimits(ctx context.Context, projectID string, boardID string,
) (thunderdome.BoardLimits, error) {
	id, err := resolveBoard(ctx, s.DB, projectID, boardID)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT category, wip_limit FROM thunderdome.project_board_limit WHERE board_id = $1
		UNION ALL
		SELECT status_id::text, wip_limit FROM thunderdome.project_board_status_limit WHERE board_id = $1`,
		id)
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

// SetBoardLimits replaces the limits of a board, columns left out have none. The limits must be normalized. A status
// has to be one the project offers.
func (s *Service) SetBoardLimits(ctx context.Context, projectID string, boardID string,
	limits thunderdome.BoardLimits,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		id, err := resolveBoard(ctx, tx, projectID, boardID)
		if err != nil {
			return err
		}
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
				`DELETE FROM thunderdome.`+table+` WHERE board_id = $1`, id); err != nil {
				return fmt.Errorf("clear board limits error: %w", err)
			}
		}
		for column, limit := range limits {
			query := `INSERT INTO thunderdome.project_board_limit (board_id, category, wip_limit) VALUES ($1, $2, $3)`
			if thunderdome.IsStatusColumn(column) {
				query = `INSERT INTO thunderdome.project_board_status_limit (board_id, status_id, wip_limit)
					VALUES ($1, $2, $3)`
			}
			if _, err := tx.ExecContext(ctx, query, id, column, limit); err != nil {
				return fmt.Errorf("set board limit error: %w", err)
			}
		}

		return nil
	})
}

// GetBoardSettings gets how a board is laid out. The default board when none is named.
func (s *Service) GetBoardSettings(ctx context.Context, projectID string, boardID string,
) (thunderdome.BoardSettings, error) {
	settings := thunderdome.BoardSettings{}
	id, err := resolveBoard(ctx, s.DB, projectID, boardID)
	if err != nil {
		return settings, err
	}

	var days int
	var block bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT column_mode, hide_done_after_days, block_full_columns FROM thunderdome.project_board WHERE id = $1`, id,
	).Scan(&settings.ColumnMode, &days, &block); err != nil {
		return settings, fmt.Errorf("get board settings error: %w", err)
	}
	settings.HideDoneAfterDays, settings.BlockFullColumns = &days, &block

	settings.BacklogStatusIDs = make([]string, 0)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT b.status_id FROM thunderdome.project_backlog_status b
		JOIN thunderdome.item_status st ON st.id = b.status_id AND st.category = $2
		WHERE b.board_id = $1
		ORDER BY st.sort_order, b.status_id`,
		id, thunderdome.ItemCategoryToDo,
	)
	if err != nil {
		return settings, fmt.Errorf("get backlog statuses error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var statusID string
		if err := rows.Scan(&statusID); err != nil {
			return settings, fmt.Errorf("scan backlog status error: %w", err)
		}
		settings.BacklogStatusIDs = append(settings.BacklogStatusIDs, statusID)
	}
	if err := rows.Err(); err != nil {
		return settings, fmt.Errorf("get backlog statuses error: %w", err)
	}

	return settings, nil
}

// SetBoardSettings sets how a board is laid out. The settings must be normalized.
func (s *Service) SetBoardSettings(ctx context.Context, projectID string, boardID string,
	settings thunderdome.BoardSettings,
) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		id, err := resolveBoard(ctx, tx, projectID, boardID)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_board SET column_mode = $2,
				hide_done_after_days = COALESCE($3::int, hide_done_after_days),
				block_full_columns = COALESCE($4::boolean, block_full_columns), updated_at = NOW()
			WHERE id = $1`,
			id, settings.ColumnMode, settings.HideDoneAfterDays, settings.BlockFullColumns); err != nil {
			return fmt.Errorf("set board settings error: %w", err)
		}

		if settings.BacklogStatusIDs == nil {
			return nil
		}

		return s.setBacklogStatuses(ctx, tx, projectID, id, settings.BacklogStatusIDs)
	})
}

// setBacklogStatuses replaces a board's backlog statuses, which have to be To do statuses the project offers, leaving
// at least one that isn't for work that is ready to start
func (s *Service) setBacklogStatuses(ctx context.Context, tx *sql.Tx, projectID string, boardID string,
	ids []string,
) error {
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
		`DELETE FROM thunderdome.project_backlog_status WHERE board_id = $1`, boardID); err != nil {
		return fmt.Errorf("clear backlog statuses error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_backlog_status (board_id, status_id)
		SELECT $1, unnest($2::text[]::uuid[])`, boardID, ids); err != nil {
		return fmt.Errorf("set backlog statuses error: %w", err)
	}

	return nil
}
