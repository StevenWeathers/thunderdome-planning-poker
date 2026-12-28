package sprintreview

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// list gets a page of the reviews matching a condition on sprint_review r, newest first, and how many there are.
// The condition's parameters start at $1.
func (s *Service) list(ctx context.Context, condition string, limit int, offset int, args ...any,
) ([]*thunderdome.SprintReview, int, error) {
	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.sprint_review r WHERE `+condition, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count sprint reviews error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+reviewColumns+` FROM thunderdome.sprint_review r WHERE `+condition+
			fmt.Sprintf(` ORDER BY r.created_date DESC, r.id LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2),
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list sprint reviews error: %w", err)
	}
	defer rows.Close()

	reviews := make([]*thunderdome.SprintReview, 0)
	for rows.Next() {
		review := newReview()
		if err := rows.Scan(scanDest(review)...); err != nil {
			return nil, 0, fmt.Errorf("scan sprint review error: %w", err)
		}
		// notes are read with the review itself
		review.Notes = ""
		reviews = append(reviews, review)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list sprint reviews error: %w", err)
	}

	return reviews, count, nil
}

// ListByUser are the reviews the user joined and those of their teams
func (s *Service) ListByUser(ctx context.Context, userID string, limit int, offset int,
) ([]*thunderdome.SprintReview, int, error) {
	return s.list(ctx, `(r.team_id IN (SELECT team_id FROM thunderdome.active_team_user WHERE user_id = $1)
			OR EXISTS (SELECT 1 FROM thunderdome.sprint_review_user u
				WHERE u.sprint_review_id = r.id AND u.user_id = $1 AND NOT u.abandoned))
		AND NOT `+db.SessionDisabled("sprint_review", "r", "$1"), limit, offset, userID)
}

// ListByTeam are a team's reviews
func (s *Service) ListByTeam(ctx context.Context, teamID string, limit int, offset int,
) ([]*thunderdome.SprintReview, int, error) {
	return s.list(ctx, `r.team_id = $1`, limit, offset, teamID)
}

// ListByProject are the reviews of a project, or of one of its sprints when sprintID is given
func (s *Service) ListByProject(ctx context.Context, projectID string, sprintID string, limit int, offset int,
) ([]*thunderdome.SprintReview, int, error) {
	return s.list(ctx, `EXISTS (SELECT 1 FROM thunderdome.project_sprint_review p
			WHERE p.sprint_review_id = r.id AND p.project_id = $1)
		AND ($2::text = '' OR r.sprint_id = NULLIF($2::text, '')::uuid)`, limit, offset, projectID, sprintID)
}
