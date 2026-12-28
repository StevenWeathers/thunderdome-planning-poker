package sprintreview

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetUsers gets everyone who joined a review
func (s *Service) GetUsers(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewUser, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.name, ru.active, u.avatar, COALESCE(u.email, ''), COALESCE(u.picture, ''),
			EXISTS (SELECT 1 FROM thunderdome.sprint_review dr
				WHERE dr.id = $1 AND `+db.SessionDisabled("sprint_review", "dr", "u.id")+`)
		FROM thunderdome.sprint_review_user ru
		JOIN thunderdome.users u ON ru.user_id = u.id
		WHERE ru.sprint_review_id = $1
		ORDER BY u.name, u.id`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review users error: %w", err)
	}
	defer rows.Close()

	users := make([]*thunderdome.SprintReviewUser, 0)
	for rows.Next() {
		u := &thunderdome.SprintReviewUser{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Active, &u.Avatar, &u.Email, &u.PictureURL,
			&u.MemberDisabled); err != nil {
			return nil, fmt.Errorf("scan sprint review user error: %w", err)
		}
		if u.Email != "" {
			u.GravatarHash = db.CreateGravatarHash(u.Email)
		} else {
			u.GravatarHash = db.CreateGravatarHash(u.ID)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review users error: %w", err)
	}

	return users, nil
}

// CompletedEmailUsers are the registered people who joined, to be emailed the summary, except those who turned it off
func (s *Service) CompletedEmailUsers(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewUser, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.name, u.email
		FROM thunderdome.sprint_review_user ru
		JOIN thunderdome.users u ON ru.user_id = u.id
		LEFT JOIN thunderdome.user_item_email_preference p ON p.user_id = u.id
		WHERE ru.sprint_review_id = $1 AND u.type <> $2 AND COALESCE(u.email, '') <> ''
			AND COALESCE(p.sprint_reviews, true)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.sprint_review dr WHERE dr.id = $1
				AND `+db.SessionDisabled("sprint_review", "dr", "u.id")+`)
		ORDER BY u.name`, reviewID, thunderdome.GuestUserType)
	if err != nil {
		return nil, fmt.Errorf("list sprint review email users error: %w", err)
	}
	defer rows.Close()

	users := make([]*thunderdome.SprintReviewUser, 0)
	for rows.Next() {
		u := &thunderdome.SprintReviewUser{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, fmt.Errorf("scan sprint review email user error: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review email users error: %w", err)
	}

	return users, nil
}

// AddUser joins the user to the review
func (s *Service) AddUser(ctx context.Context, reviewID string, userID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.sprint_review_user (sprint_review_id, user_id, active) VALUES ($1, $2, TRUE)
		ON CONFLICT (sprint_review_id, user_id) DO UPDATE SET active = TRUE, abandoned = FALSE`,
		reviewID, userID); err != nil {
		return fmt.Errorf("add sprint review user error: %w", err)
	}

	return nil
}

// RetreatUser marks the user as having left, and Abandon also takes the review off their list
func (s *Service) RetreatUser(ctx context.Context, reviewID string, userID string, abandon bool) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sprint_review_user SET active = FALSE, abandoned = abandoned OR $3
		WHERE sprint_review_id = $1 AND user_id = $2`, reviewID, userID, abandon); err != nil {
		return fmt.Errorf("retreat sprint review user error: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.users SET last_active = NOW() WHERE id = $1`,
		userID); err != nil {
		return fmt.Errorf("retreat sprint review user last active error: %w", err)
	}

	return nil
}

// ActiveStatus is sql.ErrNoRows for someone who has not joined, and an error for someone connected already
func (s *Service) ActiveStatus(ctx context.Context, reviewID string, userID string) error {
	var active bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT active FROM thunderdome.sprint_review_user WHERE sprint_review_id = $1 AND user_id = $2`,
		reviewID, userID).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err != nil {
		return fmt.Errorf("get sprint review user status error: %w", err)
	}
	if active {
		return errors.New("DUPLICATE_SPRINT_REVIEW_USER")
	}

	return nil
}

// FacilitatorCode gets the code that makes its holder a facilitator
func (s *Service) FacilitatorCode(ctx context.Context, reviewID string) (string, error) {
	var code string
	if err := s.DB.QueryRowContext(ctx,
		`SELECT facilitator_code FROM thunderdome.sprint_review WHERE id = $1`, reviewID).Scan(&code); err != nil {
		return "", fmt.Errorf("get sprint review facilitator code error: %w", err)
	}
	if code == "" {
		return "", errors.New("sprint review facilitator code not set")
	}

	return s.decrypt(code)
}

// ConfirmFacilitator errors unless the user facilitates the review, or is a site admin
func (s *Service) ConfirmFacilitator(ctx context.Context, reviewID string, userID string) error {
	var allowed bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users WHERE id = $2 AND type = $3)
			OR (EXISTS (SELECT 1 FROM thunderdome.sprint_review_facilitator
					WHERE sprint_review_id = $1 AND user_id = $2)
				AND NOT EXISTS (SELECT 1 FROM thunderdome.sprint_review r WHERE r.id = $1
					AND `+db.SessionDisabled("sprint_review", "r", "$2")+`))`,
		reviewID, userID, thunderdome.AdminUserType).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("confirm sprint review facilitator error: %w", err)
	}
	if !allowed {
		return thunderdome.ErrSprintReviewNotAllowed
	}

	return nil
}

func (s *Service) facilitators(ctx context.Context, reviewID string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT user_id FROM thunderdome.sprint_review_facilitator WHERE sprint_review_id = $1 ORDER BY user_id`,
		reviewID)
	if err != nil {
		return nil, fmt.Errorf("list sprint review facilitators error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan sprint review facilitator error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint review facilitators error: %w", err)
	}

	return ids, nil
}

// AddFacilitator makes someone who joined, or a member of the team, a facilitator. Viewers of the team can't be one.
func (s *Service) AddFacilitator(ctx context.Context, reviewID string, userID string) ([]string, error) {
	result, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.sprint_review_facilitator (sprint_review_id, user_id)
		SELECT r.id, $2 FROM thunderdome.sprint_review r
		WHERE r.id = $1 AND (
			r.owner_id = $2
			OR EXISTS (SELECT 1 FROM thunderdome.sprint_review_user WHERE sprint_review_id = r.id AND user_id = $2)
			OR EXISTS (SELECT 1 FROM thunderdome.active_team_user WHERE team_id = r.team_id AND user_id = $2)
		) AND NOT EXISTS (SELECT 1 FROM thunderdome.active_team_user
			WHERE team_id = r.team_id AND user_id = $2 AND role = $3)
		ON CONFLICT DO NOTHING`,
		reviewID, userID, thunderdome.EntityViewerUserType)
	if err != nil {
		return nil, fmt.Errorf("add sprint review facilitator error: %w", err)
	}
	ids, err := s.facilitators(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	if rows, err := result.RowsAffected(); err != nil || (rows == 0 && !db.Contains(ids, userID)) {
		return nil, thunderdome.ErrSprintReviewNotAllowed
	}

	return ids, nil
}

// RemoveFacilitator stops someone facilitating, unless they are the only one
func (s *Service) RemoveFacilitator(ctx context.Context, reviewID string, userID string) ([]string, error) {
	err := s.inTx(ctx, "remove facilitator", func(tx *sql.Tx) error {
		// the row lock makes two removals take turns, so the last facilitator can't be raced away
		var locked string
		if err := tx.QueryRowContext(ctx,
			`SELECT id FROM thunderdome.sprint_review WHERE id = $1 FOR UPDATE`, reviewID).Scan(&locked); err != nil {
			return fmt.Errorf("remove sprint review facilitator error: %w", err)
		}
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.sprint_review_facilitator WHERE sprint_review_id = $1`,
			reviewID).Scan(&count); err != nil {
			return fmt.Errorf("remove sprint review facilitator error: %w", err)
		}
		if count <= 1 {
			return errors.New("ONLY_FACILITATOR")
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.sprint_review_facilitator WHERE sprint_review_id = $1 AND user_id = $2`,
			reviewID, userID); err != nil {
			return fmt.Errorf("remove sprint review facilitator error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.facilitators(ctx, reviewID)
}
