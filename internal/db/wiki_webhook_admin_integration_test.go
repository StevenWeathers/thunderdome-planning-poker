package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiOwnerWebhooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AppURL: "https://td.test",
		AESHashKey: "test-aes-key",
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	team := thunderdome.WikiScope{TeamID: f.team}
	org := thunderdome.WikiScope{OrganizationID: f.org}
	dept := thunderdome.WikiScope{DepartmentID: f.dept}
	pageEvents := []string{thunderdome.WebhookEventWikiPageCreated, thunderdome.WebhookEventWikiPageDeleted}

	t.Run("an owner's webhooks are its own", func(t *testing.T) {
		created, err := svc.CreateWikiWebhook(ctx, team, user, "https://example.com/hook", pageEvents)
		require.NoError(t, err)
		assert.Equal(t, f.team, created.TeamID)
		assert.Empty(t, created.ProjectID)
		assert.True(t, created.Active)
		assert.Contains(t, created.Secret, "whsec_")

		listed, err := svc.ListWikiWebhooks(ctx, team)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Empty(t, listed[0].Secret, "the secret is never listed")
		other, err := svc.ListWikiWebhooks(ctx, org)
		require.NoError(t, err)
		assert.Empty(t, other)

		_, err = svc.UpdateWikiWebhook(ctx, org, created.ID, "https://example.com/other", pageEvents, true)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound, "another owner can't change it")
		assert.ErrorIs(t, svc.DeleteWikiWebhook(ctx, org, created.ID), thunderdome.ErrWebhookNotFound)
		_, err = svc.RotateWikiWebhookSecret(ctx, org, created.ID)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)
		assert.ErrorIs(t, svc.PingWikiWebhook(ctx, org, created.ID), thunderdome.ErrWebhookNotFound)

		updated, err := svc.UpdateWikiWebhook(ctx, team, created.ID, "https://example.com/other", pageEvents, false)
		require.NoError(t, err)
		assert.False(t, updated.Active)
		assert.Equal(t, "https://example.com/other", updated.URL)

		rotated, err := svc.RotateWikiWebhookSecret(ctx, team, created.ID)
		require.NoError(t, err)
		assert.NotEqual(t, created.Secret, rotated.Secret)

		require.NoError(t, svc.DeleteWikiWebhook(ctx, team, created.ID))
		listed, err = svc.ListWikiWebhooks(ctx, team)
		require.NoError(t, err)
		assert.Empty(t, listed)
	})

	t.Run("only the events of a wiki, a valid address and a limit", func(t *testing.T) {
		_, err := svc.CreateWikiWebhook(ctx, org, user, "https://example.com/hook",
			[]string{thunderdome.WebhookEventItemCreated})
		assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid, "work item events aren't a wiki's")
		_, err = svc.CreateWikiWebhook(ctx, org, user, "ftp://example.com", pageEvents)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid)
		_, err = svc.CreateWikiWebhook(ctx, org, user, "https://example.com/hook", nil)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid)

		for i := 0; i < thunderdome.MaxProjectWebhooks; i++ {
			_, err = svc.CreateWikiWebhook(ctx, dept, user, "https://example.com/hook", pageEvents)
			require.NoError(t, err)
		}
		_, err = svc.CreateWikiWebhook(ctx, dept, user, "https://example.com/hook", pageEvents)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookLimitReached)
	})

	t.Run("deliveries are listed, tried again and pinged for the owner", func(t *testing.T) {
		hook, err := svc.CreateWikiWebhook(ctx, org, user, "https://example.com/hook", pageEvents)
		require.NoError(t, err)
		require.NoError(t, svc.PingWikiWebhook(ctx, org, hook.ID))

		deliveries, count, err := svc.ListWikiWebhookDeliveries(ctx, org, hook.ID, 10, 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		assert.Equal(t, thunderdome.WebhookEventPing, deliveries[0].Event)
		_, _, err = svc.ListWikiWebhookDeliveries(ctx, team, hook.ID, 10, 0)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)

		assert.ErrorIs(t, svc.RedeliverWikiWebhook(ctx, team, hook.ID, deliveries[0].ID),
			thunderdome.ErrWebhookDeliveryNotFound)
		require.NoError(t, svc.RedeliverWikiWebhook(ctx, org, hook.ID, deliveries[0].ID))
		_, count, err = svc.ListWikiWebhookDeliveries(ctx, org, hook.ID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
	})
}

// the sender takes what a team, department or organization queued once it is subscribed
func TestWikiOwnerWebhookDeliveriesNeedSubscription(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, AppURL: "https://td.test", AESHashKey: "test-aes-key"}
	items := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AESHashKey: "test-aes-key",
		SubscriptionsEnabled: true,
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	events := []string{thunderdome.WebhookEventWikiPageCreated}

	scopes := map[string]thunderdome.WikiScope{
		"team": {TeamID: f.team}, "department": {DepartmentID: f.dept}, "organization": {OrganizationID: f.org},
	}
	for name, scope := range scopes {
		hook, err := svc.CreateWikiWebhook(ctx, scope, user, "https://example.com/hook", events)
		require.NoError(t, err, name)
		require.NoError(t, svc.PingWikiWebhook(ctx, scope, hook.ID), name)
	}

	queue, err := items.WebhookDeliveryClaim(ctx, time.Minute, 10)
	require.NoError(t, err)
	assert.Empty(t, queue, "nothing is sent while the organization has no subscription")

	// an organization's subscription covers its departments and their teams
	_, err = d.DB.Exec(`INSERT INTO thunderdome.subscription (user_id, organization_id, customer_id, subscription_id,
		active, expires) VALUES ($1, $2, 'cus', 'sub', TRUE, NOW() + INTERVAL '1 day')`, user, f.org)
	require.NoError(t, err)

	queue, err = items.WebhookDeliveryClaim(ctx, time.Minute, 10)
	require.NoError(t, err)
	assert.Len(t, queue, len(scopes))
	for _, q := range queue {
		assert.Equal(t, thunderdome.WebhookEventPing, q.Event)
		assert.Equal(t, "https://example.com/hook", q.URL)
		assert.Contains(t, q.Secret, "whsec_")
	}
}
