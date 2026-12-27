package sprintreview

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Action items made from feedback are retro actions without a retro, so that they are in the team's action item list.
// They can be made and changed after the review is completed.

// ActionRights is whether the user facilitates the review and whether they are a member of its team who may change it
func (s *Service) ActionRights(ctx context.Context, reviewID string, userID string) (bool, bool, error) {
	var facilitator, member bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.sprint_review_facilitator f
				WHERE f.sprint_review_id = r.id AND f.user_id = $2)
			AND NOT `+db.SessionDisabled("sprint_review", "r", "$2::uuid")+`,
			EXISTS (SELECT 1 FROM thunderdome.active_team_user tu
				WHERE tu.team_id = r.team_id AND tu.user_id = $2 AND tu.role <> 'VIEWER')
		FROM thunderdome.sprint_review r WHERE r.id = $1`,
		reviewID, userID,
	).Scan(&facilitator, &member)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, thunderdome.ErrSprintReviewNotFound
	}
	if err != nil {
		return false, false, fmt.Errorf("sprint review action rights error: %w", err)
	}

	return facilitator, member, nil
}

// assigneeAddSQL gives an action to a user who could take part in the review: $1 is the action, $2 the user and $3 the
// review
var assigneeAddSQL = `INSERT INTO thunderdome.retro_action_assignee (action_id, user_id)
	SELECT a.id, $2::uuid FROM thunderdome.retro_action a
	JOIN thunderdome.sprint_review r ON r.id = a.sprint_review_id
	WHERE a.id = $1 AND a.sprint_review_id = $3 AND (
		r.owner_id = $2::uuid
		OR EXISTS (SELECT 1 FROM thunderdome.sprint_review_user ru
			WHERE ru.sprint_review_id = r.id AND ru.user_id = $2::uuid)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = r.team_id AND tu.user_id = $2::uuid)
	) AND NOT ` + db.SessionDisabled("sprint_review", "r", "$2::uuid") + `
	ON CONFLICT DO NOTHING`

func parseAction(content string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" || len([]rune(content)) > thunderdome.SprintReviewFeedbackMaxLength {
		return "", thunderdome.ErrSprintReviewActionInvalid
	}

	return content, nil
}

// CreateAction makes an action item from feedback, optionally due on a date (YYYY-MM-DD) and given to assignees, who
// are skipped unless they could take part in the review
func (s *Service) CreateAction(ctx context.Context, reviewID string, feedbackID string, content string,
	dueDate string, assigneeIDs []string,
) error {
	content, err := parseAction(content)
	if err != nil {
		return err
	}
	dueDate, err = thunderdome.ParseRetroActionDueDate(dueDate)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create sprint review action: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var actionID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.retro_action (sprint_review_id, sprint_review_feedback_id, content, due_date)
		SELECT f.sprint_review_id, f.id, $3, NULLIF($4::text, '')::date FROM thunderdome.sprint_review_feedback f
		WHERE f.sprint_review_id = $1 AND f.id = $2
		RETURNING id`, reviewID, feedbackID, content, dueDate,
	).Scan(&actionID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrSprintReviewFeedbackInvalid
	}
	if err != nil {
		return fmt.Errorf("create sprint review action error: %w", err)
	}
	for _, assigneeID := range assigneeIDs {
		if _, err := uuid.Parse(assigneeID); err != nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, assigneeAddSQL, actionID, assigneeID, reviewID); err != nil {
			return fmt.Errorf("create sprint review action assignee error: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create sprint review action: %w", err)
	}

	return nil
}

// UpdateAction changes an action item's content, status and, when dueDate is given, its due date (empty clears it)
func (s *Service) UpdateAction(ctx context.Context, reviewID string, actionID string, content string, completed bool,
	dueDate *string,
) error {
	content, err := parseAction(content)
	if err != nil {
		return err
	}
	setDueDate := dueDate != nil
	due := ""
	if setDueDate {
		if due, err = thunderdome.ParseRetroActionDueDate(*dueDate); err != nil {
			return err
		}
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.retro_action SET content = $3, completed = $4, updated_date = NOW(),
		due_date = CASE WHEN $5::boolean THEN NULLIF($6::text, '')::date ELSE due_date END
		WHERE sprint_review_id = $1 AND id = $2`, reviewID, actionID, content, completed, setDueDate, due)

	return requireRow(result, err, "update action", thunderdome.ErrSprintReviewActionInvalid)
}

// DeleteAction removes an action item
func (s *Service) DeleteAction(ctx context.Context, reviewID string, actionID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.retro_action WHERE sprint_review_id = $1 AND id = $2`, reviewID, actionID)

	return requireRow(result, err, "delete action", thunderdome.ErrSprintReviewActionInvalid)
}

// AddActionAssignee gives an action item to someone who could take part in the review
func (s *Service) AddActionAssignee(ctx context.Context, reviewID string, actionID string, userID string) error {
	result, err := s.DB.ExecContext(ctx, assigneeAddSQL, actionID, userID, reviewID)

	return requireRow(result, err, "add action assignee", thunderdome.ErrSprintReviewActionInvalid)
}

// RemoveActionAssignee takes an action item from someone
func (s *Service) RemoveActionAssignee(ctx context.Context, reviewID string, actionID string, userID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.retro_action_assignee t USING thunderdome.retro_action a
		WHERE t.action_id = a.id AND a.sprint_review_id = $1 AND a.id = $2 AND t.user_id = $3`,
		reviewID, actionID, userID)

	return requireRow(result, err, "remove action assignee", thunderdome.ErrSprintReviewActionInvalid)
}

// actions are the action items made from a review's feedback
func (s *Service) actions(ctx context.Context, reviewID string) ([]*thunderdome.RetroAction, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT a.id, a.content, a.completed, COALESCE(to_char(a.due_date, 'YYYY-MM-DD'), ''),
			COALESCE(a.sprint_review_feedback_id::text, ''),
			COALESCE(json_agg(json_build_object('id', u.id, 'name', u.name, 'avatar', u.avatar,
				'email', COALESCE(u.email, '')) ORDER BY u.name) FILTER (WHERE u.id IS NOT NULL), '[]')
		FROM thunderdome.retro_action a
		LEFT JOIN thunderdome.retro_action_assignee t ON t.action_id = a.id
		LEFT JOIN thunderdome.users u ON u.id = t.user_id
		WHERE a.sprint_review_id = $1
		GROUP BY a.id
		ORDER BY a.created_date, a.id`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review actions error: %w", err)
	}
	defer rows.Close()

	actions := make([]*thunderdome.RetroAction, 0)
	for rows.Next() {
		a := &thunderdome.RetroAction{
			SprintReviewID: reviewID, Comments: make([]*thunderdome.RetroActionComment, 0),
		}
		var assignees string
		if err := rows.Scan(&a.ID, &a.Content, &a.Completed, &a.DueDate, &a.FeedbackID, &assignees); err != nil {
			return nil, fmt.Errorf("scan sprint review action error: %w", err)
		}
		if err := json.Unmarshal([]byte(assignees), &a.Assignees); err != nil {
			return nil, fmt.Errorf("sprint review action assignees error: %w", err)
		}
		for _, u := range a.Assignees {
			// the address only makes the avatar, and isn't given to those in the review
			if u.Email != "" {
				u.GravatarHash = db.CreateGravatarHash(u.Email)
				u.Email = ""
			} else {
				u.GravatarHash = db.CreateGravatarHash(u.ID)
			}
		}
		actions = append(actions, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review actions error: %w", err)
	}

	return actions, nil
}
