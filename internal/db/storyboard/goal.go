package storyboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

func nullableStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	stringValue := value.String

	return &stringValue
}

// CreateStoryboardGoal adds a new goal to a Storyboard
func (d *Service) CreateStoryboardGoal(storyboardID string, userID string, goalName string, defaultStoryColor *string, description string) (*thunderdome.StoryboardGoal, error) {
	var betweenAkey sql.NullString
	var logger = d.Logger.With(
		zap.String("user_id", userID),
		zap.String("storyboard_id", storyboardID),
		zap.String("goal_name", goalName),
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
         FROM thunderdome.storyboard_goal
         WHERE storyboard_id = $1) AS last_display_order;`,
		storyboardID,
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

	goal := thunderdome.StoryboardGoal{
		Name:              goalName,
		Description:       description,
		DefaultStoryColor: defaultStoryColor,
		Personas:          make([]*thunderdome.StoryboardPersona, 0),
		Columns:           make([]*thunderdome.StoryboardColumn, 0),
		Activities:        make([]*thunderdome.StoryboardActivity, 0),
		SortOrder:         displayOrder,
	}

	if err := tx.QueryRow(
		`INSERT INTO
        thunderdome.storyboard_goal
		(storyboard_id, name, display_order, default_story_color, description)
		VALUES ($1, $2, $3, $4, $5) RETURNING id;`,
		storyboardID, goalName, displayOrder, defaultStoryColor, description,
	).Scan(&goal.ID); err != nil {
		logger.Error("create storyboard goal error",
			zap.Error(err),
			zap.String("display_order", displayOrder),
		)
		return nil, err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return nil, fmt.Errorf("failed to update storyboard story display_order: %v", commitErr)
	}

	return &goal, nil
}

// ReviseGoalName updates the plan name by ID
// a nil description leaves the goal's description as it is
func (d *Service) ReviseGoalName(storyboardID string, userID string, goalID string, goalName string, defaultStoryColor *string, description *string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_goal
		SET name = $2,
			default_story_color = $3,
			description = COALESCE($5, description),
			updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $4;`,
		goalID,
		goalName,
		defaultStoryColor,
		storyboardID,
		description,
	); err != nil {
		d.Logger.Error("update storyboard goal error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// DeleteStoryboardGoal removes a goal from the current board by ID
func (d *Service) DeleteStoryboardGoal(storyboardID string, userID string, goalID string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_goal WHERE id = $1 AND storyboard_id = $2;`, goalID, storyboardID); err != nil {
		d.Logger.Error("storyboard goal delete error", zap.Error(err))
	}
	d.pruneActivities(context.Background(), storyboardID)

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// MoveStoryboardGoal repositions a goal within a storyboard, an empty placeBeforeID moves it to the end
func (d *Service) MoveStoryboardGoal(storyboardID string, userID string, goalID string, placeBeforeID string) error {
	var betweenAkey sql.NullString
	var betweenBkey sql.NullString
	var logger = d.Logger.With(
		zap.String("user_id", userID),
		zap.String("storyboard_id", storyboardID),
		zap.String("goal_id", goalID),
		zap.String("place_before_id", placeBeforeID),
	)

	tx, err := d.DB.BeginTx(context.Background(), nil)
	if err != nil {
		logger.Error("begin transaction error", zap.Error(err))
		return err
	}
	defer tx.Rollback()

	if placeBeforeID == "" {
		if err := tx.QueryRow(
			`SELECT MAX(display_order)
			FROM thunderdome.storyboard_goal
			WHERE storyboard_id = $1 AND id != $2;`,
			storyboardID, goalID,
		).Scan(&betweenAkey); err != nil {
			logger.Error("get display_order between query error", zap.Error(err))
			return err
		}
	} else {
		if err := tx.QueryRow(
			`WITH next_goal AS (
				SELECT display_order
				FROM thunderdome.storyboard_goal
				WHERE storyboard_id = $1 AND id = $2
			),
			preceding_goal AS (
				SELECT display_order
				FROM thunderdome.storyboard_goal
				WHERE storyboard_id = $1
				AND id != $3
				AND display_order < (SELECT display_order FROM next_goal)
				ORDER BY display_order DESC
				LIMIT 1
			)
			SELECT
				ng.display_order AS next_display_order,
				pg.display_order AS preceding_display_order
			FROM next_goal ng
			LEFT JOIN preceding_goal pg ON true;`,
			storyboardID, placeBeforeID, goalID,
		).Scan(&betweenBkey, &betweenAkey); err != nil {
			logger.Error("get display_order between query error", zap.Error(err))
			return err
		}
	}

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
		`UPDATE thunderdome.storyboard_goal SET display_order = $1, updated_date = NOW()
		WHERE id = $2 AND storyboard_id = $3;`,
		displayOrder, goalID, storyboardID,
	); err != nil {
		logger.Error("move storyboard goal error", zap.Error(err))
		return err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("move storyboard goal: unable to commit", zap.Error(commitErr))
		return fmt.Errorf("failed to update storyboard goal display_order: %v", commitErr)
	}

	return nil
}

// GetStoryboardGoals retrieves goals for given storyboard from db
func (d *Service) GetStoryboardGoals(storyboardID string) []*thunderdome.StoryboardGoal {
	var goals = make([]*thunderdome.StoryboardGoal, 0)

	goalRows, goalsErr := d.DB.Query(
		`SELECT
            sg.id,
            sg.display_order,
            sg.name,
			sg.description,
			sg.default_story_color,
            COALESCE(json_agg(to_jsonb(t) - 'goal_id' ORDER BY t.display_order) FILTER (WHERE t.id IS NOT NULL), '[]') AS columns,
            (SELECT COALESCE(json_agg(to_jsonb(sp)) FILTER (WHERE gp.goal_id IS NOT NULL), '[]') AS personas
            FROM thunderdome.storyboard_goal_persona gp
            LEFT JOIN thunderdome.storyboard_persona sp ON sp.id = gp.persona_id
            WHERE gp.goal_id = sg.id) as personas,
			(SELECT COALESCE(json_agg(json_build_object('id', a.id, 'name', a.name) ORDER BY a.first_column), '[]')
				FROM (SELECT sa.id, sa.name, min(ac.display_order) AS first_column
					FROM thunderdome.storyboard_activity sa
					JOIN thunderdome.storyboard_column ac ON ac.activity_id = sa.id
					WHERE ac.goal_id = sg.id GROUP BY sa.id) a) as activities
        FROM thunderdome.storyboard_goal sg
        LEFT JOIN (
            SELECT
                sc.*,
                COALESCE(
                    json_agg(stss ORDER BY stss.display_order) FILTER (WHERE stss.id IS NOT NULL), '[]'
                ) AS stories,
                (SELECT COALESCE(
                    json_agg(sp) FILTER (WHERE cp.column_id IS NOT NULL), '[]'
                ) AS personas
                FROM thunderdome.storyboard_column_persona cp
                LEFT JOIN thunderdome.storyboard_persona sp ON sp.id = cp.persona_id
                WHERE cp.column_id = sc.id) AS personas
            FROM thunderdome.storyboard_column sc
            LEFT JOIN (
                SELECT
                    ss.*,
                    COALESCE(
                        json_agg(
                            to_jsonb(stcm) || jsonb_build_object('reactions', COALESCE((
                                SELECT json_agg(scr ORDER BY scr.created_date)
                                FROM thunderdome.storyboard_story_comment_reaction scr
                                WHERE scr.comment_id = stcm.id
                            ), '[]'::json))
                            ORDER BY stcm.created_date
                        ) FILTER (WHERE stcm.id IS NOT NULL), '[]'
                    ) AS comments,
                    (SELECT COALESCE(json_agg(to_jsonb(sn) - 'storyboard_id' ORDER BY sn.created_date), '[]')
                        FROM thunderdome.storyboard_story_note sn WHERE sn.story_id = ss.id) AS notes,
                    (SELECT COALESCE(json_agg(stg.label_id ORDER BY stg.label_id), '[]')
                        FROM thunderdome.storyboard_story_label stg WHERE stg.story_id = ss.id) AS label_ids,
                    (SELECT COALESCE(json_agg(json_build_object('id', sc2.id, 'text', sc2.text, 'done', sc2.done)
                        ORDER BY sc2.created_date, sc2.id), '[]')
                        FROM thunderdome.storyboard_story_criterion sc2 WHERE sc2.story_id = ss.id) AS criteria,
                    (SELECT COALESCE(json_agg(sd.depends_on_id ORDER BY sd.depends_on_id), '[]')
                        FROM thunderdome.storyboard_story_dependency sd WHERE sd.story_id = ss.id) AS depends_on,
                    (SELECT count(*) FROM thunderdome.storyboard_story_attachment sa WHERE sa.story_id = ss.id) AS attachment_count,
                    (SELECT m.poker_id FROM thunderdome.poker_story_storyboard m
                        WHERE m.storyboard_story_id = ss.id ORDER BY m.created_date DESC LIMIT 1) AS poker_game_id
                FROM thunderdome.storyboard_story ss
                LEFT JOIN thunderdome.storyboard_story_comment stcm ON stcm.story_id = ss.id
                WHERE ss.archived_at IS NULL
                GROUP BY ss.id
            ) stss ON stss.column_id = sc.id
            GROUP BY sc.id
        ) t ON t.goal_id = sg.id
        WHERE sg.storyboard_id = $1
        GROUP BY sg.id, sg.display_order
        ORDER BY sg.display_order;`,
		storyboardID,
	)
	if goalsErr == nil {
		defer goalRows.Close()
		for goalRows.Next() {
			var columns string
			var personas string
			var activities string
			var defaultStoryColor sql.NullString
			var sg = &thunderdome.StoryboardGoal{
				ID:                "",
				Name:              "",
				DefaultStoryColor: nil,
				SortOrder:         "",
				Columns:           make([]*thunderdome.StoryboardColumn, 0),
			}
			if err := goalRows.Scan(&sg.ID, &sg.SortOrder, &sg.Name, &sg.Description, &defaultStoryColor, &columns, &personas, &activities); err != nil {
				d.Logger.Error("get_storyboard_goals query scan error", zap.Error(err))
			} else {
				sg.DefaultStoryColor = nullableStringPointer(defaultStoryColor)
				goalColumns := make([]*thunderdome.StoryboardColumn, 0)
				jsonErr := json.Unmarshal([]byte(columns), &goalColumns)
				if jsonErr != nil {
					d.Logger.Error("storyboard goals json error", zap.Error(jsonErr))
				}
				sg.Columns = goalColumns
				goalPersonas := make([]*thunderdome.StoryboardPersona, 0)
				pJsonErr := json.Unmarshal([]byte(personas), &goalPersonas)
				if jsonErr != nil {
					d.Logger.Error("storyboard goals json error", zap.Error(pJsonErr))
				}
				sg.Personas = goalPersonas
				if err := json.Unmarshal([]byte(activities), &sg.Activities); err != nil {
					d.Logger.Error("storyboard goals activities json error", zap.Error(err))
				}
				goals = append(goals, sg)
			}
		}
	}

	return goals
}
