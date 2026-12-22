package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ensureActive fails when the project has no such item, or it is archived
func ensureActive(ctx context.Context, q querier, projectID string, itemID string) error {
	var archived bool
	err := q.QueryRowContext(ctx,
		`SELECT archived_at IS NOT NULL FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`,
		projectID, itemID,
	).Scan(&archived)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemNotFound
	}
	if err != nil {
		return fmt.Errorf("find active item error: %w", err)
	}
	if archived {
		return thunderdome.ErrItemArchived
	}

	return nil
}

// archiveState is what deciding on archiving or restoring an item needs
type archiveState struct {
	key            string
	archived       bool
	parentArchived bool
}

func findArchiveState(ctx context.Context, tx *sql.Tx, projectID string, itemID string) (archiveState, error) {
	var state archiveState
	err := tx.QueryRowContext(ctx,
		`SELECT i.item_key, i.archived_at IS NOT NULL, parent.archived_at IS NOT NULL
		FROM thunderdome.project_item i
		LEFT JOIN thunderdome.project_item parent ON parent.id = i.parent_id
		WHERE i.project_id = $1 AND i.id = $2`,
		projectID, itemID,
	).Scan(&state.key, &state.archived, &state.parentArchived)
	if errors.Is(err, sql.ErrNoRows) {
		return state, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return state, fmt.Errorf("find item to archive error: %w", err)
	}

	return state, nil
}

// recordForTree runs a change returning the IDs of the items it reached, recording it on each and telling their
// watchers. Those other than the item the change was made to name it.
func recordForTree(ctx context.Context, tx *sql.Tx, query string, itemID string, itemKey string, userID string,
	field string, kind string,
) error {
	rows, err := tx.QueryContext(ctx, query, itemID)
	if err != nil {
		return fmt.Errorf("%s item error: %w", field, err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan %s item error: %w", field, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s item error: %w", field, err)
	}

	for _, id := range ids {
		var with []thunderdome.ItemHistoryValue
		if id != itemID {
			with = []thunderdome.ItemHistoryValue{{ID: itemID, Name: itemKey}}
		}
		if err := addHistory(ctx, tx, id, userID, field, nil, with); err != nil {
			return err
		}
	}

	return tellOfTree(ctx, tx, ids, itemID, userID, kind)
}

// ArchiveItem archives an item and the items under it. One already archived is left as it is.
func (s *Service) ArchiveItem(ctx context.Context, projectID string, itemID string, userID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		return archiveItem(ctx, tx, projectID, itemID, userID)
	})
}

// archiveItem is ArchiveItem within a change to the project
func archiveItem(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string) error {
	state, err := findArchiveState(ctx, tx, projectID, itemID)
	if err != nil || state.archived {
		return err
	}

	return recordForTree(ctx, tx,
		`WITH RECURSIVE tree AS (
			SELECT id FROM thunderdome.project_item WHERE id = $1
			UNION SELECT child.id FROM thunderdome.project_item child JOIN tree ON child.parent_id = tree.id
		)
		UPDATE thunderdome.project_item SET archived_at = NOW(), updated_at = NOW()
		WHERE id IN (SELECT id FROM tree) AND archived_at IS NULL
		RETURNING id`,
		itemID, state.key, userID, thunderdome.ItemHistoryArchived, thunderdome.NotificationTypeItemArchived,
	)
}

// RestoreItem restores an item along with those under it that were archived with it, leaving any archived on their
// own. The parent must not be archived, so that an active item is never under an archived one.
func (s *Service) RestoreItem(ctx context.Context, projectID string, itemID string, userID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := findArchiveState(ctx, tx, projectID, itemID)
		if err != nil || !state.archived {
			return err
		}
		if state.parentArchived {
			return thunderdome.ErrItemParentArchived
		}

		if err := recordForTree(ctx, tx,
			`WITH RECURSIVE tree AS (
				SELECT id, archived_at FROM thunderdome.project_item WHERE id = $1
				UNION SELECT child.id, child.archived_at FROM thunderdome.project_item child
					JOIN tree ON child.parent_id = tree.id AND child.archived_at = tree.archived_at
			)
			UPDATE thunderdome.project_item SET archived_at = NULL, updated_at = NOW()
			WHERE id IN (SELECT id FROM tree)
			RETURNING id`,
			itemID, state.key, userID, thunderdome.ItemHistoryRestored, thunderdome.NotificationTypeItemRestored,
		); err != nil {
			return err
		}

		// work under way may be back under a bet
		return markBetStarted(ctx, tx, itemID)
	})
}
