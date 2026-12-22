package workitem

import (
	"context"
	"database/sql"
	"fmt"
)

// The columns of a work item that put it in a group: its release and its sprint
const (
	releaseColumn = "release_id"
	sprintColumn  = "sprint_id"
	// cooldownColumn names the sprint whose cooldown an item is in
	cooldownColumn = "cooldown_sprint_id"
)

func queryIDs(ctx context.Context, q querier, query string, args ...any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list items error: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan item error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list items error: %w", err)
	}

	return ids, nil
}

// itemsToGroup gets the active items to move together: those listed, and with includeChildren the items under each
// that are in no group of this kind, or in the one it is in now. Worked out before anything moves, as what an item is
// leaving decides what goes with it. The column is one of the constants above.
func itemsToGroup(ctx context.Context, tx *sql.Tx, projectID string, column string, itemIDs []string,
	includeChildren bool,
) ([]string, error) {
	var ids []string
	for _, itemID := range itemIDs {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return nil, err
		}
		ids = append(ids, itemID)
		if !includeChildren {
			continue
		}
		children, err := queryIDs(ctx, tx, fmt.Sprintf(
			`WITH RECURSIVE root AS (
				SELECT id, %[1]s AS group_id FROM thunderdome.project_item WHERE id = $1
			), tree AS (
				SELECT id FROM root
				UNION SELECT child.id FROM thunderdome.project_item child
					JOIN tree ON child.parent_id = tree.id
					CROSS JOIN root
					WHERE child.archived_at IS NULL AND (child.%[1]s IS NULL OR child.%[1]s = root.group_id)
			)
			SELECT id FROM tree WHERE id <> $1`, column),
			itemID,
		)
		if err != nil {
			return nil, err
		}
		ids = append(ids, children...)
	}

	return ids, nil
}

// setGroup puts items into a group, or into none when it is empty, recording it on each that changes. The column is
// one of the constants above. With carry a pitch takes its work with it, which is not wanted when
// everything in a sprint is being moved anyway.
func setGroup(ctx context.Context, tx *sql.Tx, userID string, column string, itemIDs []string, groupID string,
	carry bool,
) error {
	for _, itemID := range itemIDs {
		before, err := readItemState(ctx, tx, itemID)
		if err != nil {
			return err
		}
		var from string
		if column == sprintColumn {
			if err := tx.QueryRowContext(ctx,
				`SELECT COALESCE(sprint_id::text, '') FROM thunderdome.project_item WHERE id = $1`, itemID,
			).Scan(&from); err != nil {
				return fmt.Errorf("get item sprint error: %w", err)
			}
		}
		// an item moved into a sprint, or out of every one, leaves the cooldown it was in
		var leave, stillIn string
		if column == sprintColumn {
			leave, stillIn = ", cooldown_sprint_id = NULL", " OR cooldown_sprint_id IS NOT NULL"
		}
		result, err := tx.ExecContext(ctx, fmt.Sprintf(
			`UPDATE thunderdome.project_item SET %[1]s = NULLIF($2, '')::uuid, updated_at = NOW()%[2]s
			WHERE id = $1 AND (%[1]s IS DISTINCT FROM NULLIF($2, '')::uuid%[3]s)`, column, leave, stillIn),
			itemID, groupID,
		)
		if err != nil {
			return fmt.Errorf("set item %s error: %w", column, err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("set item %s error: %w", column, err)
		}
		if count == 0 {
			continue
		}
		if column == sprintColumn {
			if err := followPitch(ctx, tx, userID, itemID, from, groupID, carry); err != nil {
				return err
			}
		}
		if err := recordChanges(ctx, tx, itemID, userID, before); err != nil {
			return err
		}
	}

	return nil
}
