package risk

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SetRiskWatch starts or stops telling the actor of changes to a risk they can view, which changes nothing of it
func (s *Service) SetRiskWatch(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, watching bool) error {
	if _, err := s.GetRisk(ctx, scope, actor, riskID); err != nil {
		return err
	}

	query := `DELETE FROM thunderdome.risk_watcher WHERE risk_id = $1 AND user_id = $2`
	if watching {
		query = `INSERT INTO thunderdome.risk_watcher (risk_id, user_id) VALUES ($1, $2)
			ON CONFLICT (risk_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, riskID, actor.UserID); err != nil {
		return fmt.Errorf("set risk watch error: %w", err)
	}

	return nil
}

// markWatched says which of the risks the user watches
func (s *Service) markWatched(ctx context.Context, userID string, risks ...*thunderdome.Risk) error {
	if userID == "" || len(risks) == 0 {
		return nil
	}
	byID := make(map[string]*thunderdome.Risk, len(risks))
	ids := make([]string, 0, len(risks))
	for _, r := range risks {
		byID[r.ID] = r
		ids = append(ids, r.ID)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT risk_id FROM thunderdome.risk_watcher WHERE user_id = $1 AND risk_id = ANY($2::text[]::uuid[])`,
		userID, ids)
	if err != nil {
		return fmt.Errorf("list watched risks error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan watched risk error: %w", err)
		}
		if r, ok := byID[id]; ok {
			r.Watching = true
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list watched risks error: %w", err)
	}

	return nil
}

// tellWatchers tells those watching a risk of a change to it, never the one who made it nor those in told. Those who can
// no longer read it aren't told. The change is saved by then, so a failure is logged rather than returned.
func (s *Service) tellWatchers(ctx context.Context, kind string, riskID string, actorID string, told ...string) {
	ctx = context.WithoutCancel(ctx)
	watchers, err := s.watchers(ctx, riskID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify risk watchers error", zap.Error(err), zap.String("risk_id", riskID))
		return
	}
	s.tell(ctx, kind, riskID, actorID, notification.Without(watchers, told))
}

func (s *Service) watchers(ctx context.Context, riskID string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT user_id FROM thunderdome.risk_watcher WHERE risk_id = $1`, riskID)
	if err != nil {
		return nil, fmt.Errorf("list risk watchers error: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan risk watcher error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk watchers error: %w", err)
	}

	return ids, nil
}
