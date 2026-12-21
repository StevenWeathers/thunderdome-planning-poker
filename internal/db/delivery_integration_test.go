package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/delivery"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/invitecode"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func deliveryRecipients(t *testing.T, items []*thunderdome.DeliveryItem) []string {
	t.Helper()
	recipients := make([]string, 0, len(items))
	for _, item := range items {
		recipients = append(recipients, item.Recipient)
	}

	return recipients
}

func TestInviteDelivery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &invitecode.Service{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger, InviteMaxAttempts: 3,
		InviteKinds: []string{thunderdome.InviteKindTeam}}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('delivery') RETURNING id`)

	invite := func(email string, attempts int, sent bool) string {
		id, err := teams.TeamInviteUser(ctx, teamID, email, "MEMBER")
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.invite_send
			(kind, invite_id, attempts, last_error, last_attempt_date, sent_date)
			VALUES ('TEAM', $1, $2, CASE WHEN $2 > 0 THEN 'refused' ELSE '' END,
				CASE WHEN $2 > 0 THEN NOW() - INTERVAL '1 day' END, CASE WHEN $3 THEN NOW() END)`, id, attempts, sent)
		require.NoError(t, err)

		return id
	}
	failed := invite("failed@example.com", 3, false)
	invite("pending@example.com", 0, false)
	invite("sent@example.com", 1, true)
	expired := invite("expired@example.com", 3, false)
	_, err := d.DB.Exec(`UPDATE thunderdome.team_user_invite SET expire_date = NOW() - INTERVAL '1 minute'
		WHERE invite_id = $1`, expired)
	require.NoError(t, err)
	// a kind that is turned off waits out of sight
	_, err = d.DB.Exec(`INSERT INTO thunderdome.invite_send (kind, invite_id) VALUES ('PROJECT', gen_random_uuid())`)
	require.NoError(t, err)

	claim := func() []thunderdome.QueuedInvite {
		claimed, err := queue.InviteSendClaim(ctx, []string{thunderdome.InviteKindTeam}, 3, time.Hour, 10)
		require.NoError(t, err)

		return claimed
	}

	t.Run("counts what is pending and failed", func(t *testing.T) {
		summary, err := deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueInvite})
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.DeliveryQueueSummary{
			{Queue: thunderdome.DeliveryQueueInvite, Pending: 1, Failed: 1},
		}, summary)
	})

	t.Run("lists the unsent, failed first", func(t *testing.T) {
		items, count, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueInvite, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		require.Equal(t, []string{"failed@example.com", "pending@example.com"}, deliveryRecipients(t, items))
		assert.Equal(t, failed, items[0].ID)
		assert.Equal(t, "TEAM", items[0].Type)
		assert.Equal(t, 3, items[0].Attempts)
		assert.True(t, items[0].Failed)
		assert.Equal(t, "refused", items[0].Error)
		assert.NotNil(t, items[0].LastAttemptDate)
		assert.False(t, items[1].Failed)
		assert.Nil(t, items[1].LastAttemptDate)

		items, count, err = deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueInvite, 1, 1)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.Equal(t, []string{"pending@example.com"}, deliveryRecipients(t, items))
	})

	t.Run("a retry is picked up by the sender", func(t *testing.T) {
		claim() // the pending one
		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueInvite, failed))
		claimed := claim()
		require.Len(t, claimed, 1)
		assert.Equal(t, failed, claimed[0].InviteID)
	})

	t.Run("a retry while the sender holds it does not send it twice", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.invite_send SET attempts = 3, last_attempt_date = NOW()
			WHERE invite_id = $1`, failed)
		require.NoError(t, err)

		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueInvite, failed))
		assert.Empty(t, claim(), "the send under way has time to finish")

		_, err = d.DB.Exec(`UPDATE thunderdome.invite_send SET last_attempt_date = NOW() - INTERVAL '2 hours'
			WHERE invite_id = $1`, failed)
		require.NoError(t, err)
		require.Len(t, claim(), 1, "it is tried again if that send failed")

		require.NoError(t, queue.InviteSendSent(ctx, thunderdome.InviteKindTeam, failed))
		assert.ErrorIs(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueInvite, failed),
			thunderdome.ErrDeliveryNotFound, "what was sent is not sent again")
	})

	t.Run("discarding keeps the invite", func(t *testing.T) {
		id := invite("discarded@example.com", 3, false)
		require.NoError(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueInvite, id))

		_, err := teams.TeamUserGetInviteByID(ctx, id)
		require.NoError(t, err)
		items, _, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueInvite, 10, 0)
		require.NoError(t, err)
		assert.NotContains(t, deliveryRecipients(t, items), "discarded@example.com")
		assert.ErrorIs(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueInvite, id),
			thunderdome.ErrDeliveryNotFound)
	})
}

func TestNotificationDelivery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &notification.Service{DB: d.DB, Logger: d.Logger}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	notify := func(email string, attempts int, age string, extra string) string {
		userID := insert(`INSERT INTO thunderdome.users (name, type, email, verified)
			VALUES ('delivery', 'REGISTERED', $1, TRUE) RETURNING id`, email)
		id := insert(`INSERT INTO thunderdome.notification
			(user_id, type, reference_id, data, email_pending, email_attempts, email_last_error,
				email_last_attempt_date, created_date)
			VALUES ($1, $2, $3, '{"status": "off_track"}', TRUE, $4::int,
				CASE WHEN $4::int > 0 THEN 'refused' ELSE '' END,
				CASE WHEN $4::int > 0 THEN NOW() - INTERVAL '1 day' END, NOW() - $5::interval)
			RETURNING id`, userID, thunderdome.NotificationTypeProjectHealth, f.teamProject, attempts, age)
		if extra != "" {
			_, err := d.DB.Exec(`UPDATE thunderdome.notification SET `+extra+` WHERE id = $1`, id)
			require.NoError(t, err)
		}
		// so that the sender's check of who can open the project passes
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET type = 'ADMIN' WHERE id = $1`, userID)
		require.NoError(t, err)

		return id
	}
	failed := notify("failed@example.com", thunderdome.ItemEmailMaxAttempts, "3 days", "")
	notify("pending@example.com", 0, "1 minute", "")
	notify("stale@example.com", 1, "3 days", "")
	notify("read@example.com", thunderdome.ItemEmailMaxAttempts, "1 hour", "read_date = NOW()")
	notify("sent@example.com", 1, "1 hour", "email_pending = FALSE")

	list := func() []*thunderdome.DeliveryItem {
		items, _, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueNotification, 10, 0)
		require.NoError(t, err)

		return items
	}

	t.Run("counts what is pending and failed", func(t *testing.T) {
		summary, err := deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueNotification})
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.DeliveryQueueSummary{
			{Queue: thunderdome.DeliveryQueueNotification, Pending: 1, Failed: 1},
		}, summary)
	})

	t.Run("lists what may still be sent, failed first", func(t *testing.T) {
		items := list()
		require.Equal(t, []string{"failed@example.com", "pending@example.com"}, deliveryRecipients(t, items))
		assert.Equal(t, thunderdome.NotificationTypeProjectHealth, items[0].Type)
		assert.Equal(t, "refused", items[0].Error)
	})

	t.Run("a retry is picked up by the sender however old the notification is", func(t *testing.T) {
		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueNotification, failed))

		claimed, err := queue.ItemEmailClaim(ctx, thunderdome.ItemEmailMaxAttempts, time.Hour, 10)
		require.NoError(t, err)
		ids := make([]string, 0, len(claimed))
		for _, c := range claimed {
			ids = append(ids, c.ID)
		}
		assert.Contains(t, ids, failed)
	})

	claimItems := func() []string {
		claimed, err := queue.ItemEmailClaim(ctx, thunderdome.ItemEmailMaxAttempts, time.Hour, 10)
		require.NoError(t, err)
		ids := make([]string, 0, len(claimed))
		for _, c := range claimed {
			ids = append(ids, c.ID)
		}

		return ids
	}

	t.Run("a retry while the sender holds it does not send it twice", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.notification SET email_attempts = $2, email_last_attempt_date = NOW()
			WHERE id = $1`, failed, thunderdome.ItemEmailMaxAttempts)
		require.NoError(t, err)

		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueNotification, failed))
		assert.NotContains(t, claimItems(), failed)
	})

	t.Run("what the sender finds nothing to send for is let go rather than failed", func(t *testing.T) {
		gone := notify("gone@example.com", thunderdome.ItemEmailMaxAttempts-1, "1 hour", "")
		_, err := d.DB.Exec(`UPDATE thunderdome.notification SET reference_id = gen_random_uuid(),
			email_last_error = '' WHERE id = $1`, gone)
		require.NoError(t, err)

		assert.NotContains(t, claimItems(), gone)
		assert.NotContains(t, deliveryRecipients(t, list()), "gone@example.com")
	})

	t.Run("discarding keeps the notification", func(t *testing.T) {
		require.NoError(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueNotification, failed))

		assert.NotContains(t, deliveryRecipients(t, list()), "failed@example.com")
		var kept int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.notification WHERE id = $1`, failed).Scan(&kept))
		assert.Equal(t, 1, kept)
		assert.ErrorIs(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueNotification, failed),
			thunderdome.ErrDeliveryNotFound)
	})
}

func TestFeedbackDelivery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &feedback.Service{DB: d.DB, Logger: d.Logger}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	_, err := d.DB.Exec(`INSERT INTO thunderdome.feedback_portal (project_id, enabled, slug) VALUES ($1, TRUE, 'ideas')`,
		f.teamProject)
	require.NoError(t, err)
	postID := insert(`INSERT INTO thunderdome.feedback_post (project_id, title) VALUES ($1, 'Idea') RETURNING id`,
		f.teamProject)
	email := func(recipient string, attempts int, sent bool) string {
		return insert(`INSERT INTO thunderdome.feedback_notification
			(post_id, email, token, status, attempts, last_error, last_attempt_at, sent_at)
			VALUES ($1, $2, 'secret-token', 'planned', $3::int, CASE WHEN $3::int > 0 THEN 'refused' END,
				CASE WHEN $3::int > 0 THEN NOW() - INTERVAL '1 day' END, CASE WHEN $4 THEN NOW() END)
			RETURNING id`, postID, recipient, attempts, sent)
	}
	failed := email("failed@example.com", thunderdome.FeedbackEmailMaxAttempts, false)
	email("pending@example.com", 0, false)
	email("sent@example.com", 1, true)

	list := func() []*thunderdome.DeliveryItem {
		items, _, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueFeedback, 10, 0)
		require.NoError(t, err)

		return items
	}
	claim := func() []string {
		claimed, err := queue.ClaimFeedbackEmails(ctx, thunderdome.FeedbackEmailMaxAttempts, time.Hour, 10)
		require.NoError(t, err)
		ids := make([]string, 0, len(claimed))
		for _, c := range claimed {
			ids = append(ids, c.ID)
		}

		return ids
	}

	t.Run("lists the unsent, failed first", func(t *testing.T) {
		summary, err := deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueFeedback})
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.DeliveryQueueSummary{
			{Queue: thunderdome.DeliveryQueueFeedback, Pending: 1, Failed: 1},
		}, summary)

		items := list()
		require.Equal(t, []string{"failed@example.com", "pending@example.com"}, deliveryRecipients(t, items))
		assert.Equal(t, "planned", items[0].Type)
	})

	t.Run("a retry is picked up by the sender", func(t *testing.T) {
		claim() // the pending one
		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueFeedback, failed))
		assert.Equal(t, []string{failed}, claim())
	})

	t.Run("a retry while the sender holds it does not send it twice", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.feedback_notification SET attempts = $2, last_attempt_at = NOW()
			WHERE id = $1`, failed, thunderdome.FeedbackEmailMaxAttempts)
		require.NoError(t, err)

		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueFeedback, failed))
		assert.Empty(t, claim())
	})

	t.Run("a discarded email is kept and no longer sent", func(t *testing.T) {
		id := email("discarded@example.com", 0, false)
		require.NoError(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueFeedback, id))

		assert.Empty(t, claim())
		assert.NotContains(t, deliveryRecipients(t, list()), "discarded@example.com")
		var kept int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.feedback_notification WHERE id = $1`, id).Scan(&kept))
		assert.Equal(t, 1, kept)
	})
}

func TestWebhookDelivery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &workitem.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "test-aes-key"}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	webhook, err := queue.CreateProjectWebhook(ctx, f.teamProject, insertUser(t, d),
		"https://hooks.example.com/services/path-secret", []string{thunderdome.WebhookEventItemCreated})
	require.NoError(t, err)
	queued := func(attempts int, set string) string {
		id := insert(`INSERT INTO thunderdome.project_webhook_delivery (webhook_id, event, payload, attempts)
			VALUES ($1, 'ping', '{}', $2) RETURNING id`, webhook.ID, attempts)
		if set != "" {
			_, err := d.DB.Exec(`UPDATE thunderdome.project_webhook_delivery SET `+set+` WHERE id = $1`, id)
			require.NoError(t, err)
		}

		return id
	}
	failed := queued(8, `failed_at = NOW(), last_status = 500, last_error = 'HTTP 500'`)
	pending := queued(0, `next_attempt_at = NOW() + INTERVAL '1 hour'`)
	queued(1, `delivered_at = NOW()`)

	list := func() []*thunderdome.DeliveryItem {
		items, _, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueWebhook, 10, 0)
		require.NoError(t, err)

		return items
	}
	claim := func() []string {
		claimed, err := queue.WebhookDeliveryClaim(ctx, time.Minute, 10)
		require.NoError(t, err)
		ids := make([]string, 0, len(claimed))
		for _, c := range claimed {
			ids = append(ids, c.ID)
		}

		return ids
	}

	t.Run("lists the undelivered, failed first", func(t *testing.T) {
		summary, err := deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueWebhook})
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.DeliveryQueueSummary{
			{Queue: thunderdome.DeliveryQueueWebhook, Pending: 1, Failed: 1},
		}, summary)

		items := list()
		require.Len(t, items, 2)
		assert.Equal(t, failed, items[0].ID)
		assert.True(t, items[0].Failed)
		assert.Equal(t, "hooks.example.com", items[0].Recipient)
		assert.Equal(t, "project", items[0].OwnerType)
		assert.NotEmpty(t, items[0].Owner)
		assert.Equal(t, 500, items[0].Status)
		assert.Nil(t, items[0].NextAttemptDate)
		assert.Equal(t, pending, items[1].ID)
		assert.NotNil(t, items[1].NextAttemptDate)
	})

	t.Run("a retry is picked up by the sender", func(t *testing.T) {
		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueWebhook, failed))
		assert.Equal(t, []string{failed}, claim())
	})

	t.Run("a retry while the sender holds it does not send it twice", func(t *testing.T) {
		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueWebhook, failed))
		assert.Empty(t, claim())
	})

	t.Run("says when the webhook is turned off", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_webhook SET active = FALSE WHERE id = $1`, webhook.ID)
		require.NoError(t, err)

		for _, item := range list() {
			assert.Equal(t, thunderdome.DeliveryStateHeld, item.State)
		}
	})

	t.Run("discarding keeps it in the webhook's log", func(t *testing.T) {
		require.NoError(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueWebhook, pending))

		require.Len(t, list(), 1)
		var kept bool
		require.NoError(t, d.DB.QueryRow(`SELECT failed_at IS NOT NULL
			FROM thunderdome.project_webhook_delivery WHERE id = $1`, pending).Scan(&kept))
		assert.True(t, kept)
		assert.ErrorIs(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueWebhook, pending),
			thunderdome.ErrDeliveryNotFound)
	})
}

func TestIntegrationJobDelivery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &integration.Service{DB: d.DB, Logger: d.Logger}
	deliveries := &delivery.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	userID := insertUser(t, d)
	gameID := insert(`INSERT INTO thunderdome.poker (name) VALUES ('sprint planning') RETURNING id`)

	job := func(state string, lease string) string {
		storyID := insert(`INSERT INTO thunderdome.poker_story (poker_id, name, position)
			VALUES ($1, 'story', (SELECT COUNT(*) FROM thunderdome.poker_story)) RETURNING id`,
			gameID)
		insert(`INSERT INTO thunderdome.external_link
			(provider, base_url, external_id, external_key, url, origin, poker_story_id)
			VALUES ('jira', 'https://acme.example.com/jira', $1::text, 'A-1', 'https://acme.example.com/A-1',
				'imported', $1::uuid) RETURNING id`, storyID)

		return insert(`INSERT INTO thunderdome.integration_job
			(kind, poker_story_id, user_id, payload, state, attempts, lease_until)
			VALUES ('poker_estimate', $1, $2, '{}', $3, 3, NOW() + NULLIF($4, '')::interval) RETURNING id`,
			storyID, userID, state, lease)
	}
	failed := job(thunderdome.JobStateFailed, "")
	running := job(thunderdome.JobStateRunning, "1 hour")
	job(thunderdome.JobStateSent, "")
	job(thunderdome.JobStateSkipped, "")

	list := func() []*thunderdome.DeliveryItem {
		items, _, err := deliveries.DeliveryList(ctx, thunderdome.DeliveryQueueIntegration, 10, 0)
		require.NoError(t, err)

		return items
	}

	t.Run("lists the unsent, failed first", func(t *testing.T) {
		summary, err := deliveries.DeliverySummary(ctx, []string{thunderdome.DeliveryQueueIntegration})
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.DeliveryQueueSummary{
			{Queue: thunderdome.DeliveryQueueIntegration, Pending: 1, Failed: 1},
		}, summary)

		items := list()
		require.Len(t, items, 2)
		assert.Equal(t, failed, items[0].ID)
		assert.Equal(t, "acme.example.com", items[0].Recipient)
		assert.Equal(t, "jira", items[0].Provider)
		assert.Equal(t, "sprint planning", items[0].Owner)
		assert.Equal(t, "game", items[0].OwnerType)
		assert.Equal(t, running, items[1].ID)
		assert.Equal(t, thunderdome.DeliveryStateRunning, items[1].State)
	})

	t.Run("a running job is left alone", func(t *testing.T) {
		assert.ErrorIs(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueIntegration, running),
			thunderdome.ErrDeliveryRunning)
		assert.ErrorIs(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueIntegration, running),
			thunderdome.ErrDeliveryRunning)
		_, ok, err := queue.Claim(ctx, time.Hour)
		require.NoError(t, err)
		assert.False(t, ok)
	})

	t.Run("a retry is picked up by the sender", func(t *testing.T) {
		require.NoError(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueIntegration, failed))

		claimed, ok, err := queue.Claim(ctx, time.Hour)
		require.NoError(t, err)
		require.True(t, ok)
		assert.Equal(t, failed, claimed.ID)
		assert.Equal(t, 1, claimed.Attempts)
	})

	t.Run("an abandoned run can be discarded", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.integration_job SET lease_until = NOW() - INTERVAL '1 minute'
			WHERE id = $1`, running)
		require.NoError(t, err)

		require.NoError(t, deliveries.DeliveryDiscard(ctx, thunderdome.DeliveryQueueIntegration, running))

		require.Len(t, list(), 1)
		var state, reason string
		require.NoError(t, d.DB.QueryRow(`SELECT state, reason FROM thunderdome.integration_job WHERE id = $1`,
			running).Scan(&state, &reason))
		assert.Equal(t, thunderdome.JobStateSkipped, state)
		assert.Equal(t, thunderdome.SendReasonDiscarded, reason)
		assert.ErrorIs(t, deliveries.DeliveryRetry(ctx, thunderdome.DeliveryQueueIntegration, running),
			thunderdome.ErrDeliveryNotFound)
	})
}
