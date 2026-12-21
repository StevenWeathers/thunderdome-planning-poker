// Package itememailsender emails the work item notifications that people chose to get by email, trying again those
// that fail to send
package itememailsender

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
const Interval = 30 * time.Second

// Queue is where the notifications to email are kept
type Queue interface {
	ItemEmailClaim(
		ctx context.Context, maxAttempts int, retryDelay time.Duration, limit int,
	) ([]thunderdome.QueuedItemEmail, error)
	ItemEmailSent(ctx context.Context, notificationID string) error
	ItemEmailFailed(ctx context.Context, notificationID string, reason string) error
}

// Email sends the emails
type Email interface {
	SendItemNotification(n thunderdome.QueuedItemEmail) error
}

// Sender sends the queued emails
type Sender struct {
	Queue  Queue
	Email  Email
	Logger *otelzap.Logger
	// MaxAttempts is how many times sending an email is tried, RetryDelay how long a failed try waits per try made
	// before the next, and BatchSize how many are sent at a time, so that a long queue doesn't flood the mail server
	MaxAttempts int
	RetryDelay  time.Duration
	BatchSize   int
}

// RunOnce sends a batch of what is queued, returning what went wrong
func (s *Sender) RunOnce(ctx context.Context) error {
	queued, err := s.Queue.ItemEmailClaim(ctx, s.MaxAttempts, s.RetryDelay, s.BatchSize)
	if err != nil {
		s.Logger.Ctx(ctx).Error("item email sender claim error", zap.Error(err))
		return fmt.Errorf("claim notification emails: %w", err)
	}

	var errs []error
	for _, q := range queued {
		if err := s.Email.SendItemNotification(q); err != nil {
			s.Logger.Ctx(ctx).Error("item email sender send error", zap.Error(err),
				zap.String("notification_id", q.ID))
			errs = append(errs, fmt.Errorf("send notification email: %w", err))
			err = s.Queue.ItemEmailFailed(ctx, q.ID, err.Error())
			if err != nil {
				s.Logger.Ctx(ctx).Error("item email sender queue error", zap.Error(err),
					zap.String("notification_id", q.ID))
				errs = append(errs, fmt.Errorf("update notification email queue: %w", err))
			}
			continue
		}
		if err := s.Queue.ItemEmailSent(ctx, q.ID); err != nil {
			s.Logger.Ctx(ctx).Error("item email sender queue error", zap.Error(err),
				zap.String("notification_id", q.ID))
			errs = append(errs, fmt.Errorf("update notification email queue: %w", err))
		}
	}

	return errors.Join(errs...)
}
