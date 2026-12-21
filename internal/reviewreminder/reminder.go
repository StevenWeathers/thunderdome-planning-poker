// Package reviewreminder reminds people of reviews that are due or overdue
package reviewreminder

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// Interval is how often reviews are looked at, due dates being days
const Interval = 6 * time.Hour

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

// RunOnce sends what is due. A failure is logged and returned, and what wasn't sent is left to the next run.
func (r *Runner) RunOnce(ctx context.Context) error {
	told, err := r.Store.ReviewNotifyDue(ctx)
	if err != nil {
		r.Logger.Ctx(ctx).Error("review reminder error", zap.Error(err))
		return fmt.Errorf("send review reminders: %w", err)
	}
	if told > 0 {
		r.Logger.Ctx(ctx).Info("review reminders sent", zap.Int("reminders", told))
	}

	return nil
}
