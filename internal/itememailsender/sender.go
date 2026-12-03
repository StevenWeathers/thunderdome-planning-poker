// Package itememailsender emails the work item notifications that people chose to get by email, trying again those
// that fail to send
package itememailsender

import (
	"context"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// interval is how often what is waiting is looked at
const interval = 30 * time.Second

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

// Run sends what is queued, now and then, until the context ends
func (s *Sender) Run(ctx context.Context) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		s.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce sends a batch of what is queued
func (s *Sender) RunOnce(ctx context.Context) {
	queued, err := s.Queue.ItemEmailClaim(ctx, s.MaxAttempts, s.RetryDelay, s.BatchSize)
	if err != nil {
		s.Logger.Ctx(ctx).Error("item email sender claim error", zap.Error(err))
		return
	}

	for _, q := range queued {
		if err := s.Email.SendItemNotification(q); err != nil {
			s.Logger.Ctx(ctx).Error("item email sender send error", zap.Error(err),
				zap.String("notification_id", q.ID))
			err = s.Queue.ItemEmailFailed(ctx, q.ID, err.Error())
			if err != nil {
				s.Logger.Ctx(ctx).Error("item email sender queue error", zap.Error(err),
					zap.String("notification_id", q.ID))
			}
			continue
		}
		if err := s.Queue.ItemEmailSent(ctx, q.ID); err != nil {
			s.Logger.Ctx(ctx).Error("item email sender queue error", zap.Error(err),
				zap.String("notification_id", q.ID))
		}
	}
}
