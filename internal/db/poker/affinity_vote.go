package poker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// StartAffinityVote opens a normal voting round on one card of a game in review, or another round on the card whose
// votes are showing. The board stays frozen until the card is put in a column. Points are left as they are.
func (d *Service) StartAffinityVote(ctx context.Context, pokerID string, storyID string) ([]*thunderdome.Story, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("start affinity vote begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := lockAffinityCard(ctx, tx, pokerID, "", storyID); err != nil {
		return nil, err
	}
	var free bool
	if err := tx.QueryRowContext(ctx, `
		SELECT p.active_story_id IS NULL OR (p.active_story_id = $2 AND p.voting_locked)
		FROM thunderdome.poker p WHERE p.id = $1;`, pokerID, storyID,
	).Scan(&free); err != nil {
		return nil, fmt.Errorf("start affinity vote query error: %w", err)
	}
	if !free {
		return nil, thunderdome.ErrPokerVoteOpen
	}

	for _, query := range []string{
		// keep the round being replaced, but only if anyone voted in it
		`INSERT INTO thunderdome.poker_story_round (story_id, round, votes, votestart_time, voteend_time)
		SELECT s.id, (SELECT COUNT(*) FROM thunderdome.poker_story_round r WHERE r.story_id = s.id) + 1,
			s.votes, s.votestart_time, s.voteend_time
		FROM thunderdome.poker_story s
		WHERE s.id = $2 AND s.poker_id = $1 AND jsonb_array_length(COALESCE(s.votes, '[]'::jsonb)) > 0;`,
		`UPDATE thunderdome.poker_story
		SET active = true, skipped = false, votes = '[]'::jsonb, votestart_time = NOW(), vote_time_extension_sec = 0,
			updated_date = NOW()
		WHERE poker_id = $1 AND id = $2;`,
		`UPDATE thunderdome.poker
		SET voting_locked = false, active_story_id = $2, updated_date = NOW(), last_active = NOW()
		WHERE id = $1;`,
	} {
		if _, err := tx.ExecContext(ctx, query, pokerID, storyID); err != nil {
			return nil, fmt.Errorf("start affinity vote update error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("start affinity vote commit error: %w", err)
	}

	return d.GetStories(pokerID, ""), nil
}

// MoveAffinityVoteCard puts the card whose votes have been revealed in a column, ending the vote
func (d *Service) MoveAffinityVoteCard(ctx context.Context, pokerID string, storyID string, column string) (*thunderdome.AffinityCard, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("move affinity vote card begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	card, err := lockAffinityCard(ctx, tx, pokerID, "", storyID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(card.columns, column) {
		return nil, thunderdome.ErrPokerColumnInvalid
	}

	var contested bool
	err = tx.QueryRowContext(ctx, `
		UPDATE thunderdome.poker_story s SET affinity_column = $3, updated_date = NOW()
		FROM thunderdome.poker p
		WHERE s.id = $2 AND s.poker_id = $1 AND p.id = s.poker_id AND p.active_story_id = s.id AND p.voting_locked
		RETURNING s.affinity_contest_moves >= $4;`,
		pokerID, storyID, column, thunderdome.PokerAffinityContestMoves,
	).Scan(&contested)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrPokerVoteOpen
	}
	if err != nil {
		return nil, fmt.Errorf("move affinity vote card query error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE thunderdome.poker SET active_story_id = NULL, updated_date = NOW(), last_active = NOW() WHERE id = $1;`,
		pokerID,
	); err != nil {
		return nil, fmt.Errorf("end affinity vote query error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("move affinity vote card commit error: %w", err)
	}

	return &thunderdome.AffinityCard{StoryID: storyID, Column: column, Contested: contested}, nil
}

// requireEndableVoting rejects ending voting that isn't open: in an affinity game only the vote on a card in review
// can be ended
func (d *Service) requireEndableVoting(pokerID string, storyID string) error {
	var affinity, voting bool
	err := d.DB.QueryRow(`
		SELECT affinity_phase IS NOT NULL,
			COALESCE(affinity_phase = $3 AND active_story_id::text = $2 AND NOT voting_locked AND end_time IS NULL, false)
		FROM thunderdome.poker WHERE id = $1;`,
		pokerID, storyID, thunderdome.PokerAffinityPhaseReview,
	).Scan(&affinity, &voting)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("poker voting lookup query error: %w", err)
	}
	if affinity {
		if !voting {
			return thunderdome.ErrPokerPhaseInvalid
		}

		return nil
	}
	_, err = d.requireLiveControls(pokerID)

	return err
}
