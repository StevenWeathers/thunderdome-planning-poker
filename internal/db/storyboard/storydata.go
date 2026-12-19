package storyboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// isUUID reports whether the value could be an ID, which keeps what isn't from reaching the database as one
func isUUID(value string) bool {
	_, err := uuid.Parse(value)

	return err == nil
}

// lockStory locks a story of the storyboard for the rest of the transaction, which keeps what counts what a story
// has from being passed by changes made together
func lockStory(ctx context.Context, tx *sql.Tx, storyboardID string, storyID string) error {
	if !isUUID(storyID) {
		return thunderdome.ErrStoryboardStoryNotFound
	}
	var found string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.storyboard_story WHERE id = $1 AND storyboard_id = $2 FOR UPDATE`,
		storyID, storyboardID,
	).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrStoryboardStoryNotFound
	}
	if err != nil {
		return fmt.Errorf("lock storyboard story error: %w", err)
	}

	return nil
}

// inStoryTx runs a change to one story in a transaction, returning the storyboard's goals after it
func (d *Service) inStoryTx(ctx context.Context, storyboardID string, storyID string, change func(tx *sql.Tx) error,
) ([]*thunderdome.StoryboardGoal, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("change storyboard story begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockStory(ctx, tx, storyboardID, storyID); err != nil {
		return nil, err
	}
	if err := change(tx); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story SET updated_date = NOW() WHERE id = $1`, storyID,
	); err != nil {
		return nil, fmt.Errorf("change storyboard story error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("change storyboard story commit error: %w", err)
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// canBeAssigned reports whether a user is on the storyboard, or a member of the project it belongs to
func (d *Service) canBeAssigned(ctx context.Context, storyboardID string, userID string) (bool, error) {
	if !isUUID(userID) {
		return false, nil
	}
	var found bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT (EXISTS (SELECT 1 FROM thunderdome.storyboard_user WHERE storyboard_id = $1 AND user_id = $2)
		OR EXISTS (
			SELECT 1 FROM thunderdome.active_project_user pu
			WHERE pu.user_id = $2 AND pu.project_id = (
				SELECT min(project_id::text)::uuid FROM thunderdome.project_storyboard WHERE storyboard_id = $1
				HAVING count(*) = 1
			)
		)) AND NOT EXISTS (SELECT 1 FROM thunderdome.storyboard dr
			WHERE dr.id = $1 AND `+db.SessionDisabled("storyboard", "dr", "$2")+`)`,
		storyboardID, userID,
	).Scan(&found); err != nil {
		return false, fmt.Errorf("get storyboard assignee error: %w", err)
	}

	return found, nil
}

// ReviseStoryAssignee assigns the story to a user of the storyboard or of its project, or to no one with an empty ID
func (d *Service) ReviseStoryAssignee(ctx context.Context, storyboardID string, userID string, storyID string, assigneeID string,
) ([]*thunderdome.StoryboardGoal, error) {
	if assigneeID != "" {
		allowed, err := d.canBeAssigned(ctx, storyboardID, assigneeID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, thunderdome.ErrStoryboardAssigneeInvalid
		}
	}

	return d.inStoryTx(ctx, storyboardID, storyID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_story SET assignee_id = $3 WHERE id = $1 AND storyboard_id = $2`,
			storyID, storyboardID, nullIfEmpty(assigneeID),
		); err != nil {
			return fmt.Errorf("update storyboard story assignee error: %w", err)
		}

		return nil
	})
}

// ReviseStoryDueDate sets the date a story is due, or clears it with an empty date
func (d *Service) ReviseStoryDueDate(ctx context.Context, storyboardID string, userID string, storyID string, dueDate string,
) ([]*thunderdome.StoryboardGoal, error) {
	dueDate, err := thunderdome.NormalizeStoryboardDueDate(dueDate)
	if err != nil {
		return nil, err
	}

	return d.inStoryTx(ctx, storyboardID, storyID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard_story SET due_date = $3::date WHERE id = $1 AND storyboard_id = $2`,
			storyID, storyboardID, nullIfEmpty(dueDate),
		); err != nil {
			return fmt.Errorf("update storyboard story due date error: %w", err)
		}

		return nil
	})
}

// GetStoryboardProjectUsers gets the members of the project a storyboard belongs to, none unless it belongs to one
func (d *Service) GetStoryboardProjectUsers(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardUser, error) {
	users := make([]*thunderdome.StoryboardUser, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.avatar, ''), COALESCE(u.email, ''), COALESCE(u.picture, '')
		FROM thunderdome.active_project_user pu
		JOIN thunderdome.users u ON u.id = pu.user_id
		WHERE pu.project_id = (
			SELECT min(project_id::text)::uuid FROM thunderdome.project_storyboard WHERE storyboard_id = $1
			HAVING count(*) = 1
		)
		ORDER BY u.name, u.id`,
		storyboardID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard project users error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		user := &thunderdome.StoryboardUser{}
		var email string
		if err := rows.Scan(&user.ID, &user.Name, &user.Avatar, &email, &user.PictureURL); err != nil {
			return nil, fmt.Errorf("scan storyboard project user error: %w", err)
		}
		if email != "" {
			user.GravatarHash = db.CreateGravatarHash(email)
		} else {
			user.GravatarHash = db.CreateGravatarHash(user.ID)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard project users error: %w", err)
	}

	return users, nil
}

// GetStoryboardLabels gets the palette of a storyboard in the order its labels were made
func (d *Service) GetStoryboardLabels(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardLabel, error) {
	labels := make([]*thunderdome.StoryboardLabel, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, name, color FROM thunderdome.storyboard_label WHERE storyboard_id = $1 ORDER BY created_date, id`,
		storyboardID,
	)
	if err != nil {
		return nil, fmt.Errorf("get storyboard labels error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		label := &thunderdome.StoryboardLabel{}
		if err := rows.Scan(&label.ID, &label.Name, &label.Color); err != nil {
			return nil, fmt.Errorf("scan storyboard label error: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard labels error: %w", err)
	}

	return labels, nil
}

// labelFailure gives the domain error for one a label change got from the database
func labelFailure(err error, action string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrStoryboardLabelExists
	}

	return fmt.Errorf("%s storyboard label error: %w", action, err)
}

// CreateStoryboardLabel adds a label to the palette of a storyboard
func (d *Service) CreateStoryboardLabel(ctx context.Context, storyboardID string, userID string, name string, color string,
) ([]*thunderdome.StoryboardLabel, error) {
	name, color, err := thunderdome.NormalizeStoryboardLabel(name, color)
	if err != nil {
		return nil, err
	}

	// the count and the insert are one statement, so labels made together can't pass the limit
	result, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_label (storyboard_id, name, color)
		SELECT $1, $2, $3
		WHERE (SELECT count(*) FROM thunderdome.storyboard_label WHERE storyboard_id = $1) < $4`,
		storyboardID, name, color, thunderdome.StoryboardLabelMaxPerBoard,
	)
	if err != nil {
		return nil, labelFailure(err, "create")
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, thunderdome.ErrStoryboardLabelInvalid
	}

	return d.GetStoryboardLabels(ctx, storyboardID)
}

// ReviseStoryboardLabel renames or recolors a label of a storyboard
func (d *Service) ReviseStoryboardLabel(ctx context.Context, storyboardID string, userID string, labelID string, name string, color string,
) ([]*thunderdome.StoryboardLabel, error) {
	name, color, err := thunderdome.NormalizeStoryboardLabel(name, color)
	if err != nil {
		return nil, err
	}
	if !isUUID(labelID) {
		return nil, thunderdome.ErrStoryboardLabelNotFound
	}

	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_label SET name = $3, color = $4 WHERE id = $1 AND storyboard_id = $2`,
		labelID, storyboardID, name, color,
	)
	if err != nil {
		return nil, labelFailure(err, "revise")
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, thunderdome.ErrStoryboardLabelNotFound
	}

	return d.GetStoryboardLabels(ctx, storyboardID)
}

// DeleteStoryboardLabel removes a label from the palette and from the stories that were given it
func (d *Service) DeleteStoryboardLabel(ctx context.Context, storyboardID string, userID string, labelID string,
) ([]*thunderdome.StoryboardLabel, []*thunderdome.StoryboardGoal, error) {
	if !isUUID(labelID) {
		return nil, nil, thunderdome.ErrStoryboardLabelNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_label WHERE id = $1 AND storyboard_id = $2`, labelID, storyboardID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("delete storyboard label error: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, nil, thunderdome.ErrStoryboardLabelNotFound
	}

	labels, err := d.GetStoryboardLabels(ctx, storyboardID)
	if err != nil {
		return nil, nil, err
	}

	return labels, d.GetStoryboardGoals(storyboardID), nil
}

// ReviseStoryLabels gives a story exactly the labels, all of the storyboard's palette
func (d *Service) ReviseStoryLabels(ctx context.Context, storyboardID string, userID string, storyID string, labelIDs []string,
) ([]*thunderdome.StoryboardGoal, error) {
	unique := make([]string, 0, len(labelIDs))
	for _, id := range labelIDs {
		if !isUUID(id) {
			return nil, thunderdome.ErrStoryboardLabelNotFound
		}
		if !slices.Contains(unique, id) {
			unique = append(unique, id)
		}
	}
	if len(unique) > thunderdome.StoryboardStoryMaxLabels {
		return nil, thunderdome.ErrStoryboardLabelInvalid
	}

	return d.inStoryTx(ctx, storyboardID, storyID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.storyboard_story_label WHERE story_id = $1`, storyID,
		); err != nil {
			return fmt.Errorf("clear storyboard story labels error: %w", err)
		}
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_story_label (story_id, label_id)
			SELECT $1, id FROM thunderdome.storyboard_label WHERE storyboard_id = $2 AND id = ANY($3::uuid[])`,
			storyID, storyboardID, unique,
		)
		if err != nil {
			return fmt.Errorf("add storyboard story labels error: %w", err)
		}
		// a label that isn't in the palette, or was deleted meanwhile, is not given
		if rows, _ := result.RowsAffected(); int(rows) != len(unique) {
			return thunderdome.ErrStoryboardLabelNotFound
		}

		return nil
	})
}

// AddStoryNote notes a risk, question, dependency or assumption on a story
func (d *Service) AddStoryNote(ctx context.Context, storyboardID string, userID string, storyID string, kind string, text string,
) ([]*thunderdome.StoryboardGoal, error) {
	kind, text, err := thunderdome.NormalizeStoryboardNote(kind, text)
	if err != nil {
		return nil, err
	}

	return d.inStoryTx(ctx, storyboardID, storyID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*) FROM thunderdome.storyboard_story_note WHERE story_id = $1`, storyID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count storyboard story notes error: %w", err)
		}
		if count >= thunderdome.StoryboardStoryMaxNotes {
			return thunderdome.ErrStoryboardNoteInvalid
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_story_note (storyboard_id, story_id, kind, text, user_id)
			VALUES ($1, $2, $3, $4, $5::uuid)`,
			storyboardID, storyID, kind, text, userID,
		); err != nil {
			return fmt.Errorf("add storyboard story note error: %w", err)
		}

		return nil
	})
}

// DeleteStoryNote removes a note, which only who wrote it and the facilitators of the storyboard may do
func (d *Service) DeleteStoryNote(ctx context.Context, storyboardID string, userID string, noteID string,
) ([]*thunderdome.StoryboardGoal, error) {
	if !isUUID(noteID) {
		return nil, thunderdome.ErrStoryboardNoteNotFound
	}

	var author sql.NullString
	err := d.DB.QueryRowContext(ctx,
		`SELECT user_id FROM thunderdome.storyboard_story_note WHERE id = $1 AND storyboard_id = $2`, noteID, storyboardID,
	).Scan(&author)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrStoryboardNoteNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get storyboard story note error: %w", err)
	}
	if author.String != userID {
		var facilitator bool
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_facilitator WHERE storyboard_id = $1 AND user_id = $2)
			OR EXISTS (SELECT 1 FROM thunderdome.users WHERE id = $2 AND type = $3)`,
			storyboardID, userID, thunderdome.AdminUserType,
		).Scan(&facilitator); err != nil {
			return nil, fmt.Errorf("get storyboard facilitator error: %w", err)
		}
		if !facilitator {
			return nil, thunderdome.ErrStoryboardNoteForbidden
		}
	}

	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_story_note WHERE id = $1 AND storyboard_id = $2`, noteID, storyboardID,
	); err != nil {
		return nil, fmt.Errorf("delete storyboard story note error: %w", err)
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// AddStoryCriterion adds an acceptance criterion, not done yet, after the others of a story
func (d *Service) AddStoryCriterion(ctx context.Context, storyboardID string, userID string, storyID string, text string,
) ([]*thunderdome.StoryboardGoal, error) {
	text, err := thunderdome.NormalizeStoryboardCriterion(text)
	if err != nil {
		return nil, err
	}

	return d.inStoryTx(ctx, storyboardID, storyID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_story_criterion (storyboard_id, story_id, text)
			SELECT $1, $2, $3
			WHERE (SELECT count(*) FROM thunderdome.storyboard_story_criterion WHERE story_id = $2) < $4`,
			storyboardID, storyID, text, thunderdome.StoryboardStoryMaxCriteria,
		)
		if err != nil {
			return fmt.Errorf("add storyboard story criterion error: %w", err)
		}
		if rows, _ := result.RowsAffected(); rows == 0 {
			return thunderdome.ErrStoryboardCriterionInvalid
		}

		return nil
	})
}

// reviseCriterion changes the criterion of a storyboard, with the fields it is given
func (d *Service) reviseCriterion(ctx context.Context, storyboardID string, criterionID string, text *string, done *bool,
) ([]*thunderdome.StoryboardGoal, error) {
	if !isUUID(criterionID) {
		return nil, thunderdome.ErrStoryboardCriterionNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard_story_criterion SET text = COALESCE($3, text), done = COALESCE($4, done)
		WHERE id = $1 AND storyboard_id = $2`,
		criterionID, storyboardID, text, done,
	)
	if err != nil {
		return nil, fmt.Errorf("revise storyboard story criterion error: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, thunderdome.ErrStoryboardCriterionNotFound
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// ReviseStoryCriterionText rewrites an acceptance criterion
func (d *Service) ReviseStoryCriterionText(ctx context.Context, storyboardID string, userID string, criterionID string, text string,
) ([]*thunderdome.StoryboardGoal, error) {
	text, err := thunderdome.NormalizeStoryboardCriterion(text)
	if err != nil {
		return nil, err
	}

	return d.reviseCriterion(ctx, storyboardID, criterionID, &text, nil)
}

// ReviseStoryCriterionDone ticks an acceptance criterion off, or back on
func (d *Service) ReviseStoryCriterionDone(ctx context.Context, storyboardID string, userID string, criterionID string, done bool,
) ([]*thunderdome.StoryboardGoal, error) {
	return d.reviseCriterion(ctx, storyboardID, criterionID, nil, &done)
}

// DeleteStoryCriterion removes an acceptance criterion
func (d *Service) DeleteStoryCriterion(ctx context.Context, storyboardID string, userID string, criterionID string,
) ([]*thunderdome.StoryboardGoal, error) {
	if !isUUID(criterionID) {
		return nil, thunderdome.ErrStoryboardCriterionNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_story_criterion WHERE id = $1 AND storyboard_id = $2`, criterionID, storyboardID,
	)
	if err != nil {
		return nil, fmt.Errorf("delete storyboard story criterion error: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, thunderdome.ErrStoryboardCriterionNotFound
	}

	return d.GetStoryboardGoals(storyboardID), nil
}

// AddStoryDependency makes a story wait on another of the storyboard, unless that would make the two wait on each
// other, directly or through other stories
func (d *Service) AddStoryDependency(ctx context.Context, storyboardID string, userID string, storyID string, dependsOnID string,
) ([]*thunderdome.StoryboardGoal, error) {
	if !isUUID(dependsOnID) || storyID == dependsOnID {
		return nil, thunderdome.ErrStoryboardDependencyInvalid
	}

	return d.inStoryTx(ctx, storyboardID, storyID, func(tx *sql.Tx) error {
		var onBoard bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_story WHERE id = $1 AND storyboard_id = $2)`,
			dependsOnID, storyboardID,
		).Scan(&onBoard); err != nil {
			return fmt.Errorf("get storyboard dependency story error: %w", err)
		}
		if !onBoard {
			return thunderdome.ErrStoryboardDependencyInvalid
		}

		// the stories that dependsOn waits on, and the ones they wait on, which must not include this story
		var circular bool
		if err := tx.QueryRowContext(ctx,
			`WITH RECURSIVE chain(id) AS (
				SELECT depends_on_id FROM thunderdome.storyboard_story_dependency WHERE story_id = $1
				UNION
				SELECT d.depends_on_id FROM thunderdome.storyboard_story_dependency d JOIN chain c ON d.story_id = c.id
			)
			SELECT EXISTS (SELECT 1 FROM chain WHERE id = $2)`,
			dependsOnID, storyID,
		).Scan(&circular); err != nil {
			return fmt.Errorf("check storyboard dependency error: %w", err)
		}
		if circular {
			return thunderdome.ErrStoryboardDependencyInvalid
		}

		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*) FROM thunderdome.storyboard_story_dependency WHERE story_id = $1`, storyID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count storyboard dependencies error: %w", err)
		}
		if count >= thunderdome.StoryboardStoryMaxDependencies {
			return thunderdome.ErrStoryboardDependencyInvalid
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_story_dependency (storyboard_id, story_id, depends_on_id)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			storyboardID, storyID, dependsOnID,
		); err != nil {
			return fmt.Errorf("add storyboard dependency error: %w", err)
		}

		return nil
	})
}

// DeleteStoryDependency makes a story stop waiting on another
func (d *Service) DeleteStoryDependency(ctx context.Context, storyboardID string, userID string, storyID string, dependsOnID string,
) ([]*thunderdome.StoryboardGoal, error) {
	if !isUUID(storyID) || !isUUID(dependsOnID) {
		return nil, thunderdome.ErrStoryboardDependencyInvalid
	}
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_story_dependency
		WHERE story_id = $1 AND depends_on_id = $2 AND storyboard_id = $3`,
		storyID, dependsOnID, storyboardID,
	); err != nil {
		return nil, fmt.Errorf("delete storyboard dependency error: %w", err)
	}

	return d.GetStoryboardGoals(storyboardID), nil
}
