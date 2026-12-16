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

const viewColumns = `id, project_id, name, shared, filters, created_at, updated_at`

func scanView(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemView, error) {
	v := &thunderdome.ItemView{}
	var filters []byte
	if err := row.Scan(&v.ID, &v.ProjectID, &v.Name, &v.Shared, &filters, &v.CreatedAt, &v.UpdatedAt); err != nil {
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

// ListItemViews gets the views the user saved in the project and those it shares, the shared ones first, by name
func (s *Service) ListItemViews(ctx context.Context, projectID string, userID string) ([]*thunderdome.ItemView, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+viewColumns+` FROM thunderdome.project_item_view
		WHERE project_id = $1 AND (shared OR user_id = $2) ORDER BY shared DESC, lower(name), id`, projectID, userID)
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

// CreateItemView saves a view for the user, which only a project admin shares. The input must be normalized.
func (s *Service) CreateItemView(ctx context.Context, projectID string, userID string, isAdmin bool,
	input thunderdome.ItemViewInput,
) (*thunderdome.ItemView, error) {
	if input.Shared && !isAdmin {
		return nil, thunderdome.ErrItemViewForbidden
	}
	filters, err := json.Marshal(input.Filters)
	if err != nil {
		return nil, fmt.Errorf("encode item view filters error: %w", err)
	}

	var view *thunderdome.ItemView
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		// the project lock keeps simultaneous saves from passing the limit together
		if err := checkViewLimit(ctx, tx, projectID, userID, input.Shared, ""); err != nil {
			return err
		}

		var err error
		view, err = scanView(tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_view (project_id, user_id, name, shared, filters)
			VALUES ($1, $2, $3, $4, $5::jsonb) RETURNING `+viewColumns,
			projectID, userID, input.Name, input.Shared, string(filters)))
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

// checkViewLimit turns away a view that would pass the limit of the person's own views, or of the project's shared
// ones. The view being changed, if any, is not counted.
func checkViewLimit(ctx context.Context, tx *sql.Tx, projectID string, userID string, shared bool, exceptID string,
) error {
	query := `SELECT COUNT(*) FROM thunderdome.project_item_view WHERE project_id = $1 AND shared = $2
		AND ($3 OR user_id = $4) AND id::text <> $5`
	limit := thunderdome.ItemViewMaxPerUser
	limitErr := thunderdome.ErrItemViewLimitReached
	if shared {
		limit = thunderdome.ItemViewMaxShared
		limitErr = thunderdome.ErrItemViewSharedLimitReached
	}

	var count int
	if err := tx.QueryRowContext(ctx, query, projectID, shared, shared, userID, exceptID).Scan(&count); err != nil {
		return fmt.Errorf("count item views error: %w", err)
	}
	if count >= limit {
		return limitErr
	}

	return nil
}

// UpdateItemView replaces the name, sharing and filters of a view. A person changes their own personal views, and
// project admins change the shared ones and share their own. A view that stops being shared becomes the admin's own.
// The input must be normalized.
func (s *Service) UpdateItemView(ctx context.Context, projectID string, userID string, isAdmin bool, viewID string,
	input thunderdome.ItemViewInput,
) (*thunderdome.ItemView, error) {
	filters, err := json.Marshal(input.Filters)
	if err != nil {
		return nil, fmt.Errorf("encode item view filters error: %w", err)
	}

	var view *thunderdome.ItemView
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var ownerID string
		var wasShared bool
		err := tx.QueryRowContext(ctx,
			`SELECT user_id, shared FROM thunderdome.project_item_view WHERE project_id = $1 AND id = $2
			AND (shared OR user_id = $3) FOR UPDATE`, projectID, viewID, userID,
		).Scan(&ownerID, &wasShared)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrItemViewNotFound
		}
		if err != nil {
			return fmt.Errorf("get item view error: %w", err)
		}
		if (wasShared || input.Shared) && !isAdmin {
			return thunderdome.ErrItemViewForbidden
		}
		// the person who changes it keeps a view that stops being shared
		if !input.Shared {
			ownerID = userID
		}
		if input.Shared != wasShared {
			if err := checkViewLimit(ctx, tx, projectID, ownerID, input.Shared, viewID); err != nil {
				return err
			}
		}

		view, err = scanView(tx.QueryRowContext(ctx,
			`UPDATE thunderdome.project_item_view SET name = $3, shared = $4, filters = $5::jsonb, user_id = $6,
			updated_at = CURRENT_TIMESTAMP WHERE project_id = $1 AND id = $2 RETURNING `+viewColumns,
			projectID, viewID, input.Name, input.Shared, string(filters), ownerID))
		if err != nil {
			return viewWriteError("update item view", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return view, nil
}

// DeleteItemView removes a view the user saved, or a shared one when the user is a project admin
func (s *Service) DeleteItemView(ctx context.Context, projectID string, userID string, isAdmin bool, viewID string,
) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_view WHERE project_id = $1 AND id = $2
		AND ((NOT shared AND user_id = $3) OR (shared AND $4))`,
		projectID, viewID, userID, isAdmin)
	if err != nil {
		return fmt.Errorf("delete item view error: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return thunderdome.ErrItemViewNotFound
	}

	return nil
}
