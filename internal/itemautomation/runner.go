// Package itemautomation does the things projects asked to be done for them over time, such as archiving work that
// has been done for a while
package itemautomation

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// interval is how often the projects are looked at, which is enough for something counted in days
const interval = time.Hour

// Store is where the projects and their work are kept
type Store interface {
	ListAutomationProjects(ctx context.Context) ([]string, error)
	ArchiveDoneItems(ctx context.Context, projectID string) (int, error)
}

// Runner archives the done work of the projects that asked for it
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

// RunOnce looks at each project that archives its done work. One that fails doesn't keep the others from it.
func (r *Runner) RunOnce(ctx context.Context) {
	projects, err := r.Store.ListAutomationProjects(ctx)
	if err != nil {
		r.Logger.Ctx(ctx).Error("item automation list error", zap.Error(err))
		return
	}

	for _, projectID := range projects {
		if ctx.Err() != nil {
			return
		}
		archived, err := r.Store.ArchiveDoneItems(ctx, projectID)
		if err != nil {
			r.Logger.Ctx(ctx).Error("item automation archive error", zap.Error(err),
				zap.String("project_id", projectID))
			continue
		}
		if archived > 0 {
			r.Logger.Ctx(ctx).Info("item automation archived done work", zap.String("project_id", projectID),
				zap.Int("archived", archived))
		}
	}
}
