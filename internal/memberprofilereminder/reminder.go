// Package memberprofilereminder asks members to review an organization profile they haven't changed in a while, and
// warns them of certifications about to expire
package memberprofilereminder

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// Interval is how often profiles are looked at, reminders are days apart at least so there is no hurry
const Interval = 6 * time.Hour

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

// RunOnce sends what is due. A failure is logged and returned, and what wasn't sent is left to the next run.
func (r *Runner) RunOnce(ctx context.Context) error {
	var errs []error
	if told, err := r.Store.MemberProfileNotifyReviews(ctx); err != nil {
		r.Logger.Ctx(ctx).Error("member profile review notify error", zap.Error(err))
		errs = append(errs, fmt.Errorf("remind of profile reviews: %w", err))
	} else if told > 0 {
		r.Logger.Ctx(ctx).Info("members reminded to review their profile", zap.Int("members", told))
	}
	if told, err := r.Store.MemberCredentialNotifyExpiring(ctx); err != nil {
		r.Logger.Ctx(ctx).Error("member credential expiry notify error", zap.Error(err))
		errs = append(errs, fmt.Errorf("remind of expiring certifications: %w", err))
	} else if told > 0 {
		r.Logger.Ctx(ctx).Info("certification expiry reminders sent", zap.Int("reminders", told))
	}

	return errors.Join(errs...)
}
