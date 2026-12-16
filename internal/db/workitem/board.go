package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// execer is a querier that can also run a statement, as a database and a transaction can
type execer interface {
	querier
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// boardQuery selects boards of a project, the default one first
const boardQuery = `SELECT b.id, b.project_id, b.name, b.is_default, b.team_id, COALESCE(team.name, ''), b.filters,
		b.column_mode, b.hide_done_after_days, b.block_full_columns, b.created_at, b.updated_at
	FROM thunderdome.project_board b
	LEFT JOIN thunderdome.team ON team.id = b.team_id
	WHERE b.project_id = $1`

func scanBoard(row interface{ Scan(dest ...any) error }) (*thunderdome.Board, error) {
	b := &thunderdome.Board{}
	var filters []byte
	if err := row.Scan(&b.ID, &b.ProjectID, &b.Name, &b.IsDefault, &b.TeamID, &b.TeamName, &filters, &b.ColumnMode,
		&b.HideDoneAfterDays, &b.BlockFullColumns, &b.CreatedAt, &b.UpdatedAt); err != nil {
		return nil, err
	}
	if len(filters) > 0 {
		b.Filters = filters
	}

	return b, nil
}

// ensureDefaultBoard makes sure the project has its default board, which a project made since boards were added gets
// when first asked for. Nothing is made for a project that isn't there.
func ensureDefaultBoard(ctx context.Context, q execer, projectID string) error {
	if _, err := q.ExecContext(ctx,
		`INSERT INTO thunderdome.project_board (project_id, name, is_default)
		SELECT id, 'Board', TRUE FROM thunderdome.project WHERE id = $1
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_board WHERE project_id = $1 AND is_default)
		ON CONFLICT DO NOTHING`,
		projectID,
	); err != nil {
		return fmt.Errorf("ensure default board error: %w", err)
	}

	return nil
}

// resolveBoard gets the ID of one of a project's boards, the default board when none is named
func resolveBoard(ctx context.Context, q execer, projectID string, boardID string) (string, error) {
	if err := ensureDefaultBoard(ctx, q, projectID); err != nil {
		return "", err
	}

	var id string
	err := q.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.project_board
		WHERE project_id = $1 AND (CASE WHEN $2 = '' THEN is_default ELSE id::text = $2 END)`,
		projectID, boardID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if boardID == "" {
			return "", thunderdome.ErrProjectNotFound
		}

		return "", thunderdome.ErrBoardNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find board error: %w", err)
	}

	return id, nil
}

func boardWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrBoardExists
	}

	return fmt.Errorf("%s board error: %w", action, err)
}

// ListBoards gets a project's boards, the default one first
func (s *Service) ListBoards(ctx context.Context, projectID string) ([]*thunderdome.Board, error) {
	if _, err := resolveBoard(ctx, s.DB, projectID, ""); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx, boardQuery+` ORDER BY b.is_default DESC, LOWER(b.name), b.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list boards error: %w", err)
	}
	defer rows.Close()

	boards := make([]*thunderdome.Board, 0)
	for rows.Next() {
		board, err := scanBoard(rows)
		if err != nil {
			return nil, fmt.Errorf("scan board error: %w", err)
		}
		boards = append(boards, board)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list boards error: %w", err)
	}

	return boards, nil
}

// GetBoard gets one of a project's boards
func (s *Service) GetBoard(ctx context.Context, projectID string, boardID string) (*thunderdome.Board, error) {
	id, err := resolveBoard(ctx, s.DB, projectID, boardID)
	if err != nil {
		return nil, err
	}

	board, err := scanBoard(s.DB.QueryRowContext(ctx, boardQuery+` AND b.id = $2`, projectID, id))
	if err != nil {
		return nil, fmt.Errorf("get board error: %w", err)
	}

	return board, nil
}

// CreateBoard adds a board to a project. The input must be normalized.
func (s *Service) CreateBoard(ctx context.Context, projectID string, input thunderdome.BoardInput,
) (*thunderdome.Board, error) {
	var id string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureDefaultBoard(ctx, tx, projectID); err != nil {
			return err
		}
		if err := checkSprintTeam(ctx, tx, projectID, input.TeamID); err != nil {
			if errors.Is(err, thunderdome.ErrSprintInvalid) {
				return thunderdome.ErrBoardInvalid
			}
			return err
		}

		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_board WHERE project_id = $1`, projectID).Scan(&count); err != nil {
			return fmt.Errorf("count boards error: %w", err)
		}
		if count >= thunderdome.BoardsMax {
			return thunderdome.ErrBoardLimitReached
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_board (project_id, name, team_id, filters)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4::jsonb) RETURNING id`,
			projectID, input.Name, input.TeamID, nullableJSON(input.Filters),
		).Scan(&id); err != nil {
			return boardWriteError("create", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetBoard(ctx, projectID, id)
}

// nullableJSON is JSON ready to be stored, nil for none
func nullableJSON(value []byte) any {
	if len(value) == 0 {
		return nil
	}

	return string(value)
}

// UpdateBoard replaces the name and scope of a board. The input must be normalized.
func (s *Service) UpdateBoard(ctx context.Context, projectID string, boardID string, input thunderdome.BoardInput,
) (*thunderdome.Board, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		id, err := resolveBoard(ctx, tx, projectID, boardID)
		if err != nil {
			return err
		}

		var stored string
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(team_id::text, '') FROM thunderdome.project_board WHERE id = $1`, id).Scan(&stored); err != nil {
			return fmt.Errorf("find board team error: %w", err)
		}
		// a team that has left the project can stay on a board, but another has to be one of its teams
		if input.TeamID != stored {
			if err := checkSprintTeam(ctx, tx, projectID, input.TeamID); err != nil {
				if errors.Is(err, thunderdome.ErrSprintInvalid) {
					return thunderdome.ErrBoardInvalid
				}
				return err
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_board SET name = $2, team_id = NULLIF($3, '')::uuid, filters = $4::jsonb,
				updated_at = NOW()
			WHERE id = $1`,
			id, input.Name, input.TeamID, nullableJSON(input.Filters),
		); err != nil {
			return boardWriteError("update", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetBoard(ctx, projectID, boardID)
}

// SetDefaultBoard makes a board the one the project opens
func (s *Service) SetDefaultBoard(ctx context.Context, projectID string, boardID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		id, err := resolveBoard(ctx, tx, projectID, boardID)
		if err != nil {
			return err
		}

		// one at a time, as the index allows a single default
		for _, query := range []string{
			`UPDATE thunderdome.project_board SET is_default = FALSE, updated_at = NOW()
			WHERE project_id = $1 AND is_default AND id <> $2`,
			`UPDATE thunderdome.project_board SET is_default = TRUE, updated_at = NOW() WHERE id = $2 AND project_id = $1`,
		} {
			if _, err := tx.ExecContext(ctx, query, projectID, id); err != nil {
				return fmt.Errorf("set default board error: %w", err)
			}
		}

		return nil
	})
}

// DeleteBoard removes a board that isn't the default, with its limits
func (s *Service) DeleteBoard(ctx context.Context, projectID string, boardID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		id, err := resolveBoard(ctx, tx, projectID, boardID)
		if err != nil {
			return err
		}

		var isDefault bool
		if err := tx.QueryRowContext(ctx,
			`SELECT is_default FROM thunderdome.project_board WHERE id = $1`, id).Scan(&isDefault); err != nil {
			return fmt.Errorf("find board error: %w", err)
		}
		if isDefault {
			return thunderdome.ErrBoardDefault
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.project_board WHERE id = $1`, id); err != nil {
			return fmt.Errorf("delete board error: %w", err)
		}

		return nil
	})
}
