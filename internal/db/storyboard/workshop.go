package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetStoryboardWorkshop reads the state of a storyboard's workshop as the viewer sees it, which is without the dots
// of anyone else, and without the counts until they are revealed. An empty viewer gets what everyone does.
func (d *Service) GetStoryboardWorkshop(ctx context.Context, storyboardID string, viewerID string) (*thunderdome.StoryboardWorkshop, error) {
	w := thunderdome.NewStoryboardWorkshop()

	var endsAt sql.NullTime
	err := d.DB.QueryRowContext(ctx,
		`SELECT timer_ends_at, timer_seconds, editing_paused, brainstorm, dot_state, dots_per_user
		FROM thunderdome.storyboard_workshop WHERE storyboard_id = $1`, storyboardID,
	).Scan(&endsAt, &w.TimerSeconds, &w.EditingPaused, &w.Brainstorm, &w.DotState, &w.DotsPerUser)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get storyboard workshop query error: %w", err)
	}
	if endsAt.Valid {
		t := endsAt.Time.UTC()
		w.TimerEndsAt = &t
	}

	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.storyboard_story WHERE storyboard_id = $1 AND hidden AND archived_at IS NULL`, storyboardID,
	).Scan(&w.HiddenCount); err != nil {
		return nil, fmt.Errorf("get storyboard workshop hidden count error: %w", err)
	}

	if viewerID != "" && isUUID(viewerID) && w.DotState != thunderdome.StoryboardDotStateOff {
		mine, err := d.storyDots(ctx, d.DB, storyboardID, viewerID)
		if err != nil {
			return nil, err
		}
		w.MyDots = mine
	}
	if w.DotState == thunderdome.StoryboardDotStateRevealed {
		counts, err := d.storyDots(ctx, d.DB, storyboardID, "")
		if err != nil {
			return nil, err
		}
		w.Counts = counts
	}

	return w, nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// storyDots counts the dots on each story, those of one user or, for an empty user, of everyone
func (d *Service) storyDots(ctx context.Context, q queryer, storyboardID string, userID string) (map[string]int, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT story_id, sum(dots)::int FROM thunderdome.storyboard_story_dot
		WHERE storyboard_id = $1 AND ($2 = '' OR user_id::text = $2) GROUP BY story_id`,
		storyboardID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard dots query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	dots := make(map[string]int)
	for rows.Next() {
		var storyID string
		var count int
		if err := rows.Scan(&storyID, &count); err != nil {
			return nil, fmt.Errorf("get storyboard dots scan error: %w", err)
		}
		dots[storyID] = count
	}

	return dots, rows.Err()
}

// ensureWorkshop gives the storyboard a workshop row if it has none, so it can be changed
func ensureWorkshop(ctx context.Context, tx *sql.Tx, storyboardID string) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_workshop (storyboard_id)
		SELECT id FROM thunderdome.storyboard WHERE id = $1
		ON CONFLICT (storyboard_id) DO NOTHING`, storyboardID,
	)
	if err != nil {
		return fmt.Errorf("ensure storyboard workshop error: %w", err)
	}

	return nil
}

// changeWorkshop runs a change of the workshop row in a transaction, with the row locked
func (d *Service) changeWorkshop(ctx context.Context, storyboardID string, change func(tx *sql.Tx) error) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("change storyboard workshop begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := ensureWorkshop(ctx, tx, storyboardID); err != nil {
		return err
	}
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT storyboard_id FROM thunderdome.storyboard_workshop WHERE storyboard_id = $1 FOR UPDATE`, storyboardID,
	).Scan(&locked); err != nil {
		return fmt.Errorf("lock storyboard workshop error: %w", err)
	}
	if err := change(tx); err != nil {
		return err
	}

	return tx.Commit()
}

func (d *Service) updateWorkshop(ctx context.Context, storyboardID string, set string, args ...any) error {
	return d.changeWorkshop(ctx, storyboardID, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			"UPDATE thunderdome.storyboard_workshop SET "+set+", updated_date = now() WHERE storyboard_id = $1",
			append([]any{storyboardID}, args...)...,
		)
		if err != nil {
			return fmt.Errorf("update storyboard workshop error: %w", err)
		}

		return nil
	})
}

// StartStoryboardTimer starts a countdown of the number of seconds, which replaces one that is running
func (d *Service) StartStoryboardTimer(ctx context.Context, storyboardID string, seconds int) error {
	if !thunderdome.ValidStoryboardTimerSeconds(seconds) {
		return thunderdome.ErrStoryboardTimerInvalid
	}

	return d.updateWorkshop(ctx, storyboardID, "timer_ends_at = $2, timer_seconds = $3",
		time.Now().UTC().Add(time.Duration(seconds)*time.Second), seconds)
}

// StopStoryboardTimer ends the countdown
func (d *Service) StopStoryboardTimer(ctx context.Context, storyboardID string) error {
	return d.updateWorkshop(ctx, storyboardID, "timer_ends_at = NULL, timer_seconds = 0")
}

// SetStoryboardEditingPaused pauses or resumes editing for everyone but the facilitators
func (d *Service) SetStoryboardEditingPaused(ctx context.Context, storyboardID string, paused bool) error {
	return d.updateWorkshop(ctx, storyboardID, "editing_paused = $2", paused)
}

// SetStoryboardBrainstorm turns on or off hiding the stories people add. Stories that are hidden stay so until
// they are revealed.
func (d *Service) SetStoryboardBrainstorm(ctx context.Context, storyboardID string, brainstorm bool) error {
	return d.updateWorkshop(ctx, storyboardID, "brainstorm = $2", brainstorm)
}

// RevealStoryboardStories shows every hidden story to everyone and returns the goals as they are then
func (d *Service) RevealStoryboardStories(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET hidden = false WHERE storyboard_id = $1 AND hidden`, storyboardID,
	); err != nil {
		return nil, fmt.Errorf("reveal storyboard stories error: %w", err)
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// StartStoryboardDotVoting opens a round of voting with the number of dots for each person, ending the one before
func (d *Service) StartStoryboardDotVoting(ctx context.Context, storyboardID string, dots int) error {
	if !thunderdome.ValidStoryboardDots(dots) {
		return thunderdome.ErrStoryboardDotsInvalid
	}

	return d.changeWorkshop(ctx, storyboardID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.storyboard_story_dot WHERE storyboard_id = $1`, storyboardID,
		); err != nil {
			return fmt.Errorf("clear storyboard dots error: %w", err)
		}
		_, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_workshop SET dot_state = 'voting', dots_per_user = $2, updated_date = now()
			WHERE storyboard_id = $1`, storyboardID, dots,
		)
		if err != nil {
			return fmt.Errorf("start storyboard dot voting error: %w", err)
		}

		return nil
	})
}

// RevealStoryboardDots shows everyone how many dots each story got, which closes the voting
func (d *Service) RevealStoryboardDots(ctx context.Context, storyboardID string) error {
	return d.changeWorkshop(ctx, storyboardID, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_workshop SET dot_state = 'revealed', updated_date = now()
			WHERE storyboard_id = $1 AND dot_state = 'voting'`, storyboardID,
		)
		if err != nil {
			return fmt.Errorf("reveal storyboard dots error: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return thunderdome.ErrStoryboardDotVotingClosed
		}

		return nil
	})
}

// EndStoryboardDotVoting clears the dots and turns dot voting off
func (d *Service) EndStoryboardDotVoting(ctx context.Context, storyboardID string) error {
	return d.changeWorkshop(ctx, storyboardID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.storyboard_story_dot WHERE storyboard_id = $1`, storyboardID,
		); err != nil {
			return fmt.Errorf("clear storyboard dots error: %w", err)
		}
		_, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_workshop SET dot_state = 'off', updated_date = now() WHERE storyboard_id = $1`,
			storyboardID,
		)
		if err != nil {
			return fmt.Errorf("end storyboard dot voting error: %w", err)
		}

		return nil
	})
}

// ChangeStoryboardDot puts a dot of the user on a story, or takes one back, and returns the dots the user has on
// each story. Nobody gets more dots than the round gives, or any on a story they can't see.
func (d *Service) ChangeStoryboardDot(ctx context.Context, storyboardID string, userID string, storyID string, add bool) (map[string]int, error) {
	if !isUUID(storyID) || !isUUID(userID) {
		return nil, thunderdome.ErrStoryboardStoryNotFound
	}
	var mine map[string]int

	err := d.changeWorkshop(ctx, storyboardID, func(tx *sql.Tx) error {
		var state string
		var perUser int
		if err := tx.QueryRowContext(ctx,
			`SELECT dot_state, dots_per_user FROM thunderdome.storyboard_workshop WHERE storyboard_id = $1`, storyboardID,
		).Scan(&state, &perUser); err != nil {
			return fmt.Errorf("get storyboard dot state error: %w", err)
		}
		if state != thunderdome.StoryboardDotStateVoting {
			return thunderdome.ErrStoryboardDotVotingClosed
		}

		var found string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM thunderdome.storyboard_story
			WHERE id = $1 AND storyboard_id = $2 AND (NOT hidden OR author_id = $3)`,
			storyID, storyboardID, userID,
		).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrStoryboardStoryNotFound
		}
		if err != nil {
			return fmt.Errorf("get storyboard dot story error: %w", err)
		}

		if add {
			var used int
			if err := tx.QueryRowContext(ctx,
				`SELECT COALESCE(sum(dots), 0)::int FROM thunderdome.storyboard_story_dot
				WHERE storyboard_id = $1 AND user_id = $2`, storyboardID, userID,
			).Scan(&used); err != nil {
				return fmt.Errorf("count storyboard dots error: %w", err)
			}
			if used >= perUser {
				return thunderdome.ErrStoryboardNoDotsLeft
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.storyboard_story_dot (storyboard_id, story_id, user_id, dots) VALUES ($1, $2, $3, 1)
				ON CONFLICT (story_id, user_id) DO UPDATE SET dots = storyboard_story_dot.dots + 1`,
				storyboardID, storyID, userID,
			); err != nil {
				return fmt.Errorf("add storyboard dot error: %w", err)
			}
		} else {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.storyboard_story_dot SET dots = dots - 1
				WHERE story_id = $1 AND user_id = $2`, storyID, userID,
			); err != nil {
				return fmt.Errorf("take back storyboard dot error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.storyboard_story_dot WHERE story_id = $1 AND user_id = $2 AND dots <= 0`,
				storyID, userID,
			); err != nil {
				return fmt.Errorf("clean storyboard dots error: %w", err)
			}
		}

		var qerr error
		mine, qerr = d.storyDots(ctx, tx, storyboardID, userID)

		return qerr
	})
	if err != nil {
		return nil, err
	}

	return mine, nil
}

// StoryHiddenFrom reports whether the story is hidden from the user, a story that isn't of the storyboard counts
// as hidden as well
func (d *Service) StoryHiddenFrom(ctx context.Context, storyboardID string, storyID string, userID string) (bool, error) {
	if !isUUID(storyID) {
		return true, nil
	}
	var hidden bool
	var author sql.NullString
	err := d.DB.QueryRowContext(ctx,
		`SELECT hidden, author_id::text FROM thunderdome.storyboard_story WHERE id = $1 AND storyboard_id = $2`,
		storyID, storyboardID,
	).Scan(&hidden, &author)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return true, fmt.Errorf("get storyboard story hidden error: %w", err)
	}

	return hidden && (!author.Valid || author.String != userID), nil
}
