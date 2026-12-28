package risk

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// recordRating keeps the likelihood and impact a risk now has in its history, as set by the user
func recordRating(ctx context.Context, tx *sql.Tx, riskID string, userID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.risk_rating (risk_id, likelihood, impact, user_id)
		SELECT id, likelihood, impact, $2 FROM thunderdome.risk WHERE id = $1`, riskID, userID,
	); err != nil {
		return fmt.Errorf("record risk rating error: %w", err)
	}

	return nil
}

// ListRiskRatings gets the ratings a risk has had, the latest first
func (s *Service) ListRiskRatings(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) ([]*thunderdome.RiskRating, error) {
	if _, err := s.GetRisk(ctx, scope, actor, riskID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT h.likelihood, h.impact, COALESCE(u.name, ''), h.created_at
		FROM thunderdome.risk_rating h LEFT JOIN thunderdome.users u ON u.id = h.user_id
		WHERE h.risk_id = $1 ORDER BY h.created_at DESC, h.id`, riskID)
	if err != nil {
		return nil, fmt.Errorf("list risk ratings error: %w", err)
	}
	defer rows.Close()

	ratings := make([]*thunderdome.RiskRating, 0)
	for rows.Next() {
		r := &thunderdome.RiskRating{}
		if err := rows.Scan(&r.Likelihood, &r.Impact, &r.UserName, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan risk rating error: %w", err)
		}
		r.Score = r.Likelihood * r.Impact
		r.Band = thunderdome.RiskBand(r.Likelihood, r.Impact)
		ratings = append(ratings, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk ratings error: %w", err)
	}

	return ratings, nil
}
