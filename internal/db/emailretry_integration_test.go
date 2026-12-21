package db_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/delivery"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/emailretry"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestEmailRetryQueue(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &emailretry.Service{DB: d.DB, Logger: d.Logger}
	when := time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC)

	claim := func() []thunderdome.QueuedEmail {
		claimed, err := queue.EmailRetryClaim(ctx, 2, time.Hour, 10, nil)
		require.NoError(t, err)

		return claimed
	}
	// as though the wait after the last try is over
	wait := func() {
		_, err := d.DB.Exec(`UPDATE thunderdome.email_retry SET last_attempt_date = NOW() - INTERVAL '1 day'`)
		require.NoError(t, err)
	}

	require.NoError(t, queue.EmailRetryQueue(ctx, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypePasskeyAdded, Recipient: "thor@example.com",
		Data: thunderdome.EmailData{Name: "Thor", PasskeyName: "Mjolnir", When: &when},
	}, strings.Repeat("é", 400)))

	assert.Empty(t, claim(), "the send that just failed is waited on")
	wait()

	claimed := claim()
	require.Len(t, claimed, 1)
	assert.Equal(t, thunderdome.EmailTypePasskeyAdded, claimed[0].Type)
	assert.Equal(t, "thor@example.com", claimed[0].Recipient)
	assert.Equal(t, "Mjolnir", claimed[0].Data.PasskeyName)
	require.NotNil(t, claimed[0].Data.When)
	assert.True(t, when.Equal(*claimed[0].Data.When))
	assert.Empty(t, claim(), "a try under way isn't taken again")

	require.NoError(t, queue.EmailRetryFailed(ctx, claimed[0].ID, "refused"))
	wait()
	require.Len(t, claim(), 1)
	wait()
	assert.Empty(t, claim(), "the attempts are used up")

	require.NoError(t, queue.EmailRetryRemove(ctx, claimed[0].ID))
	var rows int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.email_retry`).Scan(&rows))
	assert.Zero(t, rows, "nothing of a sent email is kept")

	t.Run("lets go of what has been kept a month", func(t *testing.T) {
		require.NoError(t, queue.EmailRetryQueue(ctx, thunderdome.QueuedEmail{
			Type: thunderdome.EmailTypeDeleteConfirmation, Recipient: "old@example.com",
		}, "refused"))
		_, err := d.DB.Exec(`UPDATE thunderdome.email_retry SET created_date = NOW() - INTERVAL '31 days'`)
		require.NoError(t, err)

		require.NoError(t, queue.EmailRetryPurge(ctx))
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.email_retry`).Scan(&rows))
		assert.Zero(t, rows)
	})
}

func TestEmailRetryDelivery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &emailretry.Service{DB: d.DB, Logger: d.Logger}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger}

	for _, recipient := range []string{"failed@example.com", "pending@example.com"} {
		require.NoError(t, queue.EmailRetryQueue(ctx, thunderdome.QueuedEmail{
			Type: thunderdome.EmailTypeMFARemoved, Recipient: recipient,
		}, "refused"))
	}
	_, err := d.DB.Exec(`UPDATE thunderdome.email_retry SET attempts = $1 WHERE recipient = 'failed@example.com'`,
		thunderdome.EmailRetryMaxAttempts)
	require.NoError(t, err)

	summary, err := deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueEmail})
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.DeliveryQueueSummary{
		{Queue: thunderdome.DeliveryQueueEmail, Pending: 1, Failed: 1},
	}, summary)

	items, count, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueEmail, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	require.Equal(t, []string{"failed@example.com", "pending@example.com"}, deliveryRecipients(t, items))
	assert.Equal(t, thunderdome.EmailTypeMFARemoved, items[0].Type)
	assert.Equal(t, "refused", items[0].Error)

	require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueEmail, items[0].ID))
	summary, err = deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueEmail})
	require.NoError(t, err)
	assert.Equal(t, 2, summary[0].Pending)

	require.NoError(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueEmail, items[0].ID))
	assert.ErrorIs(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueEmail, items[0].ID),
		thunderdome.ErrDeliveryNotFound)
}

func TestEmailRetryTypesOff(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &emailretry.Service{DB: d.DB, Logger: d.Logger}
	off := []string{thunderdome.EmailTypeRetroOverview}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger, EmailTypesOff: off}

	for _, emailType := range []string{thunderdome.EmailTypeRetroOverview, thunderdome.EmailTypeProjectAdded} {
		require.NoError(t, queue.EmailRetryQueue(ctx, thunderdome.QueuedEmail{
			Type: emailType, Recipient: "thor@example.com",
		}, "refused"))
	}
	_, err := d.DB.Exec(`UPDATE thunderdome.email_retry SET last_attempt_date = NOW() - INTERVAL '1 day'`)
	require.NoError(t, err)

	items, count, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueEmail, 10, 0)
	require.NoError(t, err)
	require.Equal(t, 1, count)
	assert.Equal(t, thunderdome.EmailTypeProjectAdded, items[0].Type)

	claimed, err := queue.EmailRetryClaim(ctx, 5, time.Hour, 10, off)
	require.NoError(t, err)
	require.Len(t, claimed, 1)
	assert.Equal(t, thunderdome.EmailTypeProjectAdded, claimed[0].Type)
}

func TestEmailRetrySubjects(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &emailretry.Service{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	person := func(name string, email string, userType string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1, $2, $3, TRUE) RETURNING id`, name, email, userType)
	}
	thor := person("Thor", "thor@example.com", "REGISTERED")
	person("Odin", "odin@example.com", "ADMIN")
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, thor)

	t.Run("health check", func(t *testing.T) {
		id := insertID(t, d, `INSERT INTO thunderdome.health_check (team_id, name, areas, deadline)
			VALUES ($1, 'Morale', '[]', NOW() + INTERVAL '1 day') RETURNING id`, f.team)

		hc, err := queue.EmailRetryHealthCheck(ctx, id, "thor@example.com")
		require.NoError(t, err)
		require.NotNil(t, hc)
		assert.Equal(t, "Thor", hc.UserName)
		assert.Equal(t, "Morale", hc.Name)
		assert.NotEmpty(t, hc.TeamName)

		outsider, err := queue.EmailRetryHealthCheck(ctx, id, "odin@example.com")
		require.NoError(t, err)
		assert.Nil(t, outsider)

		exec(`UPDATE thunderdome.health_check SET deadline = NOW() WHERE id = $1`, id)
		closed, err := queue.EmailRetryHealthCheck(ctx, id, "thor@example.com")
		require.NoError(t, err)
		assert.Nil(t, closed)
	})

	t.Run("team", func(t *testing.T) {
		name, err := queue.EmailRetryTeam(ctx, f.team)
		require.NoError(t, err)
		assert.NotEmpty(t, name)
	})

	t.Run("project", func(t *testing.T) {
		name, err := queue.EmailRetryProject(ctx, f.teamProject, "thor@example.com")
		require.NoError(t, err)
		assert.Empty(t, name)

		exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.teamProject, thor)
		name, err = queue.EmailRetryProject(ctx, f.teamProject, "thor@example.com")
		require.NoError(t, err)
		assert.NotEmpty(t, name)
	})

	t.Run("support ticket", func(t *testing.T) {
		id := insertID(t, d, `INSERT INTO thunderdome.support_ticket (user_id, full_name, email, inquiry)
			VALUES ($1, 'Thor', 'thor@example.com', 'Help') RETURNING id`, thor)

		submitter := func(email string) bool {
			ok, err := queue.EmailRetrySubmitter(ctx, id, email)
			require.NoError(t, err)
			return ok
		}
		assert.True(t, submitter("thor@example.com"))
		assert.False(t, submitter("old@example.com"), "an address no longer theirs")
		exec(`UPDATE thunderdome.users SET disabled = TRUE WHERE id = $1`, thor)
		assert.False(t, submitter("thor@example.com"))
		exec(`UPDATE thunderdome.users SET disabled = FALSE WHERE id = $1`, thor)
		admin, err := queue.EmailRetryAdmin(ctx, id, "odin@example.com")
		require.NoError(t, err)
		require.NotNil(t, admin)
		assert.Equal(t, "Odin", admin.Name)
		notAdmin, err := queue.EmailRetryAdmin(ctx, id, "thor@example.com")
		require.NoError(t, err)
		assert.Nil(t, notAdmin)

		exec(`DELETE FROM thunderdome.support_ticket WHERE id = $1`, id)
		assert.False(t, submitter("thor@example.com"))
		admin, err = queue.EmailRetryAdmin(ctx, id, "odin@example.com")
		require.NoError(t, err)
		assert.Nil(t, admin)
	})

	t.Run("subscription", func(t *testing.T) {
		subscriber := func(active bool) string {
			name, err := queue.EmailRetrySubscriber(ctx, "thor@example.com", "sub", active)
			require.NoError(t, err)
			return name
		}
		assert.Empty(t, subscriber(false))
		assert.Empty(t, subscriber(true))

		exec(`INSERT INTO thunderdome.subscription (user_id, customer_id, subscription_id, type, active)
			VALUES ($1, 'cus', 'sub', 'user', TRUE)`, thor)
		assert.Equal(t, "Thor", subscriber(true))
		assert.Empty(t, subscriber(false))

		require.NoError(t, queue.EmailRetryQueue(ctx, thunderdome.QueuedEmail{
			Type: thunderdome.EmailTypeSubscriptionActive, Recipient: "thor@example.com",
			Data: thunderdome.EmailData{SubscriptionID: "sub"},
		}, "refused"))
		require.NoError(t, queue.EmailRetrySupersede(ctx, "sub"))
		var rows int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.email_retry`).Scan(&rows))
		assert.Zero(t, rows)
	})

	t.Run("digest", func(t *testing.T) {
		at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
		latest := func() bool {
			ok, err := teams.DigestStillLatest(ctx, f.team, at)
			require.NoError(t, err)
			return ok
		}
		assert.False(t, latest(), "a team without digests")

		require.NoError(t, teams.DigestSettingSave(ctx, f.team, &thunderdome.DigestSetting{
			Enabled: true, Weekdays: 127, SendHour: 8, Timezone: "UTC",
		}))
		assert.True(t, latest())
		exec(`UPDATE thunderdome.team_digest_setting SET last_sent_date = '2026-12-21'`)
		assert.True(t, latest(), "the one claimed that day")
		exec(`UPDATE thunderdome.team_digest_setting SET last_sent_date = '2026-12-22'`)
		assert.False(t, latest())
	})
}
