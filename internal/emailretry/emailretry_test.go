package emailretry

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var when = time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC)

// fakeEmail records what would have been sent, and fails every send when err is set
type fakeEmail struct {
	sent []string
	err  error
}

func (f *fakeEmail) record(args ...any) error {
	f.sent = append(f.sent, fmt.Sprintln(args...))
	return f.err
}

func (f *fakeEmail) SendMFARemoved(name, email string, at time.Time) error {
	return f.record("mfa removed", name, email, at)
}

func (f *fakeEmail) SendMFALockout(name, email string, minutes int, password, magicLink bool) error {
	return f.record("mfa lockout", name, email, minutes, password, magicLink)
}

func (f *fakeEmail) SendPasskeyAdded(name, email, passkey string, at time.Time) error {
	return f.record("passkey added", name, email, passkey, at)
}

func (f *fakeEmail) SendPasskeyCloneWarning(name, email, passkey string) error {
	return f.record("passkey clone", name, email, passkey)
}

func (f *fakeEmail) SendPasswordReset(name, email string) error {
	return f.record("password reset", name, email)
}

func (f *fakeEmail) SendPasswordUpdate(name, email string) error {
	return f.record("password update", name, email)
}

func (f *fakeEmail) SendEmailChangeConfirmation(name, email, newEmail string) error {
	return f.record("email changed", name, email, newEmail)
}

func (f *fakeEmail) SendDeleteConfirmation(name, email string) error {
	return f.record("delete confirmation", name, email)
}

func (f *fakeEmail) SendHealthCheckInvite(
	name, email, team, healthCheck string, deadline time.Time, teamID, healthCheckID string,
) error {
	return f.record("health check", name, email, team, healthCheck, deadline, teamID, healthCheckID)
}

func (f *fakeEmail) SendCheckinReminder(teamID, team, name, email string) error {
	return f.record("checkin reminder", teamID, team, name, email)
}

func (f *fakeEmail) SendTeamDigest(d *thunderdome.TeamDigest, name, email string) error {
	return f.record("digest", d.TeamID, d.Since, d.Until, name, email)
}

func (f *fakeEmail) SendRetroOverview(
	retro *thunderdome.Retro, template *thunderdome.RetroTemplate, name, email string,
) error {
	return f.record("retro", retro.ID, template.ID, name, email)
}

func (f *fakeEmail) SendSprintReviewSummary(review *thunderdome.SprintReview, name, email string) error {
	return f.record("sprintReview", review.ID, name, email)
}

func (f *fakeEmail) SendProjectAdded(project, email, projectID string) error {
	return f.record("project added", project, email, projectID)
}

func (f *fakeEmail) SendSupportTicketUpdate(email, ticketID string, resolved bool) error {
	return f.record("ticket update", email, ticketID, resolved)
}

func (f *fakeEmail) SendNewTicketToAdmins(admin thunderdome.User, ticketID string) error {
	return f.record("new ticket", admin.Name, admin.Email, ticketID)
}

func (f *fakeEmail) SendSupportTicketReplyToAdmins(admin thunderdome.User, ticketID string) error {
	return f.record("ticket reply", admin.Name, admin.Email, ticketID)
}

func (f *fakeEmail) SendUserSubscriptionActive(name, email, kind, id string) error {
	return f.record("subscription active", name, email, kind, id)
}

func (f *fakeEmail) SendUserSubscriptionDeactivated(name, email, kind, id string) error {
	return f.record("subscription deactivated", name, email, kind, id)
}

type fakeQueue struct {
	queued  []thunderdome.QueuedEmail
	reasons []string
	claim   []thunderdome.QueuedEmail
	claimed []any
	removed []string
	// superseded are the subscriptions whose queued emails were dropped
	superseded []string
	failed     []string
	purged     int
	err        error
}

func (q *fakeQueue) EmailRetryQueue(_ context.Context, queued thunderdome.QueuedEmail, reason string) error {
	q.queued = append(q.queued, queued)
	q.reasons = append(q.reasons, reason)
	return q.err
}

func (q *fakeQueue) EmailRetryClaim(
	_ context.Context, maxAttempts int, retryDelay time.Duration, limit int, off []string,
) ([]thunderdome.QueuedEmail, error) {
	q.claimed = []any{maxAttempts, retryDelay, limit, off}
	return q.claim, nil
}

func (q *fakeQueue) EmailRetrySupersede(_ context.Context, subscriptionID string) error {
	q.superseded = append(q.superseded, subscriptionID)
	return nil
}

func (q *fakeQueue) EmailRetryPurge(_ context.Context) error {
	q.purged++
	return nil
}

func (q *fakeQueue) EmailRetryRemove(_ context.Context, id string) error {
	q.removed = append(q.removed, id)
	return nil
}

func (q *fakeQueue) EmailRetryFailed(_ context.Context, id string, reason string) error {
	q.failed = append(q.failed, id+":"+reason)
	return nil
}

// every email that is retried, as a handler sends it
var emails = []struct {
	emailType string
	send      func(m *Mailer) error
}{
	{thunderdome.EmailTypeMFARemoved, func(m *Mailer) error {
		return m.SendMFARemoved("Thor", "thor@example.com", when)
	}},
	{thunderdome.EmailTypeMFALockout, func(m *Mailer) error {
		return m.SendMFALockout("Thor", "thor@example.com", 15, true, true)
	}},
	{thunderdome.EmailTypePasskeyAdded, func(m *Mailer) error {
		return m.SendPasskeyAdded("Thor", "thor@example.com", "Mjolnir", when)
	}},
	{thunderdome.EmailTypePasskeyCloneWarning, func(m *Mailer) error {
		return m.SendPasskeyCloneWarning("Thor", "thor@example.com", "Mjolnir")
	}},
	{thunderdome.EmailTypePasswordReset, func(m *Mailer) error {
		return m.SendPasswordReset("Thor", "thor@example.com")
	}},
	{thunderdome.EmailTypePasswordUpdate, func(m *Mailer) error {
		return m.SendPasswordUpdate("Thor", "thor@example.com")
	}},
	{thunderdome.EmailTypeEmailChanged, func(m *Mailer) error {
		return m.SendEmailChangeConfirmation("Thor", "thor@example.com", "odinson@example.com")
	}},
	{thunderdome.EmailTypeDeleteConfirmation, func(m *Mailer) error {
		return m.SendDeleteConfirmation("Thor", "thor@example.com")
	}},
	{thunderdome.EmailTypeHealthCheckInvite, func(m *Mailer) error {
		return m.SendHealthCheckInvite("Thor", "thor@example.com", "Avengers", "Morale", deadline, "team", "check")
	}},
	{thunderdome.EmailTypeCheckinReminder, func(m *Mailer) error {
		return m.SendCheckinReminder("team", "Avengers", "Thor", "thor@example.com")
	}},
	{thunderdome.EmailTypeTeamDigest, func(m *Mailer) error {
		return m.SendTeamDigest(newDigest(since, until), "Thor", "thor@example.com")
	}},
	{thunderdome.EmailTypeRetroOverview, func(m *Mailer) error {
		return m.SendRetroOverview(&thunderdome.Retro{ID: "retro"}, &thunderdome.RetroTemplate{ID: "template"},
			"Thor", "thor@example.com")
	}},
	{thunderdome.EmailTypeProjectAdded, func(m *Mailer) error {
		return m.SendProjectAdded("Bifrost", "thor@example.com", "project")
	}},
	{thunderdome.EmailTypeSupportTicketUpdate, func(m *Mailer) error {
		return m.SendSupportTicketUpdate("thor@example.com", "ticket", true)
	}},
	{thunderdome.EmailTypeSupportTicketNew, func(m *Mailer) error {
		return m.SendNewTicketToAdmins(thunderdome.User{Name: "Thor", Email: "thor@example.com"}, "ticket")
	}},
	{thunderdome.EmailTypeSupportTicketReply, func(m *Mailer) error {
		return m.SendSupportTicketReplyToAdmins(thunderdome.User{Name: "Thor", Email: "thor@example.com"}, "ticket")
	}},
	{thunderdome.EmailTypeSubscriptionActive, func(m *Mailer) error {
		return m.SendUserSubscriptionActive("Thor", "thor@example.com", "team", "sub")
	}},
	{thunderdome.EmailTypeSubscriptionDeactivated, func(m *Mailer) error {
		return m.SendUserSubscriptionDeactivated("Thor", "thor@example.com", "team", "sub")
	}},
}

func TestMailer(t *testing.T) {
	logger := otelzap.New(zap.NewNop())

	for _, tt := range emails {
		t.Run(tt.emailType, func(t *testing.T) {
			queue := &fakeQueue{}
			working := &fakeEmail{}
			require.NoError(t, tt.send(&Mailer{Email: working, Queue: queue, Logger: logger}))
			require.Len(t, working.sent, 1)
			assert.Empty(t, queue.queued, "nothing is queued when the send works")

			down := &fakeEmail{err: errors.New("refused")}
			require.ErrorContains(t, tt.send(&Mailer{Email: down, Queue: queue, Logger: logger}), "refused")
			require.Len(t, queue.queued, 1)
			assert.Equal(t, tt.emailType, queue.queued[0].Type)
			assert.Equal(t, "thor@example.com", queue.queued[0].Recipient)
			assert.Equal(t, []string{"refused"}, queue.reasons)

			// the retry says what the first send did
			retried := &fakeEmail{}
			queue.claim = []thunderdome.QueuedEmail{queue.queued[0]}
			queue.claim[0].ID = "id"
			queue.removed = nil
			require.NoError(t, newSender(queue, retried, newWorld()).RunOnce(context.Background()))
			assert.Equal(t, working.sent, retried.sent)
			assert.Equal(t, []string{"id"}, queue.removed)
		})
	}

	t.Run("a subscription that changes drops what is queued of it, sent or not", func(t *testing.T) {
		queue := &fakeQueue{}
		m := &Mailer{Email: &fakeEmail{}, Queue: queue, Logger: logger}

		require.NoError(t, m.SendUserSubscriptionActive("Thor", "thor@example.com", "team", "sub"))
		require.NoError(t, m.SendUserSubscriptionDeactivated("Thor", "thor@example.com", "team", "sub"))

		assert.Equal(t, []string{"sub", "sub"}, queue.superseded)
	})

	t.Run("the send error is returned when queueing fails too", func(t *testing.T) {
		m := &Mailer{Email: &fakeEmail{err: errors.New("refused")}, Queue: &fakeQueue{err: errors.New("db down")},
			Logger: logger}
		assert.EqualError(t, m.SendPasswordReset("Thor", "thor@example.com"), "refused")
	})
}

func TestSender(t *testing.T) {
	queue := &fakeQueue{claim: []thunderdome.QueuedEmail{
		{ID: "1", Type: thunderdome.EmailTypePasswordReset, Recipient: "thor@example.com"},
		{ID: "2", Type: "FROM_A_NEWER_VERSION", Recipient: "loki@example.com"},
	}}
	s := &Sender{Queue: queue, Email: &fakeEmail{err: errors.New("refused")}, Logger: otelzap.New(zap.NewNop()),
		MaxAttempts: 5, RetryDelay: time.Minute, BatchSize: 20, Off: []string{"OFF"}}

	err := s.RunOnce(context.Background())

	assert.ErrorContains(t, err, "refused", "the run is recorded as failed")

	assert.Equal(t, []any{5, time.Minute, 20, []string{"OFF"}}, queue.claimed)
	assert.Empty(t, queue.removed)
	assert.Equal(t, []string{"1:refused", "2:unknown email type FROM_A_NEWER_VERSION"}, queue.failed)
}

func TestSenderWithoutEmail(t *testing.T) {
	queue := &fakeQueue{claim: []thunderdome.QueuedEmail{{ID: "1", Type: thunderdome.EmailTypePasswordReset}}}

	require.NoError(t, (&Sender{Queue: queue, Logger: otelzap.New(zap.NewNop())}).RunOnce(context.Background()))

	assert.Equal(t, 1, queue.purged, "addresses aren't kept past their time while email is off")
	assert.Nil(t, queue.claimed, "what is queued waits")
}
