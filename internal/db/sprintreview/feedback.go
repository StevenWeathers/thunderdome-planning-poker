package sprintreview

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/comment"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// reviewModerator is true of the review's facilitators and the admins of its team, who may edit and delete anyone's
// feedback
var reviewModerator = `(
	EXISTS (SELECT 1 FROM thunderdome.sprint_review_facilitator fa WHERE fa.sprint_review_id = {scope} AND fa.user_id = {user})
	OR ` + db.TeamAdminCondition("(SELECT ms.team_id FROM thunderdome.sprint_review ms WHERE ms.id = {scope})", "{user}") + `)`

// thread is the thread of the feedback on an item, or on the review as a whole when itemID is empty. A completed
// review takes no changes.
func (s *Service) thread(itemID string) *comment.Thread {
	surface := comment.Surface{
		Comments:  "thunderdome.sprint_review_feedback",
		Reactions: "thunderdome.sprint_review_feedback_reaction",
		On:        "sprint_review_id",
		Targets:   "thunderdome.sprint_review",
		InScope:   "t.id = {scope} AND t.completed_at IS NULL",
		Replyable: "c.item_id IS NULL",
		Moderates: reviewModerator,
		Mentioned: thunderdome.NotificationTypeSprintReviewMentioned,
		Replied:   thunderdome.NotificationTypeSprintReviewReply,
		// each item keeps its own notice, and the link opens it
		Notice: func(_ context.Context, reviewID string, _ string) (notification.Notice, error) {
			opens := itemID
			if opens == "" {
				opens = "overall"
			}

			return notification.Notice{ReferenceID: reviewID, TargetID: itemID, Data: map[string]string{"itemId": opens}}, nil
		},
		Errors: map[error]error{
			comment.ErrInvalid:          thunderdome.ErrSprintReviewFeedbackInvalid,
			comment.ErrParentInvalid:    thunderdome.ErrSprintReviewFeedbackInvalid,
			comment.ErrTargetNotFound:   thunderdome.ErrSprintReviewFeedbackInvalid,
			comment.ErrNotFound:         thunderdome.ErrSprintReviewNotAllowed,
			comment.ErrNotModerator:     thunderdome.ErrSprintReviewNotAllowed,
			comment.ErrReactionNotFound: thunderdome.ErrSprintReviewNotAllowed,
		},
	}
	if itemID != "" {
		surface.On, surface.Targets = "item_id", "thunderdome.sprint_review_item"
		surface.Carry = []string{"sprint_review_id"}
		surface.InScope = `t.sprint_review_id = {scope} AND EXISTS (SELECT 1 FROM thunderdome.sprint_review sr
			WHERE sr.id = {scope} AND sr.completed_at IS NULL)`
		surface.Replyable = ""
	}

	return comment.New(s.DB, s.HTMLSanitizerPolicy, s.Logger, surface)
}

// open rejects changes to a review that isn't there or is completed
func (s *Service) open(ctx context.Context, reviewID string) error {
	var completed bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT completed_at IS NOT NULL FROM thunderdome.sprint_review WHERE id = $1`, reviewID,
	).Scan(&completed)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return thunderdome.ErrSprintReviewNotFound
	case err != nil:
		return fmt.Errorf("find sprint review error: %w", err)
	case completed:
		return thunderdome.ErrSprintReviewCompleted
	}

	return nil
}

// threadOf is the thread the feedback is in, for changing it
func (s *Service) threadOf(ctx context.Context, reviewID string, feedbackID string) (*comment.Thread, error) {
	if err := s.open(ctx, reviewID); err != nil {
		return nil, err
	}
	var itemID string
	if _, err := uuid.Parse(feedbackID); err == nil {
		err = s.DB.QueryRowContext(ctx,
			`SELECT COALESCE(item_id::text, '') FROM thunderdome.sprint_review_feedback
			WHERE sprint_review_id = $1 AND id = $2`, reviewID, feedbackID,
		).Scan(&itemID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("find sprint review feedback error: %w", err)
		}
	}

	// the item's thread keeps its notices, and finds only its own feedback
	return s.thread(itemID), nil
}

// AddFeedback keeps what someone said of an item, or of the whole review when itemID is empty, as a reply when it
// names the feedback it is to
func (s *Service) AddFeedback(ctx context.Context, reviewID string, itemID string, userID string, content string,
	parentID string,
) error {
	if err := s.open(ctx, reviewID); err != nil {
		return err
	}
	targetID := itemID
	if targetID == "" {
		targetID = reviewID
	}

	return s.thread(itemID).Add(ctx, reviewID, targetID, userID, content, parentID)
}

// EditFeedback changes feedback, for its author, a facilitator or a team admin
func (s *Service) EditFeedback(ctx context.Context, reviewID string, feedbackID string, userID string, content string,
) error {
	thread, err := s.threadOf(ctx, reviewID, feedbackID)
	if err != nil {
		return err
	}

	return thread.Edit(ctx, reviewID, userID, feedbackID, content)
}

// DeleteFeedback removes feedback and its replies, for its author, a facilitator or a team admin
func (s *Service) DeleteFeedback(ctx context.Context, reviewID string, feedbackID string, userID string) error {
	thread, err := s.threadOf(ctx, reviewID, feedbackID)
	if err != nil {
		return err
	}

	return thread.Delete(ctx, reviewID, userID, feedbackID)
}

// AddReaction keeps someone's reaction to feedback
func (s *Service) AddReaction(ctx context.Context, reviewID string, feedbackID string, userID string, reaction string,
) error {
	thread, err := s.threadOf(ctx, reviewID, feedbackID)
	if err != nil {
		return err
	}

	return thread.React(ctx, reviewID, userID, feedbackID, reaction)
}

// RemoveReaction takes back someone's own reaction
func (s *Service) RemoveReaction(ctx context.Context, reviewID string, reactionID string, userID string) error {
	if err := s.open(ctx, reviewID); err != nil {
		return err
	}

	return s.thread("").Unreact(ctx, reviewID, userID, reactionID)
}

// Mentionable gets the people who can be mentioned in a review's feedback: those who joined it, and, when it has no
// join code, the members of its team, as they can all open it
func (s *Service) Mentionable(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewMentionable, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.type <> 'GUEST' AND u.disabled IS NOT TRUE AND (
			EXISTS (SELECT 1 FROM thunderdome.sprint_review_user ru WHERE ru.sprint_review_id = $1 AND ru.user_id = u.id)
			OR EXISTS (SELECT 1 FROM thunderdome.sprint_review sr
				JOIN thunderdome.active_team_user tu ON tu.team_id = sr.team_id
				WHERE sr.id = $1 AND sr.join_code = '' AND tu.user_id = u.id))
		AND NOT EXISTS (SELECT 1 FROM thunderdome.sprint_review dr WHERE dr.id = $1 AND `+db.SessionDisabled("sprint_review", "dr", "u.id")+`)
		ORDER BY u.name, u.id LIMIT 500`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("get sprint review mentionable error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.SprintReviewMentionable, 0)
	for rows.Next() {
		person := &thunderdome.SprintReviewMentionable{}
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, fmt.Errorf("scan sprint review mentionable error: %w", err)
		}
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get sprint review mentionable error: %w", err)
	}

	return people, nil
}

func (s *Service) feedback(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewFeedback, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT f.id, COALESCE(f.item_id::text, ''), COALESCE(f.parent_id::text, ''), f.user_id, u.name, f.comment,
			f.created_date, f.updated_date
		FROM thunderdome.sprint_review_feedback f JOIN thunderdome.users u ON u.id = f.user_id
		WHERE f.sprint_review_id = $1 ORDER BY f.created_date, f.id`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review feedback error: %w", err)
	}
	defer rows.Close()

	feedback := make([]*thunderdome.SprintReviewFeedback, 0)
	byID := map[string]*thunderdome.SprintReviewFeedback{}
	for rows.Next() {
		f := &thunderdome.SprintReviewFeedback{Reactions: make([]*thunderdome.SprintReviewReaction, 0)}
		if err := rows.Scan(&f.ID, &f.ItemID, &f.ParentID, &f.UserID, &f.UserName, &f.Content, &f.CreatedDate,
			&f.UpdatedDate); err != nil {
			return nil, fmt.Errorf("scan sprint review feedback error: %w", err)
		}
		feedback = append(feedback, f)
		byID[f.ID] = f
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review feedback error: %w", err)
	}

	reactions, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.comment_id, r.user_id, r.reaction FROM thunderdome.sprint_review_feedback_reaction r
		JOIN thunderdome.sprint_review_feedback f ON f.id = r.comment_id
		WHERE f.sprint_review_id = $1 ORDER BY r.reaction, r.id`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review reactions error: %w", err)
	}
	defer reactions.Close()
	for reactions.Next() {
		r := &thunderdome.SprintReviewReaction{}
		var feedbackID string
		if err := reactions.Scan(&r.ID, &feedbackID, &r.UserID, &r.Reaction); err != nil {
			return nil, fmt.Errorf("scan sprint review reaction error: %w", err)
		}
		if f := byID[feedbackID]; f != nil {
			f.Reactions = append(f.Reactions, r)
		}
	}
	if err := reactions.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review reactions error: %w", err)
	}

	return feedback, nil
}
