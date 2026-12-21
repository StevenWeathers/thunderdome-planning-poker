// Package checkinreminder reminds team members to check in, at the time their admins chose
package checkinreminder

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Interval is how often the times are looked at, which is how late a reminder can be
const Interval = 5 * time.Minute

// Store is where the times and members are kept
type Store interface {
	CheckinReminderClaimDue(ctx context.Context, now time.Time) ([]*thunderdome.CheckinReminderTeam, error)
	CheckinReminderRecipients(ctx context.Context, teamID string, date string) ([]*thunderdome.CheckinReminderRecipient, error)
	CheckinReminderNotify(ctx context.Context, teamID string, userIDs []string) error
}

// Email sends the reminders
type Email interface {
	SendCheckinReminder(teamID string, teamName string, userName string, userEmail string) error
}

// Runner sends the reminders that are due
type Runner struct {
	Store Store
	// Email is nil where SMTP is off, and people are then only reminded in the app
	Email  Email
	Logger *otelzap.Logger
	// Now is the time, the clock unless a test sets it
	Now func() time.Time
}

// RunOnce reminds the members of the teams that are due, returning what went wrong. A failure is logged and doesn't
// stop the others.
func (r *Runner) RunOnce(ctx context.Context) error {
	now := time.Now()
	if r.Now != nil {
		now = r.Now()
	}

	teams, err := r.Store.CheckinReminderClaimDue(ctx, now)
	if err != nil {
		r.Logger.Ctx(ctx).Error("checkin reminder claim error", zap.Error(err))
		return fmt.Errorf("claim check-in reminders: %w", err)
	}

	var errs []error
	for _, team := range teams {
		errs = append(errs, r.remind(ctx, team))
	}

	return errors.Join(errs...)
}

func (r *Runner) remind(ctx context.Context, team *thunderdome.CheckinReminderTeam) error {
	recipients, err := r.Store.CheckinReminderRecipients(ctx, team.ID, team.Date)
	if err != nil {
		r.Logger.Ctx(ctx).Error("checkin reminder recipients error", zap.Error(err), zap.String("team_id", team.ID))
		return fmt.Errorf("list check-in reminder recipients: %w", err)
	}
	userIDs := make([]string, 0, len(recipients))
	for _, recipient := range recipients {
		userIDs = append(userIDs, recipient.UserID)
	}
	var errs []error
	if err := r.Store.CheckinReminderNotify(ctx, team.ID, userIDs); err != nil {
		r.Logger.Ctx(ctx).Error("checkin reminder notify error", zap.Error(err), zap.String("team_id", team.ID))
		errs = append(errs, fmt.Errorf("notify of check-in: %w", err))
	}
	if r.Email == nil {
		return errors.Join(errs...)
	}
	for _, recipient := range recipients {
		if recipient.Email == "" {
			continue
		}
		if err := r.Email.SendCheckinReminder(team.ID, team.Name, recipient.Name, recipient.Email); err != nil {
			r.Logger.Ctx(ctx).Error("checkin reminder send error", zap.Error(err), zap.String("team_id", team.ID),
				zap.String("user_id", recipient.UserID))
			errs = append(errs, fmt.Errorf("send check-in reminder: %w", err))
		}
	}

	return errors.Join(errs...)
}
