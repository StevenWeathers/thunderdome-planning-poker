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
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestEmailRetryQueue(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	queue := &emailretry.Service{DB: d.DB, Logger: d.Logger}
	when := time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC)

	claim := func() []thunderdome.QueuedEmail {
		claimed, err := queue.EmailRetryClaim(ctx, 2, time.Hour, 10)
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

	require.NoError(t, queue.EmailRetrySent(ctx, claimed[0].ID))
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
