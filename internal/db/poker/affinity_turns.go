package poker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// nextTurn is the first eligible user after the current one in the order, wrapping round, or empty when nobody is
func nextTurn(order []string, current string, eligible []string) string {
	from := slices.Index(order, current)
	for i := 1; i <= len(order); i++ {
		if candidate := order[(from+i)%len(order)]; slices.Contains(eligible, candidate) {
			return candidate
		}
	}

	return ""
}

// syncAffinityTurn moves the turn of a game sorting in turns on when asked to, or when the user on turn can no longer
// take it, and adds late joiners to the end of the order. It returns nil for a game that isn't sorting in turns.
func syncAffinityTurn(ctx context.Context, tx *sql.Tx, pokerID string, advance bool) (*thunderdome.AffinityTurn, error) {
	var (
		current       string
		seq           int64
		order, passed pgtype.Array[string]
		scan          = pgtype.NewMap()
	)
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(affinity_turn_user::text, ''), affinity_turn_order::text[], affinity_passed::text[]
		FROM thunderdome.poker
		WHERE id = $1 AND affinity_phase = $2 AND affinity_style = $3 AND end_time IS NULL FOR NO KEY UPDATE;`,
		pokerID, thunderdome.PokerAffinityPhaseSorting, thunderdome.PokerAffinityStyleTurns,
	).Scan(&current, scan.SQLScanner(&order), scan.SQLScanner(&passed))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("affinity turn game query error: %w", err)
	}

	// those here who aren't spectating take turns, in an order that is random for those joining it
	rows, err := tx.QueryContext(ctx, `
		SELECT user_id::text FROM thunderdome.poker_user
		WHERE poker_id = $1 AND active AND NOT abandoned AND NOT spectator
		ORDER BY random();`, pokerID)
	if err != nil {
		return nil, fmt.Errorf("affinity turn users query error: %w", err)
	}
	defer func() { _ = rows.Close() }()
	eligible := make([]string, 0)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("affinity turn users scan error: %w", err)
		}
		eligible = append(eligible, userID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("affinity turn users rows error: %w", err)
	}

	turnOrder := slices.Clone(order.Elements)
	for _, userID := range eligible {
		if !slices.Contains(turnOrder, userID) {
			turnOrder = append(turnOrder, userID)
		}
	}
	next := current
	if advance || !slices.Contains(eligible, current) {
		next = nextTurn(turnOrder, current, eligible)
	}

	if err := tx.QueryRowContext(ctx, `
		UPDATE thunderdome.poker
		SET affinity_turn_user = NULLIF($2, '')::uuid, affinity_turn_order = $3::text[]::uuid[],
			affinity_turn_seq = affinity_turn_seq + 1
		WHERE id = $1 RETURNING affinity_turn_seq;`,
		pokerID, next, turnOrder,
	).Scan(&seq); err != nil {
		return nil, fmt.Errorf("affinity turn update query error: %w", err)
	}

	return &thunderdome.AffinityTurn{
		Style:  thunderdome.PokerAffinityStyleTurns,
		UserID: next,
		Seq:    seq,
		AllPassed: len(eligible) > 0 && !slices.ContainsFunc(eligible, func(userID string) bool {
			return !slices.Contains(passed.Elements, userID)
		}),
	}, nil
}

// inTurnTx runs a change to the turns of a game in a transaction holding the game's row
func (d *Service) inTurnTx(ctx context.Context, pokerID string,
	change func(tx *sql.Tx) (*thunderdome.AffinityTurn, error),
) (*thunderdome.AffinityTurn, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("affinity turn begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// taken first so that changes to a game's turns and moves of its cards wait for each other
	if _, err := tx.ExecContext(ctx, `SELECT id FROM thunderdome.poker WHERE id = $1 FOR NO KEY UPDATE;`, pokerID); err != nil {
		return nil, fmt.Errorf("affinity turn lock query error: %w", err)
	}
	state, err := change(tx)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("affinity turn commit error: %w", err)
	}

	return state, nil
}

// SetAffinityStyle switches between free sorting and turn taking while sorting, or in setup where it takes effect once
// sorting starts
func (d *Service) SetAffinityStyle(ctx context.Context, pokerID string, style string) (*thunderdome.AffinityTurn, error) {
	if style != thunderdome.PokerAffinityStyleFree && style != thunderdome.PokerAffinityStyleTurns {
		return nil, thunderdome.ErrPokerPhaseInvalid
	}

	return d.inTurnTx(ctx, pokerID, func(tx *sql.Tx) (*thunderdome.AffinityTurn, error) {
		var seq int64
		err := tx.QueryRowContext(ctx, `
			UPDATE thunderdome.poker p
			SET affinity_style = $2::varchar, updated_date = NOW(), last_active = NOW(),
				affinity_turn_user = CASE WHEN old.affinity_style = $2::varchar THEN p.affinity_turn_user END,
				affinity_turn_order = CASE WHEN old.affinity_style = $2::varchar THEN p.affinity_turn_order ELSE '{}' END,
				affinity_passed = CASE WHEN old.affinity_style = $2::varchar THEN p.affinity_passed ELSE '{}' END,
				affinity_turn_seq = p.affinity_turn_seq + 1
			FROM thunderdome.poker old
			WHERE p.id = $1 AND old.id = p.id AND p.affinity_phase IN ($3, $4) AND p.end_time IS NULL
			RETURNING p.affinity_turn_seq;`,
			pokerID, style, thunderdome.PokerAffinityPhaseSorting, thunderdome.PokerAffinityPhaseSetup,
		).Scan(&seq)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrPokerPhaseInvalid
		}
		if err != nil {
			return nil, fmt.Errorf("set affinity style query error: %w", err)
		}
		if style == thunderdome.PokerAffinityStyleFree {
			return &thunderdome.AffinityTurn{Style: style, Seq: seq}, nil
		}

		state, err := syncAffinityTurn(ctx, tx, pokerID, false)
		if err == nil && state == nil {
			return &thunderdome.AffinityTurn{Style: style, Seq: seq}, nil
		}

		return state, err
	})
}

// PassAffinityTurn gives up the user's turn without moving a card
func (d *Service) PassAffinityTurn(ctx context.Context, pokerID string, userID string) (*thunderdome.AffinityTurn, error) {
	return d.inTurnTx(ctx, pokerID, func(tx *sql.Tx) (*thunderdome.AffinityTurn, error) {
		result, err := tx.ExecContext(ctx, `
			UPDATE thunderdome.poker SET affinity_passed = array_append(array_remove(affinity_passed, $2), $2)
			WHERE id = $1 AND affinity_turn_user = $2;`, pokerID, userID)
		if err != nil {
			return nil, fmt.Errorf("pass affinity turn query error: %w", err)
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return nil, fmt.Errorf("pass affinity turn rows error: %w", err)
		}
		if rows == 0 {
			return nil, thunderdome.ErrPokerNotYourTurn
		}
		state, err := syncAffinityTurn(ctx, tx, pokerID, true)
		if err == nil && state == nil {
			return nil, thunderdome.ErrPokerPhaseInvalid
		}

		return state, err
	})
}

// SkipAffinityTurn moves the turn on from the user for the facilitator, which doesn't count as a pass. It does
// nothing but say whose turn it is once their turn is over, so a late or repeated skip can't skip someone else.
func (d *Service) SkipAffinityTurn(ctx context.Context, pokerID string, userID string) (*thunderdome.AffinityTurn, error) {
	return d.inTurnTx(ctx, pokerID, func(tx *sql.Tx) (*thunderdome.AffinityTurn, error) {
		var current bool
		if err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(affinity_turn_user::text, '') = $2 FROM thunderdome.poker WHERE id = $1;`,
			pokerID, userID,
		).Scan(&current); err != nil {
			return nil, fmt.Errorf("skip affinity turn query error: %w", err)
		}
		state, err := syncAffinityTurn(ctx, tx, pokerID, current)
		if err == nil && state == nil {
			return nil, thunderdome.ErrPokerPhaseInvalid
		}

		return state, err
	})
}

// SyncAffinityTurn is called when someone joins, leaves or changes whether they spectate. It returns nil for a game
// that isn't sorting in turns.
func (d *Service) SyncAffinityTurn(ctx context.Context, pokerID string) (*thunderdome.AffinityTurn, error) {
	// every game's joins and leaves come here, so only those sorting in turns take the lock
	var inTurns bool
	if err := d.DB.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM thunderdome.poker WHERE id = $1 AND affinity_style = $2);`,
		pokerID, thunderdome.PokerAffinityStyleTurns,
	).Scan(&inTurns); err != nil {
		return nil, fmt.Errorf("sync affinity turn query error: %w", err)
	}
	if !inTurns {
		return nil, nil
	}

	return d.inTurnTx(ctx, pokerID, func(tx *sql.Tx) (*thunderdome.AffinityTurn, error) {
		return syncAffinityTurn(ctx, tx, pokerID, false)
	})
}
