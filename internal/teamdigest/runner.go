// Package teamdigest emails team members a summary of what happened in their team, on the schedule its admins chose
package teamdigest

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Interval is how often the schedules are looked at, which is enough for an hour of the day
const Interval = 5 * time.Minute

// Store is where the schedules, members and what happened are kept
type Store interface {
	DigestClaimDue(ctx context.Context, now time.Time) ([]string, error)
	DigestRecipients(ctx context.Context, teamID string, now time.Time) ([]*thunderdome.DigestRecipient, error)
	DigestBuild(
		ctx context.Context, teamID string, userID string, since time.Time, until time.Time, withProjects bool,
	) (*thunderdome.TeamDigest, error)
	DigestMarkSent(ctx context.Context, teamID string, userID string, at time.Time) error
}

// Email sends the digests
type Email interface {
	SendTeamDigest(d *thunderdome.TeamDigest, userName string, userEmail string) error
}

// Runner sends the digests that are due
type Runner struct {
	Store  Store
	Email  Email
	Logger *otelzap.Logger
	// WithProjects is whether the work in the teams' projects is in the digests, which it is where Projects are on
	WithProjects bool
	// Now is the time, the clock unless a test sets it
	Now func() time.Time
}

// RunOnce sends the digests of the teams that are due, returning what went wrong. A failure is logged and doesn't stop
// the others, and a digest that has nothing in it, for the person it is for, isn't sent.
func (r *Runner) RunOnce(ctx context.Context) error {
	now := time.Now()
	if r.Now != nil {
		now = r.Now()
	}

	teams, err := r.Store.DigestClaimDue(ctx, now)
	if err != nil {
		r.Logger.Ctx(ctx).Error("team digest claim error", zap.Error(err))
		return fmt.Errorf("claim team digests: %w", err)
	}

	var errs []error
	for _, teamID := range teams {
		recipients, err := r.Store.DigestRecipients(ctx, teamID, now)
		if err != nil {
			r.Logger.Ctx(ctx).Error("team digest recipients error", zap.Error(err), zap.String("team_id", teamID))
			errs = append(errs, fmt.Errorf("list digest recipients: %w", err))
			continue
		}
		for _, recipient := range recipients {
			errs = append(errs, r.send(ctx, teamID, recipient, now))
		}
	}

	return errors.Join(errs...)
}

func (r *Runner) send(ctx context.Context, teamID string, recipient *thunderdome.DigestRecipient, now time.Time) error {
	since := recipient.Since
	if since.IsZero() {
		since = now.Add(-24 * time.Hour)
	}
	if oldest := now.Add(-thunderdome.DigestMaxDays * 24 * time.Hour); since.Before(oldest) {
		since = oldest
	}

	digest, err := r.Store.DigestBuild(ctx, teamID, recipient.UserID, since, now, r.WithProjects)
	if err != nil {
		r.Logger.Ctx(ctx).Error("team digest build error", zap.Error(err), zap.String("team_id", teamID),
			zap.String("user_id", recipient.UserID))
		return fmt.Errorf("build team digest: %w", err)
	}
	if digest.IsEmpty() {
		return nil
	}
	if err := r.Email.SendTeamDigest(digest, recipient.Name, recipient.Email); err != nil {
		r.Logger.Ctx(ctx).Error("team digest send error", zap.Error(err), zap.String("team_id", teamID),
			zap.String("user_id", recipient.UserID))
		return fmt.Errorf("send team digest: %w", err)
	}
	if err := r.Store.DigestMarkSent(ctx, teamID, recipient.UserID, now); err != nil {
		r.Logger.Ctx(ctx).Error("team digest mark sent error", zap.Error(err), zap.String("team_id", teamID),
			zap.String("user_id", recipient.UserID))
		return fmt.Errorf("mark team digest sent: %w", err)
	}

	return nil
}
