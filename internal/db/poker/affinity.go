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

// affinityPhaseFrom is the phases each phase is moved to from. The facilitator moves a game forward, can send one in
// review back to sorting, and can reopen a confirmed one to review.
var affinityPhaseFrom = map[string][]string{
	thunderdome.PokerAffinityPhaseSorting: {thunderdome.PokerAffinityPhaseSetup, thunderdome.PokerAffinityPhaseReview},
	thunderdome.PokerAffinityPhaseReview: {
		thunderdome.PokerAffinityPhaseSorting, thunderdome.PokerAffinityPhaseConfirmed,
	},
}

// SetAffinityPhase moves an affinity game on to sorting or review, back to sorting from review, or back to review once
// confirmed. Sorting first starts with the already pointed stories in their columns, the others unsized; going back to
// it leaves the cards where they are.
func (d *Service) SetAffinityPhase(ctx context.Context, pokerID string, phase string) error {
	from, ok := affinityPhaseFrom[phase]
	if !ok {
		return thunderdome.ErrPokerPhaseInvalid
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set affinity phase begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var previous string
	var voting bool
	err = tx.QueryRowContext(ctx, `
		SELECT p.affinity_phase, p.active_story_id IS NOT NULL FROM thunderdome.poker p
		WHERE p.id = $1 AND p.affinity_phase = ANY($2) AND p.end_time IS NULL
			AND EXISTS (SELECT 1 FROM thunderdome.poker_story s WHERE s.poker_id = p.id)
		FOR NO KEY UPDATE;`,
		pokerID, from,
	).Scan(&previous, &voting)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrPokerPhaseInvalid
	}
	if err != nil {
		return fmt.Errorf("set affinity phase query error: %w", err)
	}
	if voting {
		return thunderdome.ErrPokerVoteOpen
	}

	// everyone gets to move again, so passes from before don't count
	if _, err := tx.ExecContext(ctx, `
		UPDATE thunderdome.poker
		SET affinity_phase = $2, affinity_passed = '{}', updated_date = NOW(), last_active = NOW()
		WHERE id = $1;`,
		pokerID, phase,
	); err != nil {
		return fmt.Errorf("set affinity phase update error: %w", err)
	}

	if previous == thunderdome.PokerAffinityPhaseSetup {
		if _, err := tx.ExecContext(ctx, `
			UPDATE thunderdome.poker_story s
			SET affinity_column = s.points, affinity_last_column = s.points, updated_date = NOW()
			FROM thunderdome.poker p
			WHERE p.id = s.poker_id AND p.id = $1
				AND (s.points = $2 OR (s.points = ANY(p.point_values_allowed) AND NOT s.points = ANY($3)));`,
			pokerID, thunderdome.PokerAffinityUnsureColumn, thunderdome.NonEstimates,
		); err != nil {
			return fmt.Errorf("set affinity phase seed columns query error: %w", err)
		}
	}
	if phase == thunderdome.PokerAffinityPhaseSorting {
		// a game set to sort in turns starts or resumes them now
		if _, err := syncAffinityTurn(ctx, tx, pokerID, false); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set affinity phase commit error: %w", err)
	}

	return nil
}

// lockedCard is a card as it stands, locked for a move by a user who may make one
type lockedCard struct {
	phase        string
	inTurns      bool
	hideIdentity bool
	columns      []string
	column       string
	lastColumn   string
	movedBy      string
	contestMoves int
}

// lockAffinityCard returns the card when the user may move it now, or the error that says why not
func lockAffinityCard(ctx context.Context, tx *sql.Tx, pokerID string, userID string, storyID string) (*lockedCard, error) {
	var (
		card                             lockedCard
		ended, facilitator, participates bool
		values                           pgtype.Array[string]
		style, turn                      string
		voteOpen                         bool
	)
	// locking the game's row keeps its phase from changing under the move, and takes the moves of a game in turn: a move
	// may go on to update the row's last_active, which would deadlock two moves that only shared it
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(p.affinity_phase, ''), p.end_time IS NOT NULL, p.hide_voter_identity, p.point_values_allowed,
			EXISTS (SELECT 1 FROM thunderdome.poker_facilitator f WHERE f.poker_id = p.id AND f.user_id = $2),
			EXISTS (SELECT 1 FROM thunderdome.poker_user u WHERE u.poker_id = p.id AND u.user_id = $2 AND NOT u.spectator),
			p.affinity_style, COALESCE(p.affinity_turn_user::text, ''), p.active_story_id IS NOT NULL
		FROM thunderdome.poker p WHERE p.id = $1 FOR NO KEY UPDATE;`,
		pokerID, sql.NullString{String: userID, Valid: userID != ""},
	).Scan(&card.phase, &ended, &card.hideIdentity, pgtype.NewMap().SQLScanner(&values), &facilitator, &participates,
		&style, &turn, &voteOpen)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrPokerPhaseInvalid
	}
	if err != nil {
		return nil, fmt.Errorf("affinity move game query error: %w", err)
	}

	switch {
	case ended:
		return nil, thunderdome.ErrPokerPhaseInvalid
	case card.phase == thunderdome.PokerAffinityPhaseSorting && userID != "":
		if !participates {
			return nil, thunderdome.ErrPokerSpectatorMove
		}
		card.inTurns = style == thunderdome.PokerAffinityStyleTurns
		if card.inTurns && turn != userID {
			return nil, thunderdome.ErrPokerNotYourTurn
		}
	case card.phase == thunderdome.PokerAffinityPhaseReview:
		if userID != "" && !facilitator {
			return nil, thunderdome.ErrPokerFacilitatorMove
		}
		if userID != "" && voteOpen {
			return nil, thunderdome.ErrPokerVoteOpen
		}
	default:
		return nil, thunderdome.ErrPokerPhaseInvalid
	}

	card.columns = append(slices.DeleteFunc(slices.Clone(values.Elements), func(v string) bool {
		return slices.Contains(thunderdome.NonEstimates, v)
	}), thunderdome.PokerAffinityUnsureColumn)

	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(affinity_column, ''), COALESCE(affinity_last_column, ''),
			COALESCE(affinity_moved_by::text, ''), affinity_contest_moves
		FROM thunderdome.poker_story WHERE poker_id = $1 AND id = $2 FOR UPDATE;`,
		pokerID, storyID,
	).Scan(&card.column, &card.lastColumn, &card.movedBy, &card.contestMoves)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("STORY_NOT_FOUND")
	}
	if err != nil {
		return nil, fmt.Errorf("affinity move card query error: %w", err)
	}

	return &card, nil
}

// CheckAffinityMove returns an error saying why the user can't move the card now. Without one, hideIdentity says
// whether the game keeps who moves cards to itself.
func (d *Service) CheckAffinityMove(ctx context.Context, pokerID string, userID string, storyID string) (hideIdentity bool, err error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("can move affinity card begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	card, err := lockAffinityCard(ctx, tx, pokerID, userID, storyID)
	if err != nil {
		return false, err
	}

	return card.hideIdentity, nil
}

// MoveAffinityCard puts a card in a column, or back among the unsized with an empty one. While sorting, moving a card
// someone else sized to another column counts towards it being contested.
func (d *Service) MoveAffinityCard(ctx context.Context, pokerID string, userID string, storyID string, column string) (*thunderdome.AffinityCard, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("move affinity card begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	card, err := lockAffinityCard(ctx, tx, pokerID, userID, storyID)
	if err != nil {
		return nil, err
	}
	// a turn places an unsized card or moves a placed one, it can't take one back
	if (column != "" && !slices.Contains(card.columns, column)) || (column == "" && card.inTurns && card.column != "") {
		return nil, thunderdome.ErrPokerColumnInvalid
	}

	if column != card.column {
		if card.phase == thunderdome.PokerAffinityPhaseSorting && column != "" {
			if card.lastColumn != "" && column != card.lastColumn && userID != card.movedBy {
				card.contestMoves++
			}
			card.lastColumn = column
			card.movedBy = userID
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE thunderdome.poker_story
			SET affinity_column = NULLIF($2, ''), affinity_last_column = NULLIF($3, ''),
				affinity_moved_by = NULLIF($4, '')::uuid, affinity_contest_moves = $5, updated_date = NOW()
			WHERE id = $1 AND poker_id = $6;`,
			storyID, column, card.lastColumn, card.movedBy, card.contestMoves, pokerID,
		); err != nil {
			return nil, fmt.Errorf("move affinity card query error: %w", err)
		}
	}

	var turn *thunderdome.AffinityTurn
	if card.inTurns && column != card.column {
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.poker SET affinity_passed = '{}' WHERE id = $1;`, pokerID); err != nil {
			return nil, fmt.Errorf("move affinity card passes query error: %w", err)
		}
		if turn, err = syncAffinityTurn(ctx, tx, pokerID, true); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("move affinity card commit error: %w", err)
	}

	moved := &thunderdome.AffinityCard{
		Turn:      turn,
		StoryID:   storyID,
		Column:    column,
		Contested: card.contestMoves >= thunderdome.PokerAffinityContestMoves,
	}
	if !card.hideIdentity {
		moved.MovedBy = userID
	}

	return moved, nil
}

// ConfirmAffinityEstimates points every story from its column, clearing the points of unsized and "?" stories, and
// returns the estimates to send on: all of them the first time, then those that changed
func (d *Service) ConfirmAffinityEstimates(ctx context.Context, pokerID string) ([]thunderdome.AffinityEstimate, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("confirm affinity estimates begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var first, voting bool
	err = tx.QueryRowContext(ctx, `
		SELECT affinity_confirmed_date IS NULL, active_story_id IS NOT NULL FROM thunderdome.poker
		WHERE id = $1 AND affinity_phase = $2 AND end_time IS NULL FOR NO KEY UPDATE;`,
		pokerID, thunderdome.PokerAffinityPhaseReview,
	).Scan(&first, &voting)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrPokerPhaseInvalid
	}
	if err != nil {
		return nil, fmt.Errorf("confirm affinity game query error: %w", err)
	}
	if voting {
		return nil, thunderdome.ErrPokerVoteOpen
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE thunderdome.poker
		SET affinity_phase = $2, affinity_confirmed_date = COALESCE(affinity_confirmed_date, NOW()),
			updated_date = NOW(), last_active = NOW()
		WHERE id = $1;`,
		pokerID, thunderdome.PokerAffinityPhaseConfirmed,
	); err != nil {
		return nil, fmt.Errorf("confirm affinity phase query error: %w", err)
	}

	rows, err := tx.QueryContext(ctx, `
		WITH sized AS (
			SELECT s.id, s.position, COALESCE(s.points, '') AS old_points,
				CASE WHEN s.affinity_column = ANY(p.point_values_allowed) AND NOT s.affinity_column = ANY($2)
					THEN s.affinity_column ELSE '' END AS points
			FROM thunderdome.poker_story s
			JOIN thunderdome.poker p ON p.id = s.poker_id
			WHERE s.poker_id = $1
		), pointed AS (
			UPDATE thunderdome.poker_story s
			SET points = sized.points, affinity_confirmed_column = s.affinity_column, updated_date = NOW()
			FROM sized WHERE s.id = sized.id
		)
		SELECT id, points FROM sized
		WHERE points <> '' AND ($3 OR points <> old_points)
		ORDER BY position;`,
		pokerID, thunderdome.NonEstimates, first,
	)
	if err != nil {
		return nil, fmt.Errorf("confirm affinity estimates query error: %w", err)
	}
	defer func() { _ = rows.Close() }()
	estimates := make([]thunderdome.AffinityEstimate, 0)
	for rows.Next() {
		var estimate thunderdome.AffinityEstimate
		if err := rows.Scan(&estimate.StoryID, &estimate.Points); err != nil {
			return nil, fmt.Errorf("confirm affinity estimates scan error: %w", err)
		}
		estimates = append(estimates, estimate)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("confirm affinity estimates rows error: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("confirm affinity estimates close error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirm affinity estimates commit error: %w", err)
	}

	return estimates, nil
}
