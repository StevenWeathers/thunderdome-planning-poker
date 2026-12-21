// Package dailystats records the application's counts for each day, so that usage can be seen over time
package dailystats

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often the day is recorded again
const interval = time.Hour

// closing is how long before the end of a UTC day it is recorded a last time. What is recorded last is what is kept of
// the day's totals and active users, and this leaves room for the clocks of the app and the database to differ.
const closing = 5 * time.Minute

// untilNext is how long to wait after a run at now for the next one. Runs are on each UTC hour and as the day closes,
// rather than counted from when the app started, so that restarts don't move them.
func untilNext(now time.Time) time.Duration {
	next := now.UTC().Truncate(interval).Add(interval)
	if last := now.UTC().Truncate(24 * time.Hour).Add(24*time.Hour - closing); last.After(now) && last.Before(next) {
		next = last
	}

	return next.Sub(now)
}

// Store is where the counts are taken and kept
type Store interface {
	// RecordDailyStats records the counts of the current day, replacing those recorded earlier in it
	RecordDailyStats(ctx context.Context) error
}

// Runner records the daily stats
type Runner struct {
	Store  Store
	Logger *otelzap.Logger
}

// Run records the day now and then, until the context ends. A failure is left to the next run.
func (r *Runner) Run(ctx context.Context) {
	for {
		if err := r.Store.RecordDailyStats(ctx); err != nil {
			r.Logger.Ctx(ctx).Error("daily stats record error", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(untilNext(time.Now())):
		}
	}
}
