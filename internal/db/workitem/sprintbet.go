package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sprintBet is a pitch bet in a sprint being completed, with what is under it
type sprintBet struct {
	thunderdome.SprintDropItem
	// finished is whether the pitch itself is done, which is all that finishes a bet
	finished bool
	under    []dropCandidate
}

// sprintBets gets the pitches bet in a sprint, none when the project has pitches off
func sprintBets(ctx context.Context, q querier, projectID string, sprintID string) ([]*sprintBet, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT i.id, i.item_key, i.title, s.category = $3 FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_pitch
		JOIN thunderdome.item_status s ON s.id = i.status_id
		WHERE i.project_id = $1 AND i.sprint_id = $2 AND i.archived_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature off
				WHERE off.project_id = i.project_id AND off.feature = $4)
		ORDER BY i.rank, i.id`,
		projectID, sprintID, thunderdome.ItemCategoryDone, thunderdome.ProjectFeaturePitches,
	)
	if err != nil {
		return nil, fmt.Errorf("list sprint bets error: %w", err)
	}
	defer rows.Close()

	var bets []*sprintBet
	for rows.Next() {
		bet := &sprintBet{}
		if err := rows.Scan(&bet.ID, &bet.ItemKey, &bet.Title, &bet.finished); err != nil {
			return nil, fmt.Errorf("scan sprint bet error: %w", err)
		}
		bets = append(bets, bet)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint bets error: %w", err)
	}
	rows.Close()

	for _, bet := range bets {
		bet.under, err = scanCandidates(ctx, q,
			`WITH RECURSIVE tree AS (
				SELECT id, 1 AS depth FROM thunderdome.project_item WHERE parent_id = $1 AND archived_at IS NULL
				UNION ALL
				SELECT child.id, tree.depth + 1 FROM tree
				JOIN thunderdome.project_item child ON child.parent_id = tree.id AND child.archived_at IS NULL
			)
			SELECT i.id, i.item_key, i.title, i.parent_id::text, COALESCE(i.sprint_id = $2, FALSE), s.category = $3
			FROM tree
			JOIN thunderdome.project_item i ON i.id = tree.id
			JOIN thunderdome.item_status s ON s.id = i.status_id
			ORDER BY tree.depth, i.rank, i.id`,
			bet.ID, sprintID, thunderdome.ItemCategoryDone,
		)
		if err != nil {
			return nil, err
		}
	}

	return bets, nil
}

// betCircuitBreaker drops or extends the unfinished bets of a sprint being completed, and drops the unfinished work of
// the finished ones
type betCircuitBreaker struct {
	bets []*sprintBet
	// the sprint each bet being extended goes to, by its ID
	targets map[string]string
	// every item under a bet, and the bets, which the sprint's other choice leaves alone
	handled map[string]bool
	// what couldn't be dropped
	kept []*thunderdome.SprintDropItem
}

// breakBets drops the work of the bets that aren't extended, before the sprint is recorded
func (s *Service) breakBets(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, userID string,
	statusID string, extend []thunderdome.SprintExtension,
) (*betCircuitBreaker, error) {
	bets, err := sprintBets(ctx, tx, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	breaker := &betCircuitBreaker{
		bets:    bets,
		targets: make(map[string]string),
		handled: make(map[string]bool),
		kept:    make([]*thunderdome.SprintDropItem, 0),
	}

	for _, extension := range extend {
		unfinished := slices.ContainsFunc(bets, func(bet *sprintBet) bool {
			return bet.ID == extension.ItemID && !bet.finished
		})
		if !unfinished {
			return nil, thunderdome.ErrSprintInvalid
		}
		if err := checkExtensionSprint(ctx, tx, projectID, sprintID, extension.TargetSprintID); err != nil {
			return nil, err
		}
		breaker.targets[extension.ItemID] = extension.TargetSprintID
	}
	if len(bets) == 0 {
		return breaker, nil
	}

	statusID, err = s.betDropStatus(ctx, tx, projectID, statusID)
	if err != nil {
		return nil, err
	}
	for _, bet := range bets {
		breaker.handled[bet.ID] = true
		for _, c := range bet.under {
			breaker.handled[c.ID] = true
		}
		if breaker.targets[bet.ID] != "" {
			continue
		}
		if statusID == "" {
			for _, c := range bet.under {
				if !c.done {
					item := c.SprintDropItem
					breaker.kept = append(breaker.kept, &item)
				}
			}
			continue
		}
		// a dropped pitch stays open, however the project treats parents
		kept, err := s.dropItems(context.WithValue(ctx, keptOpen{}, bet.ID), tx, projectID, sprintID, userID, statusID, bet.under,
			map[string]bool{bet.ID: true})
		if err != nil {
			return nil, err
		}
		breaker.kept = append(breaker.kept, kept...)
	}

	return breaker, nil
}

// betDropStatus gets the status the work of a broken bet is closed with: the one asked for, or Won't do, or any other
// that doesn't deliver. Empty when the project has none.
func (s *Service) betDropStatus(ctx context.Context, tx *sql.Tx, projectID string, statusID string) (string, error) {
	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return "", err
	}
	drops := func(status *thunderdome.ItemLookup) bool {
		return !status.Hidden && status.Category == thunderdome.ItemCategoryDone && status.NotDelivered
	}
	if statusID != "" {
		if status := findEntry(lookups.Statuses, statusID); status == nil || !drops(status) {
			return "", thunderdome.ErrSprintInvalid
		}

		return statusID, nil
	}
	for _, status := range lookups.Statuses {
		if drops(status) && (statusID == "" || status.Key == "wont-do") {
			statusID = status.ID
		}
	}

	return statusID, nil
}

// checkExtensionSprint checks a bet can be extended into a sprint: a planned one of the same team
func checkExtensionSprint(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, targetID string) error {
	var allowed bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_sprint target
		JOIN thunderdome.project_sprint sp ON sp.id = $2 AND sp.team_id IS NOT DISTINCT FROM target.team_id
		WHERE target.id = $3 AND target.project_id = $1 AND target.id <> sp.id AND target.started_at IS NULL)`,
		projectID, sprintID, targetID,
	).Scan(&allowed); err != nil {
		return fmt.Errorf("check extension sprint error: %w", err)
	}
	if !allowed {
		return thunderdome.ErrSprintInvalid
	}

	return nil
}

// move takes the unfinished bets out of the sprint being completed, once it is recorded
func (b *betCircuitBreaker) move(ctx context.Context, tx *sql.Tx, sprintID string, userID string) error {
	for _, bet := range b.bets {
		target := b.targets[bet.ID]
		if !bet.finished {
			previous, shaping := "", ""
			// an extended bet carries on as it was, a dropped one is to be shaped again
			if target == "" {
				shaping = thunderdome.PitchStateShaping
				if err := tx.QueryRowContext(ctx,
					`SELECT COALESCE((SELECT bet_state FROM thunderdome.project_item_pitch WHERE item_id = $1), $2)`,
					bet.ID, shaping,
				).Scan(&previous); err != nil {
					return fmt.Errorf("get pitch state error: %w", err)
				}
			}
			if err := moveBetItem(ctx, tx, sprintID, bet.ID, userID, sprintID, target, previous, shaping); err != nil {
				return err
			}
		}
		for _, c := range bet.under {
			var from string
			var done bool
			// read now, as it may have been dropped
			if err := tx.QueryRowContext(ctx,
				`SELECT COALESCE(i.sprint_id::text, ''), s.category = $2 FROM thunderdome.project_item i
				JOIN thunderdome.item_status s ON s.id = i.status_id WHERE i.id = $1`,
				c.ID, thunderdome.ItemCategoryDone,
			).Scan(&from, &done); err != nil {
				return fmt.Errorf("get bet item error: %w", err)
			}
			// an extended bet takes along the work that has no sprint of its own, a broken one leaves nothing behind
			// in the sprint
			if done || (from != sprintID && (from != "" || target == "")) {
				continue
			}
			if err := moveBetItem(ctx, tx, sprintID, c.ID, userID, from, target, "", ""); err != nil {
				return err
			}
		}
	}

	return nil
}

// moveBetItem moves an item of a bet between sprints, either of which may be none, and notes it for reopening
func moveBetItem(ctx context.Context, tx *sql.Tx, sprintID string, itemID string, userID string, from string,
	to string, previousState string, state string,
) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_sprint_bet_move
			(sprint_id, item_id, from_sprint_id, to_sprint_id, previous_state)
		VALUES ($1, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid, NULLIF($5, ''))`,
		sprintID, itemID, from, to, previousState,
	); err != nil {
		return fmt.Errorf("record moved bet error: %w", err)
	}

	return writeSprint(ctx, tx, itemID, userID, to, state)
}

// writeSprint moves an item into or out of a sprint without what usually follows a pitch, giving a pitch the stored
// state named, if any, and keeping its appetite
func writeSprint(ctx context.Context, tx *sql.Tx, itemID string, userID string, sprintID string, state string) error {
	before, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET sprint_id = NULLIF($2, '')::uuid, cooldown_sprint_id = NULL, updated_at = NOW() WHERE id = $1`,
		itemID, sprintID,
	); err != nil {
		return fmt.Errorf("move bet item error: %w", err)
	}
	if state != "" {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_pitch (item_id, bet_state) VALUES ($1, $2)
			ON CONFLICT (item_id) DO UPDATE SET bet_state = EXCLUDED.bet_state`,
			itemID, state,
		); err != nil {
			return fmt.Errorf("set pitch state error: %w", err)
		}
	}

	return recordChanges(ctx, tx, itemID, userID, before)
}

// restoreBets puts back what completing a sprint moved of its bets, other than what has been moved since or went to a
// sprint that has started
func restoreBets(ctx context.Context, tx *sql.Tx, projectID string, sprintID string, userID string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT m.item_id, COALESCE(m.from_sprint_id::text, ''), COALESCE(m.previous_state, '')
		FROM thunderdome.project_sprint_bet_move m
		JOIN thunderdome.project_item i ON i.id = m.item_id AND i.archived_at IS NULL
			AND i.sprint_id IS NOT DISTINCT FROM m.to_sprint_id
		JOIN thunderdome.project_sprint sp ON sp.id = m.sprint_id
		LEFT JOIN thunderdome.project_sprint target ON target.id = m.to_sprint_id
		WHERE m.sprint_id = $1 AND i.project_id = $2 AND target.started_at IS NULL
			-- a dropped pitch that has been bet, or decided about, since stays as it is
			AND NOT (m.previous_state IS NOT NULL AND EXISTS (
				SELECT 1 FROM thunderdome.project_item_history h
				WHERE h.item_id = i.id AND h.field = ANY($3::text[]) AND h.created_at > sp.completed_at
			))`,
		sprintID, projectID, []string{thunderdome.ItemHistorySprint, thunderdome.ItemHistoryBetState},
	)
	if err != nil {
		return fmt.Errorf("list moved bets error: %w", err)
	}
	defer rows.Close()

	type moved struct{ itemID, from, state string }
	var items []moved
	for rows.Next() {
		var m moved
		if err := rows.Scan(&m.itemID, &m.from, &m.state); err != nil {
			return fmt.Errorf("scan moved bet error: %w", err)
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list moved bets error: %w", err)
	}
	rows.Close()

	for _, m := range items {
		if err := writeSprint(ctx, tx, m.itemID, userID, m.from, m.state); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_sprint_bet_move WHERE sprint_id = $1`, sprintID,
	); err != nil {
		return fmt.Errorf("clear moved bets error: %w", err)
	}

	return nil
}
