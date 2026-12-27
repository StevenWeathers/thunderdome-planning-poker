package risk

import (
	"context"
	"database/sql"
	"fmt"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// reviewBatch is the most risks one run reminds of
const reviewBatch = 500

// tell gives a notice about a risk. What it is about is saved by then, so a failure is logged rather than returned.
func (s *Service) tell(ctx context.Context, kind string, riskID string, actorID string, userIDs []string) {
	ctx = context.WithoutCancel(ctx)
	if err := notification.Notify(ctx, s.DB, notification.Notice{
		Type: kind, ReferenceID: riskID, ActorID: actorID,
	}, userIDs); err != nil {
		s.Logger.Ctx(ctx).Error("notify of risk error", zap.Error(err), zap.String("type", kind),
			zap.String("risk_id", riskID))
	}
}

// tellOwner tells someone they were made the owner of a risk
func (s *Service) tellOwner(ctx context.Context, riskID string, actorID string, ownerID string) {
	if ownerID != "" {
		s.tell(ctx, thunderdome.NotificationTypeRiskAssigned, riskID, actorID, []string{ownerID})
	}
}

// NotifyDueRiskReviews tells the owner of each open risk whose review day has come, or who registered it when no one
// owns it, once for each day. Those who can no longer read a risk aren't told, and it isn't left to be told of again.
// It gives the number of risks seen to.
func (s *Service) NotifyDueRiskReviews(ctx context.Context) (int, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT r.id, COALESCE(r.owner_id, r.created_by)::text FROM thunderdome.risk r
		WHERE r.closed_at IS NULL AND r.review_date <= CURRENT_DATE
			AND r.review_reminded_for IS DISTINCT FROM r.review_date
			-- an archived project's wait until it is restored
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project p WHERE p.id = r.project_id AND p.archived_at IS NOT NULL)
			-- and those of projects while the instance has Projects turned off
			AND (NOT $2::boolean OR r.project_id IS NULL)
		ORDER BY r.review_date, r.id LIMIT $1`, reviewBatch, s.ProjectsOff)
	if err != nil {
		return 0, fmt.Errorf("list risks due for review error: %w", err)
	}
	defer rows.Close()

	type due struct{ riskID, userID string }
	var risks []due
	for rows.Next() {
		var r due
		var user sql.NullString
		if err := rows.Scan(&r.riskID, &user); err != nil {
			return 0, fmt.Errorf("scan risk due for review error: %w", err)
		}
		r.userID = user.String
		risks = append(risks, r)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("list risks due for review error: %w", err)
	}
	rows.Close()

	seen := 0
	for _, r := range risks {
		if ctx.Err() != nil {
			return seen, ctx.Err()
		}
		if r.userID != "" {
			if err := notification.Notify(ctx, s.DB, notification.Notice{
				Type: thunderdome.NotificationTypeRiskReviewDue, ReferenceID: r.riskID,
			}, []string{r.userID}); err != nil {
				// left as it is, so that the next run tries again
				s.Logger.Ctx(ctx).Error("notify risk review due error", zap.Error(err), zap.String("risk_id", r.riskID))
				continue
			}
		}
		if _, err := s.DB.ExecContext(ctx,
			`UPDATE thunderdome.risk SET review_reminded_for = review_date WHERE id = $1`, r.riskID,
		); err != nil {
			return seen, fmt.Errorf("mark risk review reminded error: %w", err)
		}
		seen++
	}

	return seen, nil
}
