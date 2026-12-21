package scim

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// orgLocks makes changes to one organization take turns in this instance, so that only one at a time waits in the
// database for the other instances
type orgLocks struct{ byOrg sync.Map }

func (l *orgLocks) lock(orgID string) func() {
	m, _ := l.byOrg.LoadOrStore(orgID, &sync.Mutex{})
	mutex := m.(*sync.Mutex)
	mutex.Lock()

	return mutex.Unlock
}

// RunInterval is how often organizations are brought up to date, with invitations accepted since the provider last
// sent anything, and deletions that are now due
const RunInterval = 15 * time.Minute

// Runner applies what waits on nothing the identity provider sends
type Runner struct {
	Reconciler *Reconciler
	// Organizations lists those whose provisioning was applied, and, where subscriptions are on, are subscribed
	Organizations func(ctx context.Context) ([]string, error)
}

// RunOnce brings every organization up to date, one failing doesn't keep the others from it
func (r *Runner) RunOnce(ctx context.Context) error {
	logger := r.Reconciler.Logger.Ctx(ctx)
	orgs, err := r.Organizations(ctx)
	if err != nil {
		logger.Error("scim organizations list error", zap.Error(err))
		return fmt.Errorf("list scim organizations: %w", err)
	}
	var errs []error
	for _, orgID := range orgs {
		if ctx.Err() != nil {
			break
		}
		if err := r.Reconciler.Reconcile(ctx, orgID); err != nil {
			logger.Error("scim reconcile error", zap.Error(err), zap.String("organization_id", orgID))
			errs = append(errs, fmt.Errorf("reconcile organization: %w", err))
		}
		if err := r.Reconciler.RemoveDeleted(ctx, orgID, time.Now()); err != nil {
			logger.Error("scim remove deleted error", zap.Error(err), zap.String("organization_id", orgID))
			errs = append(errs, fmt.Errorf("remove deleted members: %w", err))
		}
	}

	return errors.Join(errs...)
}
