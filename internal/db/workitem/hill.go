package workitem

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// MoveItemOnHill puts a standard item's dot somewhere on the hill, keeping the move and its note. Its status is left
// as it is.
func (s *Service) MoveItemOnHill(ctx context.Context, projectID string, itemID string, userID string,
	move thunderdome.HillMoveInput,
) (*thunderdome.Item, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		var on, standard, done bool
		if err := tx.QueryRowContext(ctx,
			`SELECT NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature off
					WHERE off.project_id = i.project_id AND off.feature IN ($3, $4, $5)),
				t.hierarchy_level = $6, s.category = $7
			FROM thunderdome.project_item i
			JOIN thunderdome.item_type t ON t.id = i.type_id
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND i.id = $2`,
			projectID, itemID, thunderdome.ProjectFeatureHillCharts, thunderdome.ProjectFeatureSprints,
			thunderdome.ProjectFeatureBacklog, thunderdome.ItemLevelStandard, thunderdome.ItemCategoryDone,
		).Scan(&on, &standard, &done); err != nil {
			return fmt.Errorf("get item to move on the hill error: %w", err)
		}
		switch {
		case !on:
			return thunderdome.ErrHillChartsOff
		case !standard:
			return thunderdome.ErrItemNotOnHill
		case done:
			return thunderdome.ErrItemDone
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET hill_position = $2, updated_at = NOW() WHERE id = $1`,
			itemID, *move.Position,
		); err != nil {
			return fmt.Errorf("move item on the hill error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_hill_move (item_id, user_id, position, note)
			VALUES ($1, $2, $3, $4)`,
			itemID, userID, *move.Position, move.Note,
		); err != nil {
			return fmt.Errorf("record hill move error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetItem(ctx, projectID, itemID)
}

// ListHillMoves gets the moves of an item's dot, the latest first
func (s *Service) ListHillMoves(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.HillMove, error) {
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item WHERE project_id = $1 AND id = $2)`,
		projectID, itemID,
	).Scan(&found); err != nil {
		return nil, fmt.Errorf("get item of hill moves error: %w", err)
	}
	if !found {
		return nil, thunderdome.ErrItemNotFound
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT m.id, m.position, m.note, COALESCE(u.name, ''), m.created_at
		FROM thunderdome.project_item_hill_move m
		LEFT JOIN thunderdome.users u ON u.id = m.user_id
		WHERE m.item_id = $1
		ORDER BY m.created_at DESC, m.id`,
		itemID,
	)
	if err != nil {
		return nil, fmt.Errorf("list hill moves error: %w", err)
	}
	defer rows.Close()

	moves := make([]*thunderdome.HillMove, 0)
	for rows.Next() {
		move := &thunderdome.HillMove{}
		if err := rows.Scan(&move.ID, &move.Position, &move.Note, &move.UserName, &move.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan hill move error: %w", err)
		}
		moves = append(moves, move)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list hill moves error: %w", err)
	}

	return moves, nil
}
