// Package riskreview tells the owners of risks that one is due for review
package riskreview

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// Interval is how often the risks are looked at, which is enough for a day
const Interval = time.Hour

// Store is where the risks and their review days are kept
type Store interface {
	// NotifyDueRiskReviews tells of each open risk whose review day has come, once for the day, and gives how many
	NotifyDueRiskReviews(ctx context.Context) (int, error)
}

// Runner tells of the risks that are due
type Runner struct {
	Store  Store
	Logger *otelzap.Logger
}

// RunOnce tells of the risks due for review. A failure is logged and returned, and what wasn't done is left to the
// next run.
func (r *Runner) RunOnce(ctx context.Context) error {
	told, err := r.Store.NotifyDueRiskReviews(ctx)
	if err != nil {
		r.Logger.Ctx(ctx).Error("risk review notify error", zap.Error(err))
		return fmt.Errorf("tell of risk reviews due: %w", err)
	}
	if told > 0 {
		r.Logger.Ctx(ctx).Info("risk reviews due told of", zap.Int("risks", told))
	}

	return nil
}
