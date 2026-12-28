// Package sprintreview keeps Sprint Reviews
package sprintreview

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the database service for Sprint Reviews
type Service struct {
	DB         *sql.DB
	Logger     *otelzap.Logger
	AESHashKey string
	// HTMLSanitizerPolicy cleans the HTML of item descriptions and notes
	HTMLSanitizerPolicy *bluemonday.Policy
}

// querier is a database or a transaction
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (s *Service) sanitize(html string) string {
	policy := s.HTMLSanitizerPolicy
	if policy == nil {
		policy = sanitize.RichTextPolicy()
	}

	return policy.Sanitize(html)
}

func (s *Service) encrypt(code string) (string, error) {
	if code == "" {
		return "", nil
	}

	return db.Encrypt(code, s.AESHashKey)
}

func (s *Service) decrypt(code string) (string, error) {
	if code == "" {
		return "", nil
	}

	return db.Decrypt(code, s.AESHashKey)
}

// inTx runs fn in a transaction
func (s *Service) inTx(ctx context.Context, action string, fn func(tx *sql.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s sprint review begin error: %w", action, err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s sprint review commit error: %w", action, err)
	}

	return nil
}

// change runs fn on a review that isn't completed, holding its row so that completing and changing take turns
func (s *Service) change(ctx context.Context, reviewID string, action string, fn func(tx *sql.Tx) error) error {
	return s.inTx(ctx, action, func(tx *sql.Tx) error {
		var completed bool
		err := tx.QueryRowContext(ctx,
			`SELECT completed_at IS NOT NULL FROM thunderdome.sprint_review WHERE id = $1 FOR UPDATE`, reviewID,
		).Scan(&completed)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrSprintReviewNotFound
		}
		if err != nil {
			return fmt.Errorf("%s sprint review lock error: %w", action, err)
		}
		if completed {
			return thunderdome.ErrSprintReviewCompleted
		}
		if err := fn(tx); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review SET updated_date = NOW() WHERE id = $1`, reviewID); err != nil {
			return fmt.Errorf("%s sprint review touch error: %w", action, err)
		}

		return nil
	})
}

// requireRow fails with refused when a write errored or its conditions matched nothing
func requireRow(result sql.Result, err error, action string, refused error) error {
	if err != nil {
		return fmt.Errorf("%s sprint review error: %w", action, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s sprint review error: %w", action, err)
	}
	if rows == 0 {
		return refused
	}

	return nil
}

// Create makes a review with its owner as facilitator, and copies in the finished items of its sprint and the work
// items picked. The sprint and the items must be ones the owner can open.
func (s *Service) Create(ctx context.Context, ownerID string, in thunderdome.SprintReviewCreate,
) (*thunderdome.SprintReview, error) {
	joinCode, err := s.encrypt(in.JoinCode)
	if err != nil {
		return nil, fmt.Errorf("create sprint review encrypt join code error: %w", err)
	}
	facilitatorCode, err := s.encrypt(in.FacilitatorCode)
	if err != nil {
		return nil, fmt.Errorf("create sprint review encrypt facilitator code error: %w", err)
	}

	var reviewID string
	err = s.inTx(ctx, "create", func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.sprint_review (owner_id, team_id, name, join_code, facilitator_code)
			VALUES ($1, NULLIF($2::text, '')::uuid, $3, $4, $5) RETURNING id`,
			ownerID, in.TeamID, in.Name, joinCode, facilitatorCode,
		).Scan(&reviewID); err != nil {
			return fmt.Errorf("create sprint review error: %w", err)
		}
		for _, table := range []string{"sprint_review_facilitator", "sprint_review_user"} {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.`+table+` (sprint_review_id, user_id) VALUES ($1, $2)`,
				reviewID, ownerID); err != nil {
				return fmt.Errorf("create sprint review owner error: %w", err)
			}
		}
		for _, projectID := range in.ProjectIDs {
			if err := associate(ctx, tx, projectID, reviewID); err != nil {
				return err
			}
		}
		if in.SprintID != "" {
			projectID, err := openSprint(ctx, tx, in.SprintID, ownerID)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.sprint_review SET sprint_id = $2 WHERE id = $1`, reviewID, in.SprintID); err != nil {
				return fmt.Errorf("create sprint review sprint error: %w", err)
			}
			if err := associate(ctx, tx, projectID, reviewID); err != nil {
				return err
			}
			if err := copySprintItems(ctx, tx, reviewID, in.SprintID, ownerID); err != nil {
				return err
			}
		}
		if err := copyWorkItems(ctx, tx, reviewID, ownerID, in.WorkItemIDs); err != nil {
			return err
		}
		if err := confirmImporter(ctx, tx, ownerID, in.Items); err != nil {
			return err
		}
		for _, item := range in.Items {
			if err := s.insertItem(ctx, tx, reviewID, item); err != nil {
				return err
			}
		}

		return checkItemCount(ctx, tx, reviewID)
	})
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, reviewID, ownerID)
}

func associate(ctx context.Context, q querier, projectID string, reviewID string) error {
	if _, err := q.ExecContext(ctx,
		`INSERT INTO thunderdome.project_sprint_review (project_id, sprint_review_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, projectID, reviewID); err != nil {
		return fmt.Errorf("associate sprint review with project error: %w", err)
	}

	return nil
}

// reviewColumns are what is read of a review, from sprint_review r
const reviewColumns = `r.id, COALESCE(r.owner_id::text, ''), COALESCE(r.team_id::text, ''),
	COALESCE((SELECT t.name FROM thunderdome.team t WHERE t.id = r.team_id), ''), r.name,
	COALESCE(r.sprint_id::text, ''),
	COALESCE((SELECT sp.name FROM thunderdome.project_sprint sp WHERE sp.id = r.sprint_id), ''),
	COALESCE((SELECT sp.project_id::text FROM thunderdome.project_sprint sp WHERE sp.id = r.sprint_id), ''),
	r.notes, COALESCE(r.current_item_id::text, ''), r.current_item_started_at, r.completed_at, r.created_date,
	r.updated_date`

func scanDest(r *thunderdome.SprintReview) []any {
	return []any{
		&r.ID, &r.OwnerID, &r.TeamID, &r.TeamName, &r.Name, &r.SprintID, &r.SprintName, &r.ProjectID, &r.Notes,
		&r.CurrentItemID, &r.CurrentItemStartedAt, &r.CompletedAt, &r.CreatedDate, &r.UpdatedDate,
	}
}

func newReview() *thunderdome.SprintReview {
	return &thunderdome.SprintReview{
		Items:        make([]*thunderdome.SprintReviewItem, 0),
		Feedback:     make([]*thunderdome.SprintReviewFeedback, 0),
		Users:        make([]*thunderdome.SprintReviewUser, 0),
		Facilitators: make([]string, 0),
		Actions:      make([]*thunderdome.RetroAction, 0),
	}
}

// Get reads a review for the user, who is given its facilitator code only when they facilitate it
func (s *Service) Get(ctx context.Context, reviewID string, userID string) (*thunderdome.SprintReview, error) {
	review := newReview()
	var joinCode, facilitatorCode string
	err := s.DB.QueryRowContext(ctx,
		`SELECT `+reviewColumns+`, r.join_code, r.facilitator_code FROM thunderdome.sprint_review r WHERE r.id = $1`,
		reviewID,
	).Scan(append(scanDest(review), &joinCode, &facilitatorCode)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSprintReviewNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sprint review error: %w", err)
	}

	if review.Facilitators, err = s.facilitators(ctx, reviewID); err != nil {
		return nil, err
	}
	if review.JoinCode, err = s.decrypt(joinCode); err != nil {
		return nil, fmt.Errorf("get sprint review decrypt join code error: %w", err)
	}
	if db.Contains(review.Facilitators, userID) {
		if review.FacilitatorCode, err = s.decrypt(facilitatorCode); err != nil {
			return nil, fmt.Errorf("get sprint review decrypt facilitator code error: %w", err)
		}
	}
	if review.Items, err = s.items(ctx, reviewID); err != nil {
		return nil, err
	}
	if review.Feedback, err = s.feedback(ctx, reviewID); err != nil {
		return nil, err
	}
	if review.Actions, err = s.actions(ctx, reviewID); err != nil {
		return nil, err
	}
	if review.Users, err = s.GetUsers(ctx, reviewID); err != nil {
		return nil, err
	}

	return review, nil
}

// Edit renames a review and sets its codes
func (s *Service) Edit(ctx context.Context, reviewID string, name string, joinCode string, facilitatorCode string,
) error {
	encryptedJoin, err := s.encrypt(joinCode)
	if err != nil {
		return fmt.Errorf("edit sprint review encrypt join code error: %w", err)
	}
	encryptedFacilitator, err := s.encrypt(facilitatorCode)
	if err != nil {
		return fmt.Errorf("edit sprint review encrypt facilitator code error: %w", err)
	}

	return s.change(ctx, reviewID, "edit", func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review SET name = $2, join_code = $3, facilitator_code = $4 WHERE id = $1`,
			reviewID, name, encryptedJoin, encryptedFacilitator); err != nil {
			return fmt.Errorf("edit sprint review error: %w", err)
		}

		return nil
	})
}

// SetNotes keeps the facilitator's notes, telling those they newly mention
func (s *Service) SetNotes(ctx context.Context, reviewID string, userID string, notes string) error {
	notes = strings.TrimSpace(s.sanitize(notes))
	if notes == "<p></p>" {
		notes = ""
	}
	if utf8.RuneCountInString(notes) > thunderdome.SprintReviewTextMaxLength {
		return thunderdome.ErrSprintReviewInvalid
	}

	return s.change(ctx, reviewID, "notes", func(tx *sql.Tx) error {
		var before string
		if err := tx.QueryRowContext(ctx,
			`SELECT notes FROM thunderdome.sprint_review WHERE id = $1`, reviewID,
		).Scan(&before); err != nil {
			return fmt.Errorf("set sprint review notes error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review SET notes = $2, updated_date = NOW() WHERE id = $1`, reviewID, notes,
		); err != nil {
			return fmt.Errorf("set sprint review notes error: %w", err)
		}

		return notification.Notify(ctx, tx, notification.Notice{
			Type: thunderdome.NotificationTypeSprintReviewMentioned, ReferenceID: reviewID, ActorID: userID,
			Data: map[string]string{"itemId": "notes"},
		}, notification.NewlyMentioned(notes, before, thunderdome.CommentMaxMentions))
	})
}

// Complete makes a review read only, leaving its items as shown or skipped
func (s *Service) Complete(ctx context.Context, reviewID string) error {
	return s.change(ctx, reviewID, "complete", func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review_item SET status = $2 WHERE sprint_review_id = $1 AND status = $3`,
			reviewID, thunderdome.SprintReviewItemSkipped, thunderdome.SprintReviewItemPending); err != nil {
			return fmt.Errorf("complete sprint review items error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.sprint_review SET completed_at = NOW(), current_item_id = NULL,
				current_item_started_at = NULL WHERE id = $1`, reviewID); err != nil {
			return fmt.Errorf("complete sprint review error: %w", err)
		}

		return nil
	})
}

// Reopen lets a completed review be changed again
func (s *Service) Reopen(ctx context.Context, reviewID string) error {
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sprint_review SET completed_at = NULL, updated_date = NOW() WHERE id = $1`, reviewID)

	return requireRow(result, err, "reopen", thunderdome.ErrSprintReviewNotFound)
}

// Delete removes a review
func (s *Service) Delete(ctx context.Context, reviewID string) error {
	result, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.sprint_review WHERE id = $1`, reviewID)

	return requireRow(result, err, "delete", thunderdome.ErrSprintReviewNotFound)
}

// CanDelete is whether the user facilitates the review or administers its team
func (s *Service) CanDelete(ctx context.Context, reviewID string, userID string) (bool, error) {
	var allowed bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT (EXISTS (SELECT 1 FROM thunderdome.sprint_review_facilitator f
				WHERE f.sprint_review_id = r.id AND f.user_id = $2)
			AND NOT `+db.SessionDisabled("sprint_review", "r", "$2")+`)
			OR (r.team_id IS NOT NULL AND `+db.TeamAdminCondition("r.team_id", "$2")+`)
		FROM thunderdome.sprint_review r WHERE r.id = $1`,
		reviewID, userID,
	).Scan(&allowed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, thunderdome.ErrSprintReviewNotFound
	}
	if err != nil {
		return false, fmt.Errorf("can delete sprint review error: %w", err)
	}

	return allowed, nil
}
