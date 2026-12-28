// Package emailretry sends again the emails whose send failed: Mailer queues them, and Sender retries what is queued.
// Only the emails that carry no sign in or confirmation link are retried, as a token would have to be stored or issued
// again.
package emailretry

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/email"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Interval is how often the queue is looked at
const Interval = time.Minute

// queueTimeout is the most that queueing a failed email holds up the request that sent it
const queueTimeout = 10 * time.Second

// Email sends the emails that are retried
type Email interface {
	SendMFARemoved(userName string, userEmail string, when time.Time) error
	SendMFALockout(userName string, userEmail string, minutes int, passwordLogin bool, magicLinkLogin bool) error
	SendPasskeyAdded(userName string, userEmail string, passkeyName string, addedAt time.Time) error
	SendPasskeyCloneWarning(userName string, userEmail string, passkeyName string) error
	SendPasswordReset(userName string, userEmail string) error
	SendPasswordUpdate(userName string, userEmail string) error
	SendEmailChangeConfirmation(userName string, userEmail string, newEmail string) error
	SendDeleteConfirmation(userName string, userEmail string) error
	SendHealthCheckInvite(userName string, userEmail string, teamName string, healthCheckName string,
		deadline time.Time, teamID string, healthCheckID string) error
	SendCheckinReminder(teamID string, teamName string, userName string, userEmail string) error
	SendTeamDigest(d *thunderdome.TeamDigest, userName string, userEmail string) error
	SendRetroOverview(retro *thunderdome.Retro, template *thunderdome.RetroTemplate, userName string,
		userEmail string) error
	SendSprintReviewSummary(review *thunderdome.SprintReview, userName string, userEmail string) error
	SendProjectAdded(projectName string, userEmail string, projectID string) error
	SendSupportTicketUpdate(userEmail string, ticketID string, resolved bool) error
	SendNewTicketToAdmins(adminUser thunderdome.User, ticketID string) error
	SendSupportTicketReplyToAdmins(adminUser thunderdome.User, ticketID string) error
	SendUserSubscriptionActive(userName string, userEmail string, subscriptionType string,
		subscriptionID string) error
	SendUserSubscriptionDeactivated(userName string, userEmail string, subscriptionType string,
		subscriptionID string) error
}

// Queue is where the emails to send again are kept
type Queue interface {
	EmailRetryQueue(ctx context.Context, q thunderdome.QueuedEmail, reason string) error
	EmailRetryClaim(
		ctx context.Context, maxAttempts int, retryDelay time.Duration, limit int, off []string,
	) ([]thunderdome.QueuedEmail, error)
	EmailRetryPurge(ctx context.Context) error
	EmailRetrySupersede(ctx context.Context, subscriptionID string) error
	EmailRetryRemove(ctx context.Context, id string) error
	EmailRetryFailed(ctx context.Context, id string, reason string) error
}

// send writes and sends a queued email that says all it needs to, for the first time or again
func send(e Email, q thunderdome.QueuedEmail) error {
	d := q.Data
	var when time.Time
	if d.When != nil {
		when = *d.When
	}

	switch q.Type {
	case thunderdome.EmailTypeMFARemoved:
		return e.SendMFARemoved(d.Name, q.Recipient, when)
	case thunderdome.EmailTypeMFALockout:
		return e.SendMFALockout(d.Name, q.Recipient, d.Minutes, d.PasswordLogin, d.MagicLinkLogin)
	case thunderdome.EmailTypePasskeyAdded:
		return e.SendPasskeyAdded(d.Name, q.Recipient, d.PasskeyName, when)
	case thunderdome.EmailTypePasskeyCloneWarning:
		return e.SendPasskeyCloneWarning(d.Name, q.Recipient, d.PasskeyName)
	case thunderdome.EmailTypePasswordReset:
		return e.SendPasswordReset(d.Name, q.Recipient)
	case thunderdome.EmailTypePasswordUpdate:
		return e.SendPasswordUpdate(d.Name, q.Recipient)
	case thunderdome.EmailTypeEmailChanged:
		return e.SendEmailChangeConfirmation(d.Name, q.Recipient, d.NewEmail)
	case thunderdome.EmailTypeDeleteConfirmation:
		return e.SendDeleteConfirmation(d.Name, q.Recipient)
	default:
		return fmt.Errorf("unknown email type %s", q.Type)
	}
}

// Mailer is the email service with the emails that can be retried queued when they fail to send. Every send of one
// goes through it, the others are the email service's own.
type Mailer struct {
	*email.Service
	Email  Email
	Queue  Queue
	Logger *otelzap.Logger
}

// sendOrQueue sends an email now, and queues it if that fails. The send error is returned either way.
func (m *Mailer) sendOrQueue(emailType string, recipient string, data thunderdome.EmailData) error {
	q := thunderdome.QueuedEmail{Type: emailType, Recipient: recipient, Data: data}

	return m.queueIfFailed(send(m.Email, q), q)
}

// queueIfFailed queues an email whose send returned sendErr, which is returned
func (m *Mailer) queueIfFailed(sendErr error, q thunderdome.QueuedEmail) error {
	if sendErr == nil {
		return nil
	}

	// not the request's context, as it may be what ran out while sending
	ctx, cancel := context.WithTimeout(context.Background(), queueTimeout)
	defer cancel()
	if err := m.Queue.EmailRetryQueue(ctx, q, sendErr.Error()); err != nil {
		m.Logger.Ctx(ctx).Error("email retry queue error", zap.Error(err), zap.String("type", q.Type))
	}

	return sendErr
}

// SendMFARemoved tells a user that two-factor authentication was turned off
func (m *Mailer) SendMFARemoved(userName string, userEmail string, when time.Time) error {
	return m.sendOrQueue(thunderdome.EmailTypeMFARemoved, userEmail,
		thunderdome.EmailData{Name: userName, When: &when})
}

// SendMFALockout tells a user that wrong authenticator codes locked their login
func (m *Mailer) SendMFALockout(
	userName string, userEmail string, minutes int, passwordLogin bool, magicLinkLogin bool,
) error {
	return m.sendOrQueue(thunderdome.EmailTypeMFALockout, userEmail, thunderdome.EmailData{
		Name: userName, Minutes: minutes, PasswordLogin: passwordLogin, MagicLinkLogin: magicLinkLogin,
	})
}

// SendPasskeyAdded tells a user that a passkey was added to their account
func (m *Mailer) SendPasskeyAdded(userName string, userEmail string, passkeyName string, addedAt time.Time) error {
	return m.sendOrQueue(thunderdome.EmailTypePasskeyAdded, userEmail,
		thunderdome.EmailData{Name: userName, PasskeyName: passkeyName, When: &addedAt})
}

// SendPasskeyCloneWarning tells a user that a passkey login was refused as the passkey may have been copied
func (m *Mailer) SendPasskeyCloneWarning(userName string, userEmail string, passkeyName string) error {
	return m.sendOrQueue(thunderdome.EmailTypePasskeyCloneWarning, userEmail,
		thunderdome.EmailData{Name: userName, PasskeyName: passkeyName})
}

// SendPasswordReset tells a user that their password was reset
func (m *Mailer) SendPasswordReset(userName string, userEmail string) error {
	return m.sendOrQueue(thunderdome.EmailTypePasswordReset, userEmail, thunderdome.EmailData{Name: userName})
}

// SendPasswordUpdate tells a user that their password was changed
func (m *Mailer) SendPasswordUpdate(userName string, userEmail string) error {
	return m.sendOrQueue(thunderdome.EmailTypePasswordUpdate, userEmail, thunderdome.EmailData{Name: userName})
}

// SendEmailChangeConfirmation tells a user, at their old address, that their email was changed
func (m *Mailer) SendEmailChangeConfirmation(userName string, userEmail string, newEmail string) error {
	return m.sendOrQueue(thunderdome.EmailTypeEmailChanged, userEmail,
		thunderdome.EmailData{Name: userName, NewEmail: newEmail})
}

// SendDeleteConfirmation tells a user that their account was deleted
func (m *Mailer) SendDeleteConfirmation(userName string, userEmail string) error {
	return m.sendOrQueue(thunderdome.EmailTypeDeleteConfirmation, userEmail, thunderdome.EmailData{Name: userName})
}

// Sender sends the queued emails, and lets go of those kept too long. Email is nil where mail isn't set up to be sent,
// for what is queued to wait, while what is kept too long is still let go.
type Sender struct {
	Queue  Queue
	Email  Email
	Logger *otelzap.Logger
	// what the emails are about is read from these, to write them as things are when they are tried again
	Subjects      Subjects
	Checkins      Checkins
	Digests       Digests
	Retros        Retros
	Templates     Templates
	SprintReviews SprintReviews
	// Off are the types of email of the features that are turned off, which are left queued
	Off []string
	// WithProjects is whether the work in the teams' projects is in the digests, which it is where Projects are on
	WithProjects bool
	// Now is the time, the clock unless a test sets it
	Now func() time.Time
	// MaxAttempts is how many times sending an email is tried, RetryDelay how long a failed try waits per try made
	// before the next, and BatchSize how many are sent a minute
	MaxAttempts int
	RetryDelay  time.Duration
	BatchSize   int
}

// RunOnce sends a batch of what is queued, returning what went wrong
func (s *Sender) RunOnce(ctx context.Context) error {
	var errs []error
	failed := func(action string, err error, fields ...zap.Field) {
		s.Logger.Ctx(ctx).Error("email retry "+action+" error", append(fields, zap.Error(err))...)
		errs = append(errs, fmt.Errorf("%s queued email: %w", action, err))
	}

	if err := s.Queue.EmailRetryPurge(ctx); err != nil {
		failed("purge", err)
	}
	if s.Email == nil {
		return errors.Join(errs...)
	}

	queued, err := s.Queue.EmailRetryClaim(ctx, s.MaxAttempts, s.RetryDelay, s.BatchSize, s.Off)
	if err != nil {
		failed("claim", err)
		return errors.Join(errs...)
	}

	for _, q := range queued {
		fields := []zap.Field{zap.String("type", q.Type), zap.String("id", q.ID)}
		// nothing to write it with means that it is no longer wanted
		write, err := s.prepare(ctx, q)
		if err == nil && write != nil {
			err = write()
		}
		if err != nil {
			failed("send", err, fields...)
			if err := s.Queue.EmailRetryFailed(ctx, q.ID, err.Error()); err != nil {
				failed("update", err, fields...)
			}
		} else if err := s.Queue.EmailRetryRemove(ctx, q.ID); err != nil {
			failed("update", err, fields...)
		}
	}

	return errors.Join(errs...)
}
