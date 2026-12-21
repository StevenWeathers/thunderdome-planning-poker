// Package dailystats records the application's counts for each day, so that usage can be seen over time
package dailystats

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often the day is recorded again. The last run of a day is what's kept of it, so it is the most
// that the day's totals and active users can miss.
const interval = time.Hour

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
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := r.Store.RecordDailyStats(ctx); err != nil {
			r.Logger.Ctx(ctx).Error("daily stats record error", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
