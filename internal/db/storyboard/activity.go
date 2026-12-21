package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// journeyActivitiesStatement makes activities of what is left in the activity row of the journey of the storyboard $1:
// neighbouring columns of a goal with the same text share one. The migration that added activities does the same.
const journeyActivitiesStatement = `WITH ordered AS (
		SELECT c.id AS column_id, c.storyboard_id, c.goal_id, btrim(COALESCE(j.text, ''), E' \t\r\n') AS name,
			row_number() OVER (PARTITION BY c.goal_id ORDER BY c.display_order) AS position
		FROM thunderdome.storyboard_column c
		LEFT JOIN thunderdome.storyboard_journey_cell j ON j.column_id = c.id AND j.row_kind = 'activity'
		WHERE c.storyboard_id = $1
	),
	named AS (
		SELECT *, position - row_number() OVER (PARTITION BY goal_id, lower(name) ORDER BY position) AS run
		FROM ordered WHERE name <> ''
	),
	runs AS (
		SELECT gen_random_uuid() AS id, storyboard_id, (array_agg(name ORDER BY position))[1] AS name,
			array_agg(column_id) AS column_ids
		FROM named GROUP BY storyboard_id, goal_id, lower(name), run
	),
	added AS (
		INSERT INTO thunderdome.storyboard_activity (id, storyboard_id, name)
		SELECT id, storyboard_id, name FROM runs
	)
	UPDATE thunderdome.storyboard_column c SET activity_id = r.id FROM runs r WHERE c.id = ANY(r.column_ids)`

// placedColumn is a column of a goal as it is ordered and grouped
type placedColumn struct {
	id       string
	order    string
	activity string
}

// lockStoryboard has changes to where the columns of a storyboard are made one at a time, so that an activity's
// columns stay next to each other
func lockStoryboard(ctx context.Context, tx *sql.Tx, storyboardID string) error {
	if _, err := tx.ExecContext(ctx, `SELECT id FROM thunderdome.storyboard WHERE id = $1 FOR UPDATE`, storyboardID); err != nil {
		return fmt.Errorf("lock storyboard error: %w", err)
	}

	return nil
}

// goalColumns reads the columns of a goal in order
func goalColumns(ctx context.Context, tx *sql.Tx, goalID string) ([]placedColumn, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, display_order, COALESCE(activity_id::text, '') FROM thunderdome.storyboard_column
		WHERE goal_id = $1 ORDER BY display_order`, goalID)
	if err != nil {
		return nil, fmt.Errorf("get goal columns error: %w", err)
	}
	defer rows.Close()

	columns := make([]placedColumn, 0)
	for rows.Next() {
		var c placedColumn
		if err := rows.Scan(&c.id, &c.order, &c.activity); err != nil {
			return nil, fmt.Errorf("get goal columns scan error: %w", err)
		}
		columns = append(columns, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get goal columns rows error: %w", err)
	}

	return columns, nil
}

// columnPlace is the goal and activity of a column of the storyboard
func columnPlace(ctx context.Context, tx *sql.Tx, storyboardID string, columnID string) (goalID string, activityID string, err error) {
	if !isUUID(columnID) {
		return "", "", thunderdome.ErrStoryboardActivityNotFound
	}
	err = tx.QueryRowContext(ctx,
		`SELECT goal_id, COALESCE(activity_id::text, '') FROM thunderdome.storyboard_column
		WHERE id = $1 AND storyboard_id = $2`, columnID, storyboardID,
	).Scan(&goalID, &activityID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", thunderdome.ErrStoryboardActivityNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("get column goal error: %w", err)
	}

	return goalID, activityID, nil
}

// activityGoal is the goal whose columns an activity of the storyboard is over
func activityGoal(ctx context.Context, tx *sql.Tx, storyboardID string, activityID string) (string, error) {
	if !isUUID(activityID) {
		return "", thunderdome.ErrStoryboardActivityNotFound
	}
	var goalID string
	err := tx.QueryRowContext(ctx,
		`SELECT c.goal_id FROM thunderdome.storyboard_activity a
		JOIN thunderdome.storyboard_column c ON c.activity_id = a.id
		WHERE a.id = $1 AND a.storyboard_id = $2 LIMIT 1`, activityID, storyboardID,
	).Scan(&goalID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrStoryboardActivityNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get activity goal error: %w", err)
	}

	return goalID, nil
}

// placeColumns puts columns, in the order given, between two others of a goal. Their stories follow them.
func placeColumns(ctx context.Context, tx *sql.Tx, goalID string, ids []string, after string, before string) error {
	// out of the way first, as two columns of a goal can't have the same order while they are written
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_column SET display_order = 'z~' || id WHERE id = ANY($1::uuid[])`, ids,
	); err != nil {
		return fmt.Errorf("place columns error: %w", err)
	}
	for _, id := range ids {
		key, err := fracdex.KeyBetween(after, before)
		if err != nil {
			return fmt.Errorf("place columns order error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_column SET goal_id = $2, display_order = $3, updated_date = NOW() WHERE id = $1`,
			id, goalID, key,
		); err != nil {
			return fmt.Errorf("place column error: %w", err)
		}
		after = key
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET goal_id = $2, updated_date = NOW()
		WHERE column_id = ANY($1::uuid[]) AND goal_id IS DISTINCT FROM $2::uuid`, ids, goalID,
	); err != nil {
		return fmt.Errorf("place columns stories error: %w", err)
	}

	return nil
}

// orderAt is the order of the column at i, empty past either end
func orderAt(columns []placedColumn, i int) string {
	if i < 0 || i >= len(columns) {
		return ""
	}

	return columns[i].order
}

func writeColumnActivity(ctx context.Context, tx *sql.Tx, columnIDs []string, activityID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_column SET activity_id = $2::uuid, updated_date = NOW() WHERE id = ANY($1::uuid[])`,
		columnIDs, nullIfEmpty(activityID),
	); err != nil {
		return fmt.Errorf("set column activity error: %w", err)
	}

	return nil
}

// pruneEmptyActivities removes the activities of a storyboard that have no columns left
const pruneEmptyActivities = `DELETE FROM thunderdome.storyboard_activity a WHERE a.storyboard_id = $1
	AND NOT EXISTS (SELECT 1 FROM thunderdome.storyboard_column c WHERE c.activity_id = a.id)`

func insertActivity(ctx context.Context, tx *sql.Tx, storyboardID string, name string) (id string, err error) {
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_activity (storyboard_id, name) VALUES ($1, $2) RETURNING id`,
		storyboardID, name,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("create storyboard activity error: %w", err)
	}

	return id, nil
}

// pruneActivitiesTx removes empty activities as part of a change
func pruneActivitiesTx(ctx context.Context, tx *sql.Tx, storyboardID string) error {
	if _, err := tx.ExecContext(ctx, pruneEmptyActivities, storyboardID); err != nil {
		return fmt.Errorf("prune storyboard activities error: %w", err)
	}

	return nil
}

// pruneActivities removes empty activities after columns are deleted, which is done whether or not it works
func (d *Service) pruneActivities(ctx context.Context, storyboardID string) {
	if _, err := d.DB.ExecContext(ctx, pruneEmptyActivities, storyboardID); err != nil {
		d.Logger.Error("prune storyboard activities error", zap.Error(err), zap.String("storyboard_id", storyboardID))
	}
}

// settleMovedColumn says which activity a column that was just moved is in: the one it was put inside of, or else
// its own while it is still next to it or is all there is of it
func settleMovedColumn(ctx context.Context, tx *sql.Tx, storyboardID string, columnID string) error {
	goalID, own, err := columnPlace(ctx, tx, storyboardID, columnID)
	if errors.Is(err, thunderdome.ErrStoryboardActivityNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	columns, err := goalColumns(ctx, tx, goalID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(columns, func(c placedColumn) bool { return c.id == columnID })

	var previous, next string
	if i > 0 {
		previous = columns[i-1].activity
	}
	if i+1 < len(columns) {
		next = columns[i+1].activity
	}

	activity := ""
	switch {
	case previous != "" && previous == next:
		activity = previous
	case own != "" && (previous == own || next == own):
		activity = own
	case own != "":
		var others bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_column WHERE activity_id = $1 AND id != $2)`,
			own, columnID,
		).Scan(&others); err != nil {
			return fmt.Errorf("get activity columns error: %w", err)
		}
		if !others {
			activity = own
		}
	}

	if activity != own {
		if err := writeColumnActivity(ctx, tx, []string{columnID}, activity); err != nil {
			return err
		}
	}

	return pruneActivitiesTx(ctx, tx, storyboardID)
}

// setColumnActivity puts a column in an activity, or in none with an empty activityID, moving it as little as keeps
// the columns of each activity next to each other
func setColumnActivity(ctx context.Context, tx *sql.Tx, storyboardID string, columnID string, activityID string) error {
	goalID, own, err := columnPlace(ctx, tx, storyboardID, columnID)
	if err != nil {
		return err
	}

	targetGoal := goalID
	if activityID != "" {
		if targetGoal, err = activityGoal(ctx, tx, storyboardID, activityID); err != nil {
			return err
		}
	}
	if activityID == own {
		return nil
	}

	columns, err := goalColumns(ctx, tx, targetGoal)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(columns, func(c placedColumn) bool { return c.id == columnID })
	others := slices.DeleteFunc(slices.Clone(columns), func(c placedColumn) bool { return c.id == columnID })

	// where among the other columns it has to be, -1 while it can stay
	to := -1
	joined := activityID
	if joined == "" {
		joined = own
	}
	isMember := func(c placedColumn) bool { return c.activity == joined }
	first := slices.IndexFunc(others, isMember)
	last := first
	for last >= 0 && last+1 < len(others) && isMember(others[last+1]) {
		last++
	}
	switch {
	case activityID == "":
		// only a column from the middle of its activity has to move out of it
		if first >= 0 && at > first && at <= last {
			to = last + 1
		}
	case at >= 0 && at <= first:
		to = first
	default:
		to = last + 1
	}

	if to >= 0 && to != at {
		if err := placeColumns(ctx, tx, targetGoal, []string{columnID}, orderAt(others, to-1), orderAt(others, to)); err != nil {
			return err
		}
	}
	if err := writeColumnActivity(ctx, tx, []string{columnID}, activityID); err != nil {
		return err
	}

	return pruneActivitiesTx(ctx, tx, storyboardID)
}

// inStoryboardTx runs a change to the columns and activities of a storyboard on its own
func (d *Service) inStoryboardTx(ctx context.Context, storyboardID string, change func(tx *sql.Tx) error) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("storyboard activity begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockStoryboard(ctx, tx, storyboardID); err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("storyboard activity commit error: %w", err)
	}

	return nil
}

// CreateStoryboardActivity groups neighbouring columns of a goal that are in no activity under a new one
func (d *Service) CreateStoryboardActivity(ctx context.Context, storyboardID string, name string, columnIDs []string) (*thunderdome.StoryboardActivity, error) {
	name, err := thunderdome.NormalizeStoryboardActivityName(name)
	if err != nil {
		return nil, err
	}
	columnIDs = slices.Compact(slices.Sorted(slices.Values(columnIDs)))
	if len(columnIDs) == 0 {
		return nil, thunderdome.ErrStoryboardActivityInvalid
	}

	activity := &thunderdome.StoryboardActivity{Name: name}
	err = d.inStoryboardTx(ctx, storyboardID, func(tx *sql.Tx) error {
		goalID, _, err := columnPlace(ctx, tx, storyboardID, columnIDs[0])
		if err != nil {
			return err
		}
		columns, err := goalColumns(ctx, tx, goalID)
		if err != nil {
			return err
		}
		chosen := func(c placedColumn) bool { return slices.Contains(columnIDs, c.id) && c.activity == "" }
		first := slices.IndexFunc(columns, chosen)
		if first < 0 || first+len(columnIDs) > len(columns) {
			return thunderdome.ErrStoryboardActivityInvalid
		}
		for _, c := range columns[first : first+len(columnIDs)] {
			if !chosen(c) {
				return thunderdome.ErrStoryboardActivityInvalid
			}
		}

		if activity.ID, err = insertActivity(ctx, tx, storyboardID, name); err != nil {
			return err
		}

		return writeColumnActivity(ctx, tx, columnIDs, activity.ID)
	})
	if err != nil {
		return nil, err
	}

	return activity, nil
}

// ReviseStoryboardActivity renames an activity
func (d *Service) ReviseStoryboardActivity(ctx context.Context, storyboardID string, activityID string, name string) error {
	name, err := thunderdome.NormalizeStoryboardActivityName(name)
	if err != nil {
		return err
	}
	if !isUUID(activityID) {
		return thunderdome.ErrStoryboardActivityNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_activity SET name = $3, updated_date = NOW() WHERE id = $1 AND storyboard_id = $2`,
		activityID, storyboardID, name)

	return requireActivity(result, err, "update")
}

// DeleteStoryboardActivity removes an activity, its columns stay where they are
func (d *Service) DeleteStoryboardActivity(ctx context.Context, storyboardID string, activityID string) error {
	if !isUUID(activityID) {
		return thunderdome.ErrStoryboardActivityNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_activity WHERE id = $1 AND storyboard_id = $2`, activityID, storyboardID)

	return requireActivity(result, err, "delete")
}

func requireActivity(result sql.Result, execErr error, action string) error {
	if execErr != nil {
		return fmt.Errorf("%s storyboard activity error: %w", action, execErr)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s storyboard activity rows affected error: %w", action, err)
	}
	if rows == 0 {
		return thunderdome.ErrStoryboardActivityNotFound
	}

	return nil
}

// MoveStoryboardActivity moves an activity and its columns in front of a column of its goal, or to the end with an
// empty placeBeforeID. A column inside another activity stands for the start of that one.
func (d *Service) MoveStoryboardActivity(ctx context.Context, storyboardID string, activityID string, placeBeforeID string) error {
	return d.inStoryboardTx(ctx, storyboardID, func(tx *sql.Tx) error {
		goalID, err := activityGoal(ctx, tx, storyboardID, activityID)
		if err != nil {
			return err
		}
		columns, err := goalColumns(ctx, tx, goalID)
		if err != nil {
			return err
		}
		moved := make([]string, 0)
		others := make([]placedColumn, 0, len(columns))
		for _, c := range columns {
			if c.activity == activityID {
				moved = append(moved, c.id)
			} else {
				others = append(others, c)
			}
		}

		to := len(others)
		if placeBeforeID != "" {
			to = slices.IndexFunc(others, func(c placedColumn) bool { return c.id == placeBeforeID })
			if to < 0 {
				return thunderdome.ErrStoryboardActivityInvalid
			}
			for to > 0 && others[to].activity != "" && others[to-1].activity == others[to].activity {
				to--
			}
		}

		return placeColumns(ctx, tx, goalID, moved, orderAt(others, to-1), orderAt(others, to))
	})
}

// SetStoryboardColumnActivity puts a column in an activity, or takes it out of its activity with an empty activityID
func (d *Service) SetStoryboardColumnActivity(ctx context.Context, storyboardID string, columnID string, activityID string) error {
	return d.inStoryboardTx(ctx, storyboardID, func(tx *sql.Tx) error {
		return setColumnActivity(ctx, tx, storyboardID, columnID, activityID)
	})
}
