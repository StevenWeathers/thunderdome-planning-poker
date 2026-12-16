// Package wikireview tells the owners of wiki pages that a page is due for review or its verification is ending
package wikireview

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often the pages are looked at, which is enough for a day
const interval = time.Hour

// Store is where the pages and their review days are kept
type Store interface {
	// NotifyDueReviews tells the owner of each page whose review day has come, once for the day, and gives how many
	NotifyDueReviews(ctx context.Context) (int, error)
	// NotifyVerifications tells the owner of each page whose verification is about to end, or has, once for each end
	// date, and gives how many
	NotifyVerifications(ctx context.Context) (int, error)
}

// Runner tells the owners of the pages that are due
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

// RunOnce tells those whose pages are due, or whose verifications are ending. A failure is logged, and what wasn't
// done is left to the next run.
func (r *Runner) RunOnce(ctx context.Context) {
	r.notifyVerifications(ctx)
	told, err := r.Store.NotifyDueReviews(ctx)
	if err != nil {
		r.Logger.Ctx(ctx).Error("wiki review notify error", zap.Error(err))
		return
	}
	if told > 0 {
		r.Logger.Ctx(ctx).Info("wiki page owners told of reviews due", zap.Int("pages", told))
	}
}

func (r *Runner) notifyVerifications(ctx context.Context) {
	told, err := r.Store.NotifyVerifications(ctx)
	if err != nil {
		r.Logger.Ctx(ctx).Error("wiki verification notify error", zap.Error(err))
		return
	}
	if told > 0 {
		r.Logger.Ctx(ctx).Info("wiki page owners told of verifications ending", zap.Int("pages", told))
	}
}
