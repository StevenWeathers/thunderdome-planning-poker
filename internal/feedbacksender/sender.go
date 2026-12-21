// Package feedbacksender keeps the posts of feedback portals in step with the work they are tied to, and emails those
// who follow a post when its status changes, trying again the emails that fail to send
package feedbacksender

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Interval is how often what is waiting is looked at
const Interval = time.Minute

// Queue is where the statuses and the emails to send are kept
type Queue interface {
	SyncFeedbackStatuses(ctx context.Context) error
	ClaimFeedbackEmails(ctx context.Context, maxAttempts int, retryDelay time.Duration, limit int,
	) ([]thunderdome.QueuedFeedbackEmail, error)
	FeedbackEmailSent(ctx context.Context, id string) error
	FeedbackEmailFailed(ctx context.Context, id string, reason string) error
}

// Email sends the emails
type Email interface {
	SendFeedbackStatus(n thunderdome.QueuedFeedbackEmail) error
}

// Sender syncs statuses and sends the queued emails
type Sender struct {
	Queue Queue
	// Email is nil where mail isn't sent, the statuses are still kept in step
	Email  Email
	Logger *otelzap.Logger
	// MaxAttempts is how many times sending an email is tried, RetryDelay how long a failed try waits per try made
	// before the next, and BatchSize how many are sent at a time
	MaxAttempts int
	RetryDelay  time.Duration
	BatchSize   int
}

// RunOnce syncs the statuses and sends a batch of what is queued, returning what went wrong
func (s *Sender) RunOnce(ctx context.Context) error {
	var errs []error
	if err := s.Queue.SyncFeedbackStatuses(ctx); err != nil {
		s.Logger.Ctx(ctx).Error("feedback sender sync error", zap.Error(err))
		errs = append(errs, fmt.Errorf("sync feedback statuses: %w", err))
	}
	if s.Email == nil {
		return errors.Join(errs...)
	}

	queued, err := s.Queue.ClaimFeedbackEmails(ctx, s.MaxAttempts, s.RetryDelay, s.BatchSize)
	if err != nil {
		s.Logger.Ctx(ctx).Error("feedback sender claim error", zap.Error(err))
		return errors.Join(append(errs, fmt.Errorf("claim feedback emails: %w", err))...)
	}

	for _, q := range queued {
		if err := s.Email.SendFeedbackStatus(q); err != nil {
			s.Logger.Ctx(ctx).Error("feedback sender send error", zap.Error(err), zap.String("notification_id", q.ID))
			errs = append(errs, fmt.Errorf("send feedback email: %w", err))
			if err := s.Queue.FeedbackEmailFailed(ctx, q.ID, err.Error()); err != nil {
				s.Logger.Ctx(ctx).Error("feedback sender queue error", zap.Error(err), zap.String("notification_id", q.ID))
				errs = append(errs, fmt.Errorf("update feedback email queue: %w", err))
			}
			continue
		}
		if err := s.Queue.FeedbackEmailSent(ctx, q.ID); err != nil {
			s.Logger.Ctx(ctx).Error("feedback sender queue error", zap.Error(err), zap.String("notification_id", q.ID))
			errs = append(errs, fmt.Errorf("update feedback email queue: %w", err))
		}
	}

	return errors.Join(errs...)
}
