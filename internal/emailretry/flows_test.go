package emailretry

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	since    = time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	until    = time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	deadline = time.Date(2026, 12, 24, 17, 0, 0, 0, time.UTC)
)

func newDigest(from, to time.Time) *thunderdome.TeamDigest {
	return &thunderdome.TeamDigest{
		TeamID: "team", Since: from.Format(time.RFC3339), Until: to.Format(time.RFC3339), CheckinTotal: 1,
	}
}

// world is how things are when an email is retried
type world struct {
	healthCheck *thunderdome.HealthCheckEmail
	project     string
	ticket      bool
	admin       bool
	subscriber  string

	reminderOff   bool
	reminderZone  string
	remind        []*thunderdome.CheckinReminderRecipient
	remindedDates []string

	digestSuperseded bool
	digestMembers    []*thunderdome.DigestRecipient
	digestEmpty      bool
	digestMarked     []time.Time

	retroPhase string
	retroUsers []*thunderdome.RetroUser

	err error
}

// newWorld is one where every queued email is still wanted
func newWorld() *world {
	return &world{
		healthCheck:  &thunderdome.HealthCheckEmail{UserName: "Thor", TeamName: "Avengers", Name: "Morale", Deadline: deadline},
		project:      "Bifrost",
		ticket:       true,
		admin:        true,
		subscriber:   "Thor",
		reminderZone: "UTC",
		remind:       []*thunderdome.CheckinReminderRecipient{{UserID: "thor", Name: "Thor", Email: "thor@example.com"}},
		digestMembers: []*thunderdome.DigestRecipient{
			{UserID: "thor", Name: "Thor", Email: "thor@example.com"},
		},
		retroPhase: "completed",
		retroUsers: []*thunderdome.RetroUser{{ID: "thor", Name: "Thor", Email: "thor@example.com"}},
	}
}

func newSender(queue Queue, e Email, w *world) *Sender {
	return &Sender{
		Queue: queue, Email: e, Subjects: w, Checkins: w, Digests: w, Retros: w, Templates: w,
		Logger: otelzap.New(zap.NewNop()),
	}
}

func (w *world) EmailRetryHealthCheck(context.Context, string, string) (*thunderdome.HealthCheckEmail, error) {
	return w.healthCheck, w.err
}

func (w *world) EmailRetryProject(context.Context, string, string) (string, error) {
	return w.project, w.err
}

func (w *world) EmailRetrySubmitter(context.Context, string, string) (bool, error) {
	return w.ticket, w.err
}

func (w *world) EmailRetryAdmin(context.Context, string, string) (*thunderdome.User, error) {
	if !w.admin {
		return nil, w.err
	}
	return &thunderdome.User{Name: "Thor", Email: "thor@example.com"}, w.err
}

func (w *world) EmailRetrySubscriber(context.Context, string, string, bool) (string, error) {
	return w.subscriber, w.err
}

func (w *world) CheckinReminderGet(context.Context, string) (*thunderdome.CheckinReminderSetting, error) {
	return &thunderdome.CheckinReminderSetting{Enabled: !w.reminderOff, TimeZone: w.reminderZone}, w.err
}

func (w *world) CheckinReminderRecipients(
	_ context.Context, _ string, date string,
) ([]*thunderdome.CheckinReminderRecipient, error) {
	w.remindedDates = append(w.remindedDates, date)
	return w.remind, w.err
}

func (w *world) EmailRetryTeam(context.Context, string) (string, error) { return "Avengers", w.err }

func (w *world) DigestStillLatest(context.Context, string, time.Time) (bool, error) {
	return !w.digestSuperseded, w.err
}

func (w *world) DigestRecipients(context.Context, string, time.Time) ([]*thunderdome.DigestRecipient, error) {
	return w.digestMembers, w.err
}

func (w *world) DigestBuild(
	_ context.Context, _ string, _ string, from time.Time, to time.Time, _ bool,
) (*thunderdome.TeamDigest, error) {
	d := newDigest(from, to)
	if w.digestEmpty {
		d.CheckinTotal = 0
	}
	return d, w.err
}

func (w *world) DigestMarkSent(_ context.Context, _ string, _ string, at time.Time) error {
	w.digestMarked = append(w.digestMarked, at)
	return nil
}

func (w *world) RetroGetCompletedEmailUsers(context.Context, string) ([]*thunderdome.RetroUser, error) {
	return w.retroUsers, w.err
}

func (w *world) RetroGetByID(retroID string, _ string) (*thunderdome.Retro, error) {
	return &thunderdome.Retro{ID: retroID, Phase: w.retroPhase, TemplateID: "template"}, w.err
}

func (w *world) GetTemplateByID(_ context.Context, id string) (*thunderdome.RetroTemplate, error) {
	return &thunderdome.RetroTemplate{ID: id}, w.err
}

func queuedEmail(emailType string, data thunderdome.EmailData) thunderdome.QueuedEmail {
	return thunderdome.QueuedEmail{ID: "id", Type: emailType, Recipient: "thor@example.com", Data: data}
}

func run(t *testing.T, q thunderdome.QueuedEmail, w *world, now time.Time) (*fakeQueue, *fakeEmail, error) {
	t.Helper()
	queue := &fakeQueue{claim: []thunderdome.QueuedEmail{q}}
	sent := &fakeEmail{}
	s := newSender(queue, sent, w)
	s.Now = func() time.Time { return now }

	return queue, sent, s.RunOnce(context.Background())
}

func TestSenderStopsWhenNoLongerWanted(t *testing.T) {
	queuedAt := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	reminder := thunderdome.EmailData{TeamID: "team", When: &queuedAt}
	digest := thunderdome.EmailData{TeamID: "team", When: &queuedAt,
		Since: since.Format(time.RFC3339), Until: until.Format(time.RFC3339)}
	nobody := []*thunderdome.RetroUser{{ID: "loki", Email: "loki@example.com"}}

	tests := []struct {
		name      string
		emailType string
		data      thunderdome.EmailData
		change    func(w *world)
		now       time.Time
	}{
		{name: "health check closed, deadline past or person gone", emailType: thunderdome.EmailTypeHealthCheckInvite,
			change: func(w *world) { w.healthCheck = nil }},
		{name: "checked in or left the team", emailType: thunderdome.EmailTypeCheckinReminder, data: reminder,
			change: func(w *world) { w.remind = nil }},
		{name: "check-in reminder turned off", emailType: thunderdome.EmailTypeCheckinReminder, data: reminder,
			change: func(w *world) { w.reminderOff = true }},
		{name: "the day ended", emailType: thunderdome.EmailTypeCheckinReminder, data: reminder,
			now: queuedAt.Add(24 * time.Hour)},
		{name: "the day ended in the team's zone", emailType: thunderdome.EmailTypeCheckinReminder, data: reminder,
			change: func(w *world) { w.reminderZone = "Pacific/Auckland" }, now: queuedAt.Add(3 * time.Hour)},
		{name: "the next digest is due", emailType: thunderdome.EmailTypeTeamDigest, data: digest,
			change: func(w *world) { w.digestSuperseded = true }},
		{name: "no longer sent digests", emailType: thunderdome.EmailTypeTeamDigest, data: digest,
			change: func(w *world) { w.digestMembers = nil }},
		{name: "nothing left to tell", emailType: thunderdome.EmailTypeTeamDigest, data: digest,
			change: func(w *world) { w.digestEmpty = true }},
		{name: "retro deleted or access lost", emailType: thunderdome.EmailTypeRetroOverview,
			change: func(w *world) { w.retroUsers = nobody }},
		{name: "retro reopened", emailType: thunderdome.EmailTypeRetroOverview,
			change: func(w *world) { w.retroPhase = "brainstorm" }},
		{name: "removed from the project", emailType: thunderdome.EmailTypeProjectAdded,
			change: func(w *world) { w.project = "" }},
		{name: "ticket deleted or submitter gone", emailType: thunderdome.EmailTypeSupportTicketUpdate,
			change: func(w *world) { w.ticket = false }},
		{name: "new ticket deleted or no longer admin", emailType: thunderdome.EmailTypeSupportTicketNew,
			change: func(w *world) { w.admin = false }},
		{name: "replied ticket deleted or no longer admin", emailType: thunderdome.EmailTypeSupportTicketReply,
			change: func(w *world) { w.admin = false }},
		{name: "no longer active", emailType: thunderdome.EmailTypeSubscriptionActive,
			change: func(w *world) { w.subscriber = "" }},
		{name: "active again", emailType: thunderdome.EmailTypeSubscriptionDeactivated,
			change: func(w *world) { w.subscriber = "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			if tt.change != nil {
				tt.change(w)
			}
			now := tt.now
			if now.IsZero() {
				now = queuedAt.Add(time.Hour)
			}

			queue, sent, err := run(t, queuedEmail(tt.emailType, tt.data), w, now)

			require.NoError(t, err)
			assert.Empty(t, sent.sent)
			assert.Equal(t, []string{"id"}, queue.removed)
			assert.Empty(t, queue.failed)
		})
	}

	t.Run("failing to tell counts as a failed try", func(t *testing.T) {
		w := newWorld()
		w.err = errors.New("db down")

		queue, sent, err := run(t, queuedEmail(thunderdome.EmailTypeProjectAdded, thunderdome.EmailData{}), w, queuedAt)

		assert.ErrorContains(t, err, "db down")
		assert.Empty(t, sent.sent)
		assert.Empty(t, queue.removed)
		assert.Equal(t, []string{"id:db down"}, queue.failed)
	})
}

func TestSenderMarksADigestSent(t *testing.T) {
	w := newWorld()
	queuedAt := until
	data := thunderdome.EmailData{TeamID: "team", When: &queuedAt,
		Since: since.Format(time.RFC3339), Until: until.Format(time.RFC3339)}

	_, sent, err := run(t, queuedEmail(thunderdome.EmailTypeTeamDigest, data), w, until.Add(time.Hour))

	require.NoError(t, err)
	assert.Len(t, sent.sent, 1)
	assert.Equal(t, []time.Time{until}, w.digestMarked, "the next one starts where this ended")
}

func TestSenderRemindsOfTheDayQueued(t *testing.T) {
	w := newWorld()
	w.reminderZone = "Pacific/Auckland"
	queuedAt := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)

	_, _, err := run(t, queuedEmail(thunderdome.EmailTypeCheckinReminder,
		thunderdome.EmailData{TeamID: "team", When: &queuedAt}), w, queuedAt.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, []string{"2026-12-22"}, w.remindedDates)
}
