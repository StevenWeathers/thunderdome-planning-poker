// Package memberprofilereminder asks members to review an organization profile they haven't changed in a while, and
// warns them of certifications about to expire
package memberprofilereminder

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often profiles are looked at, reminders are days apart at least so there is no hurry
const interval = 6 * time.Hour

// Store is where the profiles are kept
type Store interface {
	// MemberProfileNotifyReviews reminds those who are due, and gives how many
	MemberProfileNotifyReviews(ctx context.Context) (int, error)
	// MemberCredentialNotifyExpiring warns those with a record about to expire, and gives how many warnings
	MemberCredentialNotifyExpiring(ctx context.Context) (int, error)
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
		if told, err := r.Store.MemberProfileNotifyReviews(ctx); err != nil {
			r.Logger.Ctx(ctx).Error("member profile review notify error", zap.Error(err))
		} else if told > 0 {
			r.Logger.Ctx(ctx).Info("members reminded to review their profile", zap.Int("members", told))
		}
		if told, err := r.Store.MemberCredentialNotifyExpiring(ctx); err != nil {
			r.Logger.Ctx(ctx).Error("member credential expiry notify error", zap.Error(err))
		} else if told > 0 {
			r.Logger.Ctx(ctx).Info("certification expiry reminders sent", zap.Int("reminders", told))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
