package poker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CopyGame creates a game from an existing one for the user, who becomes its only player and facilitator. It takes the
// settings, with the voting mode back at its start and no join or facilitator code, and the stories: all of them, or
// only those without points. A story keeps its details, images and the work items it was made from, but none of its
// votes, points or timing. It stays in the team only when the user is a member of it.
func (d *Service) CopyGame(ctx context.Context, sourceID string, userID string, name string, allStories bool) (*thunderdome.Poker, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("copy game begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var newID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.poker
			(owner_id, name, estimation_scale_id, point_values_allowed, auto_finish_voting, point_average_rounding,
			 hide_voter_identity, team_id, voting_mode, async_phase, vote_time_limit_sec, vote_time_auto_end,
			 affinity_phase, affinity_style)
		SELECT $2, $3, p.estimation_scale_id, p.point_values_allowed, p.auto_finish_voting, p.point_average_rounding,
			p.hide_voter_identity,
			(SELECT tu.team_id FROM thunderdome.active_team_user tu WHERE tu.team_id = p.team_id AND tu.user_id = $2),
			p.voting_mode, CASE WHEN p.voting_mode = $4 THEN $5 END, p.vote_time_limit_sec, p.vote_time_auto_end,
			CASE WHEN p.voting_mode = $6 THEN $7 END, p.affinity_style
		FROM thunderdome.poker p WHERE p.id = $1
		RETURNING id`,
		sourceID, userID, name, thunderdome.PokerVotingModeAsync, thunderdome.PokerAsyncPhaseSetup,
		thunderdome.PokerVotingModeAffinity, thunderdome.PokerAffinityPhaseSetup,
	).Scan(&newID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("copy game find source error: %w", sql.ErrNoRows)
	}
	if err != nil {
		return nil, fmt.Errorf("copy game insert error: %w", err)
	}

	if _, err = tx.ExecContext(ctx,
		`INSERT INTO thunderdome.poker_facilitator (poker_id, user_id) VALUES ($1, $2)`, newID, userID,
	); err != nil {
		return nil, fmt.Errorf("copy game facilitator error: %w", err)
	}
	if _, err = tx.ExecContext(ctx,
		`INSERT INTO thunderdome.poker_user (poker_id, user_id) VALUES ($1, $2)`, newID, userID,
	); err != nil {
		return nil, fmt.Errorf("copy game user error: %w", err)
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM thunderdome.poker_story
		WHERE poker_id = $1 AND ($2 OR COALESCE(points, '') = '')
		ORDER BY position, created_date`,
		sourceID, allStories,
	)
	if err != nil {
		return nil, fmt.Errorf("copy game stories error: %w", err)
	}
	storyIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("copy game story scan error: %w", err)
		}
		storyIDs = append(storyIDs, id)
	}
	if err = rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("copy game stories error: %w", err)
	}
	_ = rows.Close()

	// one at a time to pair each story with its copy, which is where the images and items follow
	for position, storyID := range storyIDs {
		var newStoryID string
		if err = tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.poker_story
				(poker_id, name, type, reference_id, link, description, acceptance_criteria, priority, position)
			SELECT $2, name, type, reference_id, link, description, acceptance_criteria, priority, $3
			FROM thunderdome.poker_story WHERE id = $1
			RETURNING id`,
			storyID, newID, position,
		).Scan(&newStoryID); err != nil {
			return nil, fmt.Errorf("copy game story insert error: %w", err)
		}
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO thunderdome.poker_story_image (story_id, image_id)
			SELECT $2, image_id FROM thunderdome.poker_story_image WHERE story_id = $1`,
			storyID, newStoryID,
		); err != nil {
			return nil, fmt.Errorf("copy game story images error: %w", err)
		}
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO thunderdome.poker_story_item (story_id, item_id)
			SELECT $2, item_id FROM thunderdome.poker_story_item WHERE story_id = $1`,
			storyID, newStoryID,
		); err != nil {
			return nil, fmt.Errorf("copy game story items error: %w", err)
		}
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO thunderdome.session_attachment
				(poker_story_id, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at)
			SELECT $2, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at
			FROM thunderdome.session_attachment WHERE poker_story_id = $1`,
			storyID, newStoryID,
		); err != nil {
			return nil, fmt.Errorf("copy game story attachments error: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("copy game commit error: %w", err)
	}

	return d.GetGameByID(newID, userID)
}
