package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// dropCandidate is an unfinished item of a sprint, or one under such an item
type dropCandidate struct {
	thunderdome.SprintDropItem
	parentID string
	inSprint bool
	done     bool
}

// dropCandidates gets the unfinished items of a sprint and everything under them, each after what it is under
func dropCandidates(ctx context.Context, q querier, projectID string, sprintID string) ([]dropCandidate, error) {
	rows, err := q.QueryContext(ctx,
		`WITH RECURSIVE tree AS (
			SELECT i.id, 0 AS depth FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND i.sprint_id = $2 AND i.archived_at IS NULL AND s.category <> $3
			UNION ALL
			SELECT child.id, tree.depth + 1 FROM tree
			JOIN thunderdome.project_item child ON child.parent_id = tree.id AND child.archived_at IS NULL
		), deepest AS (
			SELECT id, MAX(depth) AS depth FROM tree GROUP BY id
		)
		SELECT i.id, i.item_key, i.title, COALESCE(i.parent_id::text, ''), COALESCE(i.sprint_id = $2, FALSE),
			s.category = $3
		FROM deepest
		JOIN thunderdome.project_item i ON i.id = deepest.id
		JOIN thunderdome.item_status s ON s.id = i.status_id
		ORDER BY deepest.depth, i.rank, i.id`,
		projectID, sprintID, thunderdome.ItemCategoryDone,
	)
	if err != nil {
		return nil, fmt.Errorf("list items to drop error: %w", err)
	}
	defer rows.Close()

	var candidates []dropCandidate
	for rows.Next() {
		var c dropCandidate
		if err := rows.Scan(&c.ID, &c.ItemKey, &c.Title, &c.parentID, &c.inSprint, &c.done); err != nil {
			return nil, fmt.Errorf("scan item to drop error: %w", err)
		}
		candidates = append(candidates, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list items to drop error: %w", err)
	}

	return candidates, nil
}

// GetSprintDropPreview tells what dropping the unfinished work of the running sprint would reach beyond it
func (s *Service) GetSprintDropPreview(ctx context.Context, projectID string, sprintID string,
) (*thunderdome.SprintDropPreview, error) {
	state, err := sprintState(ctx, s.DB, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	if state != thunderdome.SprintActive {
		return nil, thunderdome.ErrSprintNotActive
	}

	candidates, err := dropCandidates(ctx, s.DB, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	preview := &thunderdome.SprintDropPreview{}
	for _, c := range candidates {
		if !c.inSprint && !c.done {
			preview.SubItems++
		}
	}

	return preview, nil
}

// DropSprint completes the running sprint, giving its unfinished items, and the unfinished items under them, a status
// that closes work without delivering it. Items whose workflow doesn't allow the status are returned: those of the
// sprint go to the backlog, others are left as they are, along with what is under them.
func (s *Service) DropSprint(ctx context.Context, projectID string, sprintID string, userID string, statusID string,
) ([]*thunderdome.SprintDropItem, error) {
	var kept []*thunderdome.SprintDropItem

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := sprintState(ctx, tx, projectID, sprintID)
		if err != nil {
			return err
		}
		if state != thunderdome.SprintActive {
			return thunderdome.ErrSprintNotActive
		}
		lookups, err := s.projectLookups(ctx, tx, projectID)
		if err != nil {
			return err
		}
		status := findEntry(lookups.Statuses, statusID)
		if status == nil || status.Hidden || status.Category != thunderdome.ItemCategoryDone || !status.NotDelivered {
			return thunderdome.ErrSprintInvalid
		}

		kept, err = s.dropUnfinished(ctx, tx, projectID, sprintID, userID, statusID)
		if err != nil {
			return err
		}

		// whatever is still unfinished goes to the backlog
		return s.finishSprint(ctx, tx, projectID, sprintID, userID, "")
	})
	if err != nil {
		return nil, err
	}

	return kept, nil
}

// dropUnfinished drops what it can of a sprint's unfinished work, returning what it couldn't
func (s *Service) dropUnfinished(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, userID string,
	statusID string,
) ([]*thunderdome.SprintDropItem, error) {
	candidates, err := dropCandidates(ctx, tx, projectID, sprintID)
	if err != nil {
		return nil, err
	}

	kept := make([]*thunderdome.SprintDropItem, 0)
	// the items whose unfinished sub-items go with them: those dropped, and finished ones under those
	reaches := make(map[string]bool)
	for _, c := range candidates {
		// an item is dropped for being in the sprint, or for being under one that was
		if !c.inSprint && !reaches[c.parentID] {
			continue
		}
		var previous string
		var done bool
		// read now, as dropping what is above it may have closed it
		if err := tx.QueryRowContext(ctx,
			`SELECT i.status_id, s.category = $2 FROM thunderdome.project_item i
			JOIN thunderdome.item_status s ON s.id = i.status_id WHERE i.id = $1`,
			c.ID, thunderdome.ItemCategoryDone,
		).Scan(&previous, &done); err != nil {
			return nil, fmt.Errorf("get item to drop error: %w", err)
		}
		if done {
			reaches[c.ID] = reaches[c.parentID]
			continue
		}

		// refused before anything is written when the workflow doesn't allow it
		err := s.setStatus(ctx, tx, projectID, c.ID, userID, statusID, false)
		var missing *thunderdome.ItemFieldsRequiredError
		if errors.Is(err, thunderdome.ErrItemTransitionNotAllowed) || errors.Is(err, thunderdome.ErrDefinitionUnmet) ||
			errors.As(err, &missing) {
			item := c.SprintDropItem
			kept = append(kept, &item)
			continue
		}
		if err != nil {
			return nil, err
		}
		reaches[c.ID] = true

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_sprint_drop (sprint_id, item_id, previous_status_id, dropped_status_id)
			VALUES ($1, $2, $3, $4)`,
			sprintID, c.ID, previous, statusID,
		); err != nil {
			return nil, fmt.Errorf("record dropped item error: %w", err)
		}
	}

	return kept, nil
}

// restoreDropped gives the items a sprint's completion dropped their earlier status back, other than those whose
// status or sprint has changed since. Call it while the sprint is still completed. It undoes, so no workflow applies.
func restoreDropped(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, userID string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT d.item_id, d.previous_status_id FROM thunderdome.project_sprint_drop d
		JOIN thunderdome.project_sprint sp ON sp.id = d.sprint_id
		JOIN thunderdome.project_item i ON i.id = d.item_id AND i.project_id = $1 AND i.archived_at IS NULL
			AND i.status_id = d.dropped_status_id
		WHERE d.sprint_id = $2 AND NOT EXISTS (
			SELECT 1 FROM thunderdome.project_item_history h
			WHERE h.item_id = i.id AND h.field = ANY($3::text[]) AND h.created_at > sp.completed_at
		)`,
		projectID, sprintID, []string{thunderdome.ItemHistoryStatus, thunderdome.ItemHistorySprint},
	)
	if err != nil {
		return fmt.Errorf("list dropped items error: %w", err)
	}
	defer rows.Close()

	previous := make(map[string]string)
	for rows.Next() {
		var itemID, statusID string
		if err := rows.Scan(&itemID, &statusID); err != nil {
			return fmt.Errorf("scan dropped item error: %w", err)
		}
		previous[itemID] = statusID
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list dropped items error: %w", err)
	}
	rows.Close()

	for itemID, statusID := range previous {
		if err := writeStatus(ctx, tx, projectID, itemID, userID, statusID); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_sprint_drop WHERE sprint_id = $1`, sprintID,
	); err != nil {
		return fmt.Errorf("clear dropped items error: %w", err)
	}

	return nil
}
