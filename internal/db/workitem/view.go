package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const viewColumns = `id, project_id, name, filters, created_at, updated_at`

func scanView(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemView, error) {
	v := &thunderdome.ItemView{}
	var filters []byte
	if err := row.Scan(&v.ID, &v.ProjectID, &v.Name, &filters, &v.CreatedAt, &v.UpdatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(filters, &v.Filters); err != nil {
		return nil, fmt.Errorf("decode item view filters error: %w", err)
	}

	return v, nil
}

func viewWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrItemViewExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// ListItemViews gets the views the user saved in the project, by name
func (s *Service) ListItemViews(ctx context.Context, projectID string, userID string) ([]*thunderdome.ItemView, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+viewColumns+` FROM thunderdome.project_item_view
		WHERE project_id = $1 AND user_id = $2 ORDER BY lower(name), id`, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("list item views error: %w", err)
	}
	defer rows.Close()

	views := make([]*thunderdome.ItemView, 0)
	for rows.Next() {
		v, err := scanView(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item view error: %w", err)
		}
		views = append(views, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item views error: %w", err)
	}

	return views, nil
}

// CreateItemView saves a view for the user. The input must be normalized.
func (s *Service) CreateItemView(ctx context.Context, projectID string, userID string,
	input thunderdome.ItemViewInput,
) (*thunderdome.ItemView, error) {
	filters, err := json.Marshal(input.Filters)
	if err != nil {
		return nil, fmt.Errorf("encode item view filters error: %w", err)
	}

	var view *thunderdome.ItemView
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		// the project lock keeps simultaneous saves from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_view WHERE project_id = $1 AND user_id = $2`,
			projectID, userID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count item views error: %w", err)
		}
		if count >= thunderdome.ItemViewMaxPerUser {
			return thunderdome.ErrItemViewLimitReached
		}

		var err error
		view, err = scanView(tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_view (project_id, user_id, name, filters)
			VALUES ($1, $2, $3, $4::jsonb) RETURNING `+viewColumns,
			projectID, userID, input.Name, string(filters)))
		if err != nil {
			return viewWriteError("create item view", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return view, nil
}

// UpdateItemView replaces the name and filters of a view the user saved. The input must be normalized.
func (s *Service) UpdateItemView(ctx context.Context, projectID string, userID string, viewID string,
	input thunderdome.ItemViewInput,
) (*thunderdome.ItemView, error) {
	filters, err := json.Marshal(input.Filters)
	if err != nil {
		return nil, fmt.Errorf("encode item view filters error: %w", err)
	}

	view, err := scanView(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.project_item_view SET name = $4, filters = $5::jsonb, updated_at = CURRENT_TIMESTAMP
		WHERE project_id = $1 AND user_id = $2 AND id = $3 RETURNING `+viewColumns,
		projectID, userID, viewID, input.Name, string(filters)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemViewNotFound
	}
	if err != nil {
		return nil, viewWriteError("update item view", err)
	}

	return view, nil
}

// DeleteItemView removes a view the user saved
func (s *Service) DeleteItemView(ctx context.Context, projectID string, userID string, viewID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_view WHERE project_id = $1 AND user_id = $2 AND id = $3`,
		projectID, userID, viewID)
	if err != nil {
		return fmt.Errorf("delete item view error: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return thunderdome.ErrItemViewNotFound
	}

	return nil
}
