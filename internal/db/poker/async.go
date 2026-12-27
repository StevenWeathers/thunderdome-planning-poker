package poker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OpenAsyncVoting moves an async game from setup or review to voting, keeping any votes already cast.
// A nil deadline leaves voting open until the facilitator closes it.
func (d *Service) OpenAsyncVoting(ctx context.Context, pokerID string, deadline *time.Time) error {
	if err := validateDeadline(deadline); err != nil {
		return err
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("open async voting begin error: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		UPDATE thunderdome.poker p
		SET async_phase = $2, voting_deadline = $3, voting_locked = true, active_story_id = NULL,
			updated_date = NOW(), last_active = NOW()
		WHERE p.id = $1 AND p.async_phase IN ($4, $5) AND p.end_time IS NULL
			AND EXISTS (SELECT 1 FROM thunderdome.poker_story s WHERE s.poker_id = p.id);`,
		pokerID, thunderdome.PokerAsyncPhaseVoting, deadline,
		thunderdome.PokerAsyncPhaseSetup, thunderdome.PokerAsyncPhaseReview,
	)
	if err != nil {
		return fmt.Errorf("open async voting query error: %v", err)
	}
	if err := requirePhaseChanged(result); err != nil {
		return err
	}

	// end any live revote, an active story would otherwise be treated as live voting
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.poker_story SET active = false, updated_date = NOW() WHERE poker_id = $1 AND active;`,
		pokerID,
	); err != nil {
		return fmt.Errorf("open async voting deactivate story query error: %v", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("open async voting commit error: %v", err)
	}

	return nil
}

// CloseAsyncVoting moves an async game from voting to review, which reveals the votes
func (d *Service) CloseAsyncVoting(ctx context.Context, pokerID string) error {
	result, err := d.DB.ExecContext(ctx, `
		UPDATE thunderdome.poker
		SET async_phase = $2, updated_date = NOW(), last_active = NOW()
		WHERE id = $1 AND async_phase = $3 AND end_time IS NULL;`,
		pokerID, thunderdome.PokerAsyncPhaseReview, thunderdome.PokerAsyncPhaseVoting,
	)
	if err != nil {
		return fmt.Errorf("close async voting query error: %v", err)
	}

	return requirePhaseChanged(result)
}

// UpdateVotingDeadline sets or, when nil, removes the deadline of an async game that is voting
func (d *Service) UpdateVotingDeadline(ctx context.Context, pokerID string, deadline *time.Time) error {
	if err := validateDeadline(deadline); err != nil {
		return err
	}

	result, err := d.DB.ExecContext(ctx, `
		UPDATE thunderdome.poker
		SET voting_deadline = $2, updated_date = NOW(), last_active = NOW()
		WHERE id = $1 AND async_phase = $3 AND end_time IS NULL;`,
		pokerID, deadline, thunderdome.PokerAsyncPhaseVoting,
	)
	if err != nil {
		return fmt.Errorf("update voting deadline query error: %v", err)
	}

	return requirePhaseChanged(result)
}

// requireLiveControls rejects story controls that wipe, reveal or finalize votes while an async game
// is in setup or voting, or at any time in an affinity game, and reports whether the game is async
func (d *Service) requireLiveControls(pokerID string) (async bool, err error) {
	var blocked bool
	err = d.DB.QueryRow(
		`SELECT async_phase IS NOT NULL, COALESCE(async_phase IN ($2, $3), false) OR affinity_phase IS NOT NULL
		FROM thunderdome.poker WHERE id = $1;`,
		pokerID, thunderdome.PokerAsyncPhaseSetup, thunderdome.PokerAsyncPhaseVoting,
	).Scan(&async, &blocked)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("poker phase lookup query error: %v", err)
	}
	if blocked {
		return async, thunderdome.ErrPokerPhaseInvalid
	}

	return async, nil
}

func validateDeadline(deadline *time.Time) error {
	if deadline != nil && !deadline.After(time.Now()) {
		return thunderdome.ErrPokerDeadlineInvalid
	}

	return nil
}

func requirePhaseChanged(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("poker phase rows affected error: %v", err)
	}
	if rows == 0 {
		return thunderdome.ErrPokerPhaseInvalid
	}

	return nil
}
