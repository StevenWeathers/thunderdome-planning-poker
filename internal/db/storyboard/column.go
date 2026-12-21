package storyboard

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// CreateStoryboardColumn adds a new column to a Storyboard
func (d *Service) CreateStoryboardColumn(storyboardID string, goalID string, userID string, columnName string, defaultStoryColor *string) (*thunderdome.StoryboardColumn, error) {
	var betweenAkey sql.NullString
	var logger = d.Logger.With(
		zap.String("user_id", userID),
		zap.String("storyboard_id", storyboardID),
		zap.String("goal_id", goalID),
	)

	tx, err := d.DB.BeginTx(context.Background(), nil)
	if err != nil {
		logger.Error("begin transaction error", zap.Error(err))
		return nil, err
	}
	defer tx.Rollback()

	if err := tx.QueryRow(
		`
		SELECT
    (SELECT MAX(display_order)
         FROM thunderdome.storyboard_column
         WHERE storyboard_id = $1 AND goal_id = $2) AS last_display_order;`,
		storyboardID, goalID,
	).Scan(&betweenAkey); err != nil {
		logger.Error("get display_order between query error",
			zap.Error(err),
		)
		return nil, err
	}

	displayOrder, err := fracdex.KeyBetween(betweenAkey.String, "")
	if err != nil {
		logger.Error("get display_order between error",
			zap.Error(err),
			zap.String("display_order_a", betweenAkey.String),
		)
		return nil, err
	}

	column := thunderdome.StoryboardColumn{
		Name:              columnName,
		DefaultStoryColor: defaultStoryColor,
		Personas:          make([]*thunderdome.StoryboardPersona, 0),
		Stories:           make([]*thunderdome.StoryboardStory, 0),
		SortOrder:         displayOrder,
	}

	if err := tx.QueryRow(
		`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order, default_story_color)
		SELECT g.storyboard_id, g.id, $3::text, $4::text, $5::text
		FROM thunderdome.storyboard_goal g
		WHERE g.storyboard_id = $1 AND g.id = $2
		RETURNING id;`,
		storyboardID, goalID, columnName, displayOrder, defaultStoryColor,
	).Scan(&column.ID); err != nil {
		logger.Error("CreateStoryboardColumn error",
			zap.Error(err),
			zap.String("display_order", displayOrder),
		)
		return nil, err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return nil, fmt.Errorf("failed to update storyboard story display_order: %v", commitErr)
	}

	return &column, nil
}

// ReviseStoryboardColumn revises a storyboard column
func (d *Service) ReviseStoryboardColumn(storyboardID string, userID string, columnID string, columnName string, defaultStoryColor *string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_column
		SET name = $2,
			default_story_color = $3,
			updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $4;`,
		columnID,
		columnName,
		defaultStoryColor,
		storyboardID,
	); err != nil {
		d.Logger.Error("revise storyboard column error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// DeleteStoryboardColumn removes a column from the current board by ID
func (d *Service) DeleteStoryboardColumn(storyboardID string, userID string, columnID string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_column WHERE id = $1 AND storyboard_id = $2;`, columnID, storyboardID); err != nil {
		d.Logger.Error("delete storyboard column error", zap.Error(err))
	}
	d.pruneActivities(context.Background(), storyboardID)

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// DeleteStoryboardColumns removes multiple columns, and their stories, from the current board by ID
func (d *Service) DeleteStoryboardColumns(storyboardID string, userID string, columnIDs []string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_column WHERE storyboard_id = $1 AND id = ANY($2);`,
		storyboardID, columnIDs,
	); err != nil {
		d.Logger.Error("storyboard columns delete error", zap.Error(err),
			zap.String("user_id", userID),
			zap.String("storyboard_id", storyboardID),
		)
		return nil, fmt.Errorf("failed to delete storyboard columns: %v", err)
	}
	d.pruneActivities(context.Background(), storyboardID)

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ColumnPersonaAdd adds a persona column to a Storyboard column
func (d *Service) ColumnPersonaAdd(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`INSERT INTO thunderdome.storyboard_column_persona (column_id, persona_id, created_date)
		SELECT c.id, p.id, NOW()
		FROM thunderdome.storyboard_column c, thunderdome.storyboard_persona p
		WHERE c.storyboard_id = $1 AND p.storyboard_id = $1 AND c.id = $2 AND p.id = $3;`,
		storyboardID, columnID, personaID,
	); err != nil {
		d.Logger.Error("ColumnPersonaAdd error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ColumnPersonaRemove removes a persona column from a Storyboard column
func (d *Service) ColumnPersonaRemove(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_column_persona cp
		USING thunderdome.storyboard_column c
		WHERE c.id = cp.column_id AND c.storyboard_id = $1 AND cp.column_id = $2 AND cp.persona_id = $3;`,
		storyboardID, columnID, personaID,
	); err != nil {
		d.Logger.Error("ColumnPersonaRemove error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// MoveStoryboardColumn repositions a column within a goal
func (d *Service) MoveStoryboardColumn(storyboardID string, userID string, columnID string, goalID string, placeBeforeID string) error {
	var betweenAkey sql.NullString
	var betweenBkey sql.NullString
	var logger = d.Logger.With(
		zap.String("user_id", userID),
		zap.String("storyboard_id", storyboardID),
		zap.String("goal_id", goalID),
		zap.String("column_id", columnID),
		zap.String("place_before_id", placeBeforeID),
	)

	tx, err := d.DB.BeginTx(context.Background(), nil)
	if err != nil {
		logger.Error("begin transaction error", zap.Error(err))
		return err
	}
	defer tx.Rollback()

	if err := lockStoryboard(context.Background(), tx, storyboardID); err != nil {
		return err
	}

	if placeBeforeID == "" {
		if err := tx.QueryRow(
			`
		SELECT
        (SELECT MAX(display_order)
         FROM thunderdome.storyboard_column
         WHERE storyboard_id = $1 AND goal_id = $2 AND id != $3)
          AS last_display_order;`,
			storyboardID, goalID, columnID,
		).Scan(&betweenAkey); err != nil {
			logger.Error("get display_order between query error",
				zap.Error(err),
			)
			return err
		}
	} else {
		if err := tx.QueryRow(
			`
		WITH current_column AS (
			SELECT id, goal_id, display_order
			FROM thunderdome.storyboard_column
			WHERE id = $3 AND goal_id = $2 AND storyboard_id = $1
		),
		preceding_column AS (
			SELECT id, display_order
			FROM thunderdome.storyboard_column
			WHERE goal_id = (SELECT goal_id FROM current_column)
			AND id != $4
			AND display_order < (SELECT display_order FROM current_column)
			ORDER BY display_order DESC
			LIMIT 1
		)
		SELECT
			cc.display_order AS current_display_order,
			pc.display_order AS preceding_display_order
		FROM current_column cc
		LEFT JOIN preceding_column pc ON true;
		`,
			storyboardID, goalID, placeBeforeID, columnID,
		).Scan(&betweenBkey, &betweenAkey); err != nil {
			logger.Error("get display_order between query error",
				zap.Error(err),
			)
			return err
		}
	}

	// both keys are empty when the target goal has no other columns, which yields the first key
	displayOrder, err := fracdex.KeyBetween(betweenAkey.String, betweenBkey.String)
	if err != nil {
		logger.Error("get display_order between error",
			zap.Error(err),
			zap.String("display_order_a", betweenAkey.String),
			zap.String("display_order_b", betweenBkey.String),
		)
		return err
	}

	if _, err := tx.Exec(
		`UPDATE thunderdome.storyboard_column SET display_order = $1, goal_id = $2, updated_date = NOW()
		WHERE id = $3 AND storyboard_id = $4 AND EXISTS (
			SELECT 1 FROM thunderdome.storyboard_goal g WHERE g.id = $2 AND g.storyboard_id = $4
		);`,
		displayOrder, goalID, columnID, storyboardID,
	); err != nil {
		logger.Error("move storyboard column error", zap.Error(err))
		return err
	}

	// stories keep their own goal_id, which must follow the column or deleting the old goal deletes them
	if _, err := tx.Exec(
		`UPDATE thunderdome.storyboard_story s SET goal_id = c.goal_id, updated_date = NOW()
		FROM thunderdome.storyboard_column c
		WHERE s.column_id = c.id AND c.id = $1 AND c.storyboard_id = $2 AND s.goal_id IS DISTINCT FROM c.goal_id;`,
		columnID, storyboardID,
	); err != nil {
		logger.Error("move storyboard column stories error", zap.Error(err))
		return err
	}

	if err := settleMovedColumn(context.Background(), tx, storyboardID, columnID); err != nil {
		logger.Error("move storyboard column activity error", zap.Error(err))
		return err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return fmt.Errorf("failed to update storyboard column display_order: %v", commitErr)
	}

	return nil
}
