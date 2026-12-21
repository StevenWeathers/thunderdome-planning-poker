package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/delivery"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/invitecode"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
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
