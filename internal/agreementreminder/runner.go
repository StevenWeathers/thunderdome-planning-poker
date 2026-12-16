// Package agreementreminder asks team members to acknowledge their working agreement and tells them when it is due for
// review
package agreementreminder

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often the agreements are looked at, which is also how long someone who joined a team may wait
const interval = time.Hour

// Store is where the agreements are kept
type Store interface {
	// AgreementNotifyMembers asks those who haven't acknowledged their team's agreement, once for each version, and
	// gives how many
	AgreementNotifyMembers(ctx context.Context) (int, error)
	// AgreementNotifyReviews tells the teams whose agreement is due for review, once for each time, and gives how many
	AgreementNotifyReviews(ctx context.Context) (int, error)
}

// Runner sends the reminders that are due
type Runner struct {
	Store  Store
	Logger *otelzap.Logger
}

// Run does what is due, now and then, until the context ends
func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		r.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce sends what is due. A failure is logged, and what wasn't sent is left to the next run.
func (r *Runner) RunOnce(ctx context.Context) {
	if told, err := r.Store.AgreementNotifyMembers(ctx); err != nil {
		r.Logger.Ctx(ctx).Error("team agreement acknowledge notify error", zap.Error(err))
	} else if told > 0 {
		r.Logger.Ctx(ctx).Info("members asked to acknowledge their team agreement", zap.Int("members", told))
	}
	if told, err := r.Store.AgreementNotifyReviews(ctx); err != nil {
		r.Logger.Ctx(ctx).Error("team agreement review notify error", zap.Error(err))
	} else if told > 0 {
		r.Logger.Ctx(ctx).Info("teams told of agreement reviews due", zap.Int("teams", told))
	}
}
