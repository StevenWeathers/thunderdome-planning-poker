// Package reviewreminder reminds people of reviews that are due or overdue
package reviewreminder

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often reviews are looked at, due dates being days
const interval = 6 * time.Hour

// Store is where the reviews are kept
type Store interface {
	// ReviewNotifyDue sends the reminders that are due, and gives how many
	ReviewNotifyDue(ctx context.Context) (int, error)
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
		if told, err := r.Store.ReviewNotifyDue(ctx); err != nil {
			r.Logger.Ctx(ctx).Error("review reminder error", zap.Error(err))
		} else if told > 0 {
			r.Logger.Ctx(ctx).Info("review reminders sent", zap.Int("reminders", told))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
