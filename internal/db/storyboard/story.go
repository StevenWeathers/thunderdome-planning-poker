package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// CreateStoryboardStory adds a new story to a Storyboard
func (d *Service) CreateStoryboardStory(storyboardID string, goalID string, columnID string, userID string, storyColor *string) (*thunderdome.StoryboardStory, error) {
	var betweenAkey sql.NullString
	var logger = d.Logger.With(
		zap.String("user_id", userID),
		zap.String("storyboard_id", storyboardID),
		zap.String("column_id", columnID),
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
         FROM thunderdome.storyboard_story
         WHERE column_id = $1 AND goal_id = $2 AND storyboard_id = $3) AS last_display_order;`,
		columnID, goalID, storyboardID,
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

	story := thunderdome.StoryboardStory{
		Status:    thunderdome.StoryboardStoryStatusToDo,
		Comments:  make([]*thunderdome.StoryComment, 0),
		Notes:     make([]*thunderdome.StoryboardStoryNote, 0),
		SortOrder: displayOrder,
	}

	if err := tx.QueryRow(
		`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order, color, hidden, author_id)
		SELECT
			c.storyboard_id,
			c.goal_id,
			c.id,
			$4::text,
			COALESCE(
				$5::text,
				c.default_story_color,
				(SELECT default_story_color FROM thunderdome.storyboard_goal WHERE id = c.goal_id),
				'gray'
			),
			COALESCE((SELECT w.brainstorm FROM thunderdome.storyboard_workshop w WHERE w.storyboard_id = c.storyboard_id), false),
			$6::uuid
		FROM thunderdome.storyboard_column c
		WHERE c.id = $3 AND c.goal_id = $2 AND c.storyboard_id = $1
		RETURNING id, color;`,
		storyboardID, goalID, columnID, displayOrder, storyColor, userID,
	).Scan(&story.ID, &story.Color); err != nil {
		logger.Error(
			"create story error",
			zap.Error(err),
			zap.String("display_order_a", betweenAkey.String),
		)
		return nil, err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return nil, fmt.Errorf("failed to update storyboard story display_order: %v", commitErr)
	}

	return &story, nil
}

// ReviseStoryName updates the story name by ID
func (d *Service) ReviseStoryName(storyboardID string, userID string, storyID string, storyName string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story SET name = $2, updated_date = NOW() WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		storyName,
		storyboardID,
	); err != nil {
		d.Logger.Error("CALL thunderdome.update_story_name error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryContent updates the story content by ID
func (d *Service) ReviseStoryContent(storyboardID string, userID string, storyID string, storyContent string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story SET content = $2, updated_date = NOW() WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		d.HTMLSanitizerPolicy.Sanitize(storyContent),
		storyboardID,
	); err != nil {
		d.Logger.Error("CALL thunderdome.update_story_content error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryColor updates the story color by ID
func (d *Service) ReviseStoryColor(storyboardID string, userID string, storyID string, storyColor string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story SET color = $2, updated_date = NOW() WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		storyColor,
		storyboardID,
	); err != nil {
		d.Logger.Error("CALL thunderdome.update_story_color error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryPoints updates the story points by ID
func (d *Service) ReviseStoryPoints(storyboardID string, userID string, storyID string, points string) ([]*thunderdome.StoryboardGoal, error) {
	points = strings.TrimSpace(points)
	if utf8.RuneCountInString(points) > thunderdome.StoryboardStoryPointsMaxLength {
		return nil, fmt.Errorf("story points must be %d characters or less", thunderdome.StoryboardStoryPointsMaxLength)
	}

	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story SET points = $2, updated_date = NOW() WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		points,
		storyboardID,
	); err != nil {
		d.Logger.Error("CALL thunderdome.update_story_points error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryClosed marks the story done or, when reopening a done story, to do
func (d *Service) ReviseStoryClosed(storyboardID string, userID string, storyID string, closed bool) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story
		SET status = CASE
			WHEN $2::boolean THEN 'done'
			WHEN status = 'done' THEN 'todo'
			ELSE status
		END,
		status_id = CASE
			WHEN $2::boolean AND status <> 'done' THEN NULL
			WHEN NOT $2::boolean AND status = 'done' THEN NULL
			ELSE status_id
		END, updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		closed,
		storyboardID,
	); err != nil {
		d.Logger.Error("update story closed error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryStatus updates the story to one of the default statuses by ID, which also sets whether the story is closed
func (d *Service) ReviseStoryStatus(storyboardID string, userID string, storyID string, status string) ([]*thunderdome.StoryboardGoal, error) {
	if !thunderdome.IsStoryboardStoryStatus(status) {
		return nil, thunderdome.ErrStoryboardStoryStatusInvalid
	}

	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story SET status = $2, status_id = NULL, updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		status,
		storyboardID,
	); err != nil {
		d.Logger.Error("update story status error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryLink updates the story link by ID
func (d *Service) ReviseStoryLink(storyboardID string, userID string, storyID string, link string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story SET link = $2, updated_date = NOW() WHERE id = $1 AND storyboard_id = $3;`,
		storyID,
		link,
		storyboardID,
	); err != nil {
		d.Logger.Error("CALL thunderdome.sb_story_link_edit error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// MoveStoryboardStory moves the story by ID to Goal/Column by ID
func (d *Service) MoveStoryboardStory(storyboardID string, userID string, storyID string, goalID string, columnID string, placeBefore string) ([]*thunderdome.StoryboardGoal, error) {
	var betweenAkey sql.NullString
	var betweenBkey sql.NullString
	var logger = d.Logger.With(
		zap.String("user_id", userID),
		zap.String("storyboard_id", storyboardID),
		zap.String("story_id", storyID),
		zap.String("place_before", placeBefore),
		zap.String("column_id", columnID),
		zap.String("goal_id", goalID),
	)

	tx, err := d.DB.BeginTx(context.Background(), nil)
	if err != nil {
		logger.Error("begin transaction error", zap.Error(err))
		return nil, err
	}
	defer tx.Rollback()

	if placeBefore == "" {
		if err := tx.QueryRow(
			`
		SELECT
        (SELECT MAX(display_order)
         FROM thunderdome.storyboard_story
         WHERE column_id = $1 AND goal_id = $2 AND storyboard_id = $3)
          AS last_display_order;`,
			columnID, goalID, storyboardID,
		).Scan(&betweenAkey); err != nil {
			logger.Error("get display_order between query error",
				zap.Error(err),
			)
			return nil, err
		}
	} else {
		if err := tx.QueryRow(
			`
		WITH current_story AS (
			SELECT id, column_id, display_order
			FROM thunderdome.storyboard_story
			WHERE id = $1 AND column_id = $2 AND goal_id = $3
		),
		preceding_story AS (
			SELECT id, display_order
			FROM thunderdome.storyboard_story
			WHERE column_id = (SELECT column_id FROM current_story)
			AND goal_id = (SELECT goal_id FROM current_story)
			AND display_order < (SELECT display_order FROM current_story)
			ORDER BY display_order DESC
			LIMIT 1
		)
		SELECT
			cs.display_order AS current_display_order,
			ps.display_order AS preceding_display_order
		FROM current_story cs
		LEFT JOIN preceding_story ps ON true;
		`,
			placeBefore, columnID, goalID,
		).Scan(&betweenBkey, &betweenAkey); err != nil {
			logger.Error("get display_order between query error",
				zap.Error(err),
			)
			return nil, err
		}
	}

	displayOrder, err := fracdex.KeyBetween(betweenAkey.String, betweenBkey.String)
	if err != nil {
		logger.Error("get display_order between error",
			zap.Error(err),
			zap.String("display_order_a", betweenAkey.String),
			zap.String("display_order_b", betweenBkey.String),
		)
		return nil, err
	}

	if _, err := tx.Exec(
		`UPDATE thunderdome.storyboard_story
		SET display_order = $1, column_id = $2, goal_id = $3, updated_date = NOW()
		WHERE id = $4 AND storyboard_id = $5 AND EXISTS (
			SELECT 1 FROM thunderdome.storyboard_column c
			WHERE c.id = $2 AND c.goal_id = $3 AND c.storyboard_id = $5
		);`,
		displayOrder, columnID, goalID, storyID, storyboardID,
	); err != nil {
		logger.Error(
			"update story display_order",
			zap.Error(err),
			zap.String("display_order_a", betweenAkey.String),
			zap.String("display_order_b", betweenBkey.String),
			zap.String("display_order", displayOrder),
		)
		return nil, err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return nil, fmt.Errorf("failed to update storyboard story display_order: %v", commitErr)
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// DeleteStoryboardStory removes a story from the current board by ID
func (d *Service) DeleteStoryboardStory(storyboardID string, userID string, storyID string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_story WHERE storyboard_id = $1 AND id = $2;`,
		storyboardID, storyID,
	); err != nil {
		d.Logger.Error("storyboard story delete error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// DeleteStoryboardStories removes multiple stories from the current board by ID
func (d *Service) DeleteStoryboardStories(storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_story WHERE storyboard_id = $1 AND id = ANY($2);`,
		storyboardID, storyIDs,
	); err != nil {
		d.Logger.Error("storyboard stories delete error", zap.Error(err),
			zap.String("user_id", userID),
			zap.String("storyboard_id", storyboardID),
		)
		return nil, fmt.Errorf("failed to delete storyboard stories: %v", err)
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// AddStoryComment adds a comment to a story
func (d *Service) AddStoryComment(storyboardID string, userID string, storyID string, comment string) ([]*thunderdome.StoryboardGoal, error) {
	if _, err := d.DB.Exec(
		`INSERT INTO thunderdome.storyboard_story_comment (storyboard_id, story_id, user_id, comment)
		SELECT s.storyboard_id, s.id, $3::uuid, $4::text
		FROM thunderdome.storyboard_story s
		WHERE s.storyboard_id = $1 AND s.id = $2;`,
		storyboardID,
		storyID,
		userID,
		comment,
	); err != nil {
		d.Logger.Error("CALL thunderdome.story_comment_add error", zap.Error(err))
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// canModerateStoryComment matches when user $3 wrote the comment (c), facilitates its storyboard (s) or admins its team
var canModerateStoryComment = `(c.user_id = $3
	OR EXISTS (SELECT 1 FROM thunderdome.storyboard_facilitator sf WHERE sf.storyboard_id = s.id AND sf.user_id = $3)
	OR ` + db.TeamAdminCondition("s.team_id", "$3") + `)`

// requireCommentChange fails when a comment write errored or the user may not change that comment
func requireCommentChange(result sql.Result, execErr error) error {
	if execErr != nil {
		return fmt.Errorf("storyboard story comment query error: %v", execErr)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("storyboard story comment rows affected error: %v", err)
	}
	if rows == 0 {
		return errors.New("COMMENT_CHANGE_NOT_ALLOWED")
	}

	return nil
}

// EditStoryComment edits a story comment
func (d *Service) EditStoryComment(storyboardID string, userID string, commentID string, comment string) ([]*thunderdome.StoryboardGoal, error) {
	result, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard_story_comment c SET comment = $4
		FROM thunderdome.storyboard s
		WHERE c.id = $1 AND c.storyboard_id = $2 AND s.id = c.storyboard_id AND `+canModerateStoryComment+`;`,
		commentID,
		storyboardID,
		userID,
		comment,
	)
	if err := requireCommentChange(result, err); err != nil {
		return nil, err
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// DeleteStoryComment deletes a story comment
func (d *Service) DeleteStoryComment(storyboardID string, userID string, commentID string) ([]*thunderdome.StoryboardGoal, error) {
	result, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard_story_comment c
		USING thunderdome.storyboard s
		WHERE c.id = $1 AND c.storyboard_id = $2 AND s.id = c.storyboard_id AND `+canModerateStoryComment+`;`,
		commentID,
		storyboardID,
		userID,
	)
	if err := requireCommentChange(result, err); err != nil {
		return nil, err
	}

	goals := d.GetStoryboardGoals(storyboardID)

	return goals, nil
}

// ReviseStoryProjectStatus gives the story a status of the project its storyboard belongs to, keeping the category of
// the status as the story's status
func (d *Service) ReviseStoryProjectStatus(ctx context.Context, storyboardID string, userID string, storyID string, statusID string) ([]*thunderdome.StoryboardGoal, error) {
	projectID, err := d.linkedProjectID(ctx, storyboardID)
	if err != nil {
		return nil, err
	}
	if projectID == "" || d.ProjectLookups == nil {
		return nil, thunderdome.ErrStoryboardStoryStatusInvalid
	}

	lookups, err := d.ProjectLookups.GetProjectItemLookups(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("get storyboard project statuses error: %w", err)
	}
	var category string
	for _, entry := range lookups.Statuses {
		if entry.ID == statusID && !entry.Hidden {
			category = entry.Category
			break
		}
	}
	if !thunderdome.IsStoryboardStoryStatus(category) {
		return nil, thunderdome.ErrStoryboardStoryStatusInvalid
	}

	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET status = $2, status_id = $3, updated_date = NOW()
		WHERE id = $1 AND storyboard_id = $4;`,
		storyID, category, statusID, storyboardID,
	); err != nil {
		d.Logger.Error("update story project status error", zap.Error(err))
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// linkedProjectID gets the project a storyboard belongs to, empty unless it belongs to exactly one
func (d *Service) linkedProjectID(ctx context.Context, storyboardID string) (string, error) {
	var projectID string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(
			(SELECT min(project_id::text) FROM thunderdome.project_storyboard WHERE storyboard_id = $1
			HAVING count(*) = 1), '')`, storyboardID,
	).Scan(&projectID); err != nil {
		return "", fmt.Errorf("get storyboard project error: %w", err)
	}

	return projectID, nil
}

// BulkReviseStories applies the color, status and release of the update to all of its stories in one transaction
func (d *Service) BulkReviseStories(ctx context.Context, storyboardID string, userID string, update thunderdome.StoryboardStoryBulkUpdate) ([]*thunderdome.StoryboardGoal, error) {
	if len(update.StoryIDs) == 0 || len(update.StoryIDs) > thunderdome.StoryboardStoryBulkMaxStories ||
		(update.Color == nil && update.Status == nil && update.ReleaseID == nil) {
		return nil, thunderdome.ErrStoryboardBulkUpdateInvalid
	}
	if update.Color != nil && (strings.TrimSpace(*update.Color) == "" || len(*update.Color) > 32) {
		return nil, thunderdome.ErrStoryboardBulkUpdateInvalid
	}
	if update.Status != nil && !thunderdome.IsStoryboardStoryStatus(*update.Status) {
		return nil, thunderdome.ErrStoryboardStoryStatusInvalid
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("bulk update storyboard stories begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if update.ReleaseID != nil && *update.ReleaseID != "" {
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_release WHERE id = $1 AND storyboard_id = $2);`,
			*update.ReleaseID, storyboardID,
		).Scan(&found); err != nil {
			return nil, fmt.Errorf("get storyboard release error: %w", err)
		}
		if !found {
			return nil, thunderdome.ErrStoryboardReleaseNotFound
		}
	}

	// each change applies only when given, a new status category drops the project status that no longer fits
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET
			color = COALESCE($3, color),
			status_id = CASE WHEN $4::text IS NOT NULL AND $4::text <> status THEN NULL ELSE status_id END,
			status = COALESCE($4, status),
			release_id = CASE WHEN $5::boolean THEN $6::uuid ELSE release_id END,
			updated_date = NOW()
		WHERE storyboard_id = $1 AND id = ANY($2);`,
		storyboardID, update.StoryIDs, update.Color, update.Status,
		update.ReleaseID != nil, nullIfEmpty(derefString(update.ReleaseID)),
	); err != nil {
		return nil, fmt.Errorf("bulk update storyboard stories error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("bulk update storyboard stories commit error: %w", err)
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
