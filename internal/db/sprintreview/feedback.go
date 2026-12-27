package sprintreview

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AddFeedback keeps what someone said of an item, or of the whole review when itemID is empty
func (s *Service) AddFeedback(ctx context.Context, reviewID string, itemID string, userID string, content string) error {
	content, err := thunderdome.ParseSprintReviewFeedback(content)
	if err != nil {
		return err
	}

	return s.change(ctx, reviewID, "add feedback", func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.sprint_review_feedback (sprint_review_id, item_id, user_id, content)
			SELECT $1, NULLIF($2, '')::uuid, $3, $4
			WHERE $2 = '' OR EXISTS (SELECT 1 FROM thunderdome.sprint_review_item
				WHERE sprint_review_id = $1 AND id = NULLIF($2, '')::uuid)`,
			reviewID, itemID, userID, content)

		return requireRow(result, err, "add feedback", thunderdome.ErrSprintReviewFeedbackInvalid)
	})
}

// EditFeedback changes what its author said
func (s *Service) EditFeedback(ctx context.Context, reviewID string, feedbackID string, userID string, content string,
) error {
	content, err := thunderdome.ParseSprintReviewFeedback(content)
	if err != nil {
		return err
	}

	return s.change(ctx, reviewID, "edit feedback", func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review_feedback SET content = $4, updated_date = NOW()
			WHERE sprint_review_id = $1 AND id = $2 AND user_id = $3`,
			reviewID, feedbackID, userID, content)

		return requireRow(result, err, "edit feedback", thunderdome.ErrSprintReviewNotAllowed)
	})
}

// DeleteFeedback removes feedback, for its author or a facilitator
func (s *Service) DeleteFeedback(ctx context.Context, reviewID string, feedbackID string, userID string) error {
	return s.change(ctx, reviewID, "delete feedback", func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.sprint_review_feedback f
			WHERE f.sprint_review_id = $1 AND f.id = $2 AND (f.user_id = $3 OR EXISTS (
				SELECT 1 FROM thunderdome.sprint_review_facilitator fa
				WHERE fa.sprint_review_id = $1 AND fa.user_id = $3))`,
			reviewID, feedbackID, userID)

		return requireRow(result, err, "delete feedback", thunderdome.ErrSprintReviewNotAllowed)
	})
}

// AddReaction keeps someone's reaction to feedback
func (s *Service) AddReaction(ctx context.Context, reviewID string, feedbackID string, userID string, reaction string,
) error {
	if reaction == "" || len([]rune(reaction)) > 16 {
		return thunderdome.ErrSprintReviewFeedbackInvalid
	}

	return s.change(ctx, reviewID, "add reaction", func(tx *sql.Tx) error {
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.sprint_review_feedback WHERE sprint_review_id = $1 AND id = $2)`,
			reviewID, feedbackID).Scan(&found); err != nil {
			return fmt.Errorf("add sprint review reaction error: %w", err)
		}
		if !found {
			return thunderdome.ErrSprintReviewFeedbackInvalid
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.sprint_review_feedback_reaction (feedback_id, user_id, reaction)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, feedbackID, userID, reaction); err != nil {
			return fmt.Errorf("add sprint review reaction error: %w", err)
		}

		return nil
	})
}

// RemoveReaction takes back someone's own reaction
func (s *Service) RemoveReaction(ctx context.Context, reviewID string, reactionID string, userID string) error {
	return s.change(ctx, reviewID, "remove reaction", func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.sprint_review_feedback_reaction r
			USING thunderdome.sprint_review_feedback f
			WHERE r.feedback_id = f.id AND f.sprint_review_id = $1 AND r.id = $2 AND r.user_id = $3`,
			reviewID, reactionID, userID)

		return requireRow(result, err, "remove reaction", thunderdome.ErrSprintReviewNotAllowed)
	})
}

func (s *Service) feedback(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewFeedback, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT f.id, COALESCE(f.item_id::text, ''), f.user_id, u.name, f.content, f.created_date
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
		if err := rows.Scan(&f.ID, &f.ItemID, &f.UserID, &f.UserName, &f.Content, &f.CreatedDate); err != nil {
			return nil, fmt.Errorf("scan sprint review feedback error: %w", err)
		}
		feedback = append(feedback, f)
		byID[f.ID] = f
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review feedback error: %w", err)
	}

	reactions, err := s.DB.QueryContext(ctx,
		`SELECT r.id, r.feedback_id, r.user_id, r.reaction FROM thunderdome.sprint_review_feedback_reaction r
		JOIN thunderdome.sprint_review_feedback f ON f.id = r.feedback_id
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
