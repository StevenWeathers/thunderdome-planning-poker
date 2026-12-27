package db_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectWebhooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AESHashKey: "test-aes-key",
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	taskType := findLookup(lookups.Types, "task").ID
	doneStatus := findLookup(lookups.Statuses, "done").ID

	// what was queued for an endpoint, oldest first
	queued := func(webhookID string) []map[string]any {
		rows, err := d.DB.Query(
			`SELECT payload FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1 ORDER BY created_at, id`,
			webhookID)
		require.NoError(t, err)
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var raw []byte
			require.NoError(t, rows.Scan(&raw))
			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			out = append(out, payload)
		}
		return out
	}
	eventsOf := func(payloads []map[string]any) []any {
		events := make([]any, 0, len(payloads))
		for _, p := range payloads {
			events = append(events, p["event"])
		}
		return events
	}

	t.Run("a project with no endpoint queues nothing", func(t *testing.T) {
		_, err := items.CreateItem(ctx, project, user, thunderdome.ItemInput{Title: "quiet", TypeID: taskType})
		require.NoError(t, err)

		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_webhook_delivery`).Scan(&count))
		assert.Equal(t, 0, count)
	})

	t.Run("the address and events are checked", func(t *testing.T) {
		for _, url := range []string{"", "ftp://example.com/hook", "not a url", "https://user:pass@example.com/", "/relative"} {
			_, err := items.CreateProjectWebhook(ctx, project, user, url, []string{thunderdome.WebhookEventItemCreated})
			assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid, url)
		}
		_, err := items.CreateProjectWebhook(ctx, project, user, "https://example.com/hook", nil)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid)
		_, err = items.CreateProjectWebhook(ctx, project, user, "https://example.com/hook", []string{"item.exploded"})
		assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid)
	})

	all, err := items.CreateProjectWebhook(ctx, project, user, "https://example.com/all", thunderdome.WebhookEvents)
	require.NoError(t, err)
	assert.NotEmpty(t, all.Secret)
	assert.True(t, all.Active)
	listed, err := items.ListProjectWebhooks(ctx, project)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Empty(t, listed[0].Secret, "the secret is shown once")

	onlyDeleted, err := items.CreateProjectWebhook(ctx, project, user, "https://example.com/deleted",
		[]string{thunderdome.WebhookEventItemDeleted})
	require.NoError(t, err)
	off, err := items.CreateProjectWebhook(ctx, project, user, "https://example.com/off", thunderdome.WebhookEvents)
	require.NoError(t, err)
	off, err = items.UpdateProjectWebhook(ctx, project, off.ID, off.URL, off.Events, false)
	require.NoError(t, err)
	assert.False(t, off.Active)

	var item *thunderdome.Item
	t.Run("what happens to items is queued for the endpoints that want it", func(t *testing.T) {
		item, err = items.CreateItem(ctx, project, user, thunderdome.ItemInput{Title: "first", TypeID: taskType})
		require.NoError(t, err)

		_, err = items.UpdateItem(ctx, project, item.ID, thunderdome.ItemInput{
			Title: "renamed", TypeID: taskType, StatusID: item.StatusID, ActorID: user,
		})
		require.NoError(t, err)

		require.NoError(t, items.MoveItem(ctx, project, item.ID, user, doneStatus, "", ""))
		_, err = items.CreateItemComment(ctx, project, item.ID, user, "", "looks good")
		require.NoError(t, err)

		payloads := queued(all.ID)
		assert.Equal(t, []any{"item.created", "item.updated", "item.status_changed", "item.commented"}, eventsOf(payloads))

		created := payloads[0]
		assert.Equal(t, item.ItemKey, created["item"].(map[string]any)["key"])
		assert.Equal(t, "TEAM", created["project"].(map[string]any)["key"])
		assert.Equal(t, user, created["actor"].(map[string]any)["id"])
		assert.NotEmpty(t, created["createdAt"])

		changes := payloads[1]["changes"].([]any)
		require.Len(t, changes, 1)
		assert.Equal(t, "title", changes[0].(map[string]any)["field"])
		assert.Equal(t, "looks good", payloads[3]["comment"].(map[string]any)["content"])

		assert.Empty(t, queued(off.ID), "an endpoint that is off gets nothing")
		assert.Empty(t, queued(onlyDeleted.ID), "an endpoint gets only what it chose")
	})

	t.Run("a deleted item is told of with what it was", func(t *testing.T) {
		require.NoError(t, items.DeleteItem(ctx, project, item.ID, user, true))

		payloads := queued(onlyDeleted.ID)
		require.Len(t, payloads, 1)
		assert.Equal(t, "item.deleted", payloads[0]["event"])
		assert.Equal(t, "renamed", payloads[0]["item"].(map[string]any)["title"])
		assert.Equal(t, "item.deleted", eventsOf(queued(all.ID))[4])
	})

	t.Run("a change that fails queues nothing", func(t *testing.T) {
		before := len(queued(all.ID))
		_, err := items.CreateItem(ctx, project, user, thunderdome.ItemInput{
			Title: "bad", TypeID: "6f1c7e0a-0000-4000-8000-000000000001",
		})
		require.Error(t, err)
		assert.Len(t, queued(all.ID), before)
	})

	t.Run("sprints and releases are told of", func(t *testing.T) {
		sprint, err := items.CreateSprint(ctx, project, user,
			thunderdome.SprintInput{Name: "Sprint 1", StartDate: "2027-01-04", EndDate: "2027-01-15"})
		require.NoError(t, err)
		require.NoError(t, items.StartSprint(ctx, project, sprint.ID, "2027-01-04", "2027-01-15"))
		require.NoError(t, completeSprint(items, ctx, project, sprint.ID, user, thunderdome.SprintUnfinishedBacklog, ""))
		release, err := items.CreateRelease(ctx, project, user, thunderdome.ReleaseInput{Name: "1.0"})
		require.NoError(t, err)
		require.NoError(t, items.ShipRelease(ctx, project, release.ID, user, thunderdome.ReleaseUnfinishedKeep, "", false))

		payloads := queued(all.ID)
		events := eventsOf(payloads)
		assert.Equal(t, []any{"sprint.started", "sprint.completed", "release.released"}, events[len(events)-3:])
		started := payloads[len(payloads)-3]
		assert.Equal(t, "Sprint 1", started["sprint"].(map[string]any)["name"])
		assert.Nil(t, started["actor"])
		assert.Equal(t, "1.0", payloads[len(payloads)-1]["release"].(map[string]any)["name"])
	})

	t.Run("a project has a limited number of endpoints", func(t *testing.T) {
		other := f.soloProject
		for range thunderdome.MaxProjectWebhooks {
			_, err := items.CreateProjectWebhook(ctx, other, user, "https://example.com/n",
				[]string{thunderdome.WebhookEventItemCreated})
			require.NoError(t, err)
		}
		_, err := items.CreateProjectWebhook(ctx, other, user, "https://example.com/n",
			[]string{thunderdome.WebhookEventItemCreated})
		assert.ErrorIs(t, err, thunderdome.ErrWebhookLimitReached)
	})

	t.Run("another project's endpoint can't be reached", func(t *testing.T) {
		_, err := items.UpdateProjectWebhook(ctx, f.soloProject, all.ID, all.URL, all.Events, true)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)
		assert.ErrorIs(t, items.DeleteProjectWebhook(ctx, f.soloProject, all.ID), thunderdome.ErrWebhookNotFound)
		assert.ErrorIs(t, items.PingProjectWebhook(ctx, f.soloProject, all.ID), thunderdome.ErrWebhookNotFound)
		_, err = items.RotateProjectWebhookSecret(ctx, f.soloProject, all.ID)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)
		_, _, err = items.ListWebhookDeliveries(ctx, f.soloProject, all.ID, 10, 0)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)
	})
}

func TestProjectWebhookDeliveries(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AESHashKey: "test-aes-key",
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	hook, err := items.CreateProjectWebhook(ctx, project, user, "https://example.com/hook",
		[]string{thunderdome.WebhookEventItemCreated})
	require.NoError(t, err)
	require.NoError(t, items.PingProjectWebhook(ctx, project, hook.ID))

	claim := func() []thunderdome.QueuedWebhookDelivery {
		queue, err := items.WebhookDeliveryClaim(ctx, time.Minute, 10)
		require.NoError(t, err)
		return queue
	}

	t.Run("a delivery is claimed once, with the secret to sign it", func(t *testing.T) {
		queue := claim()
		require.Len(t, queue, 1)
		assert.Equal(t, hook.Secret, queue[0].Secret)
		assert.Equal(t, "https://example.com/hook", queue[0].URL)
		assert.Equal(t, thunderdome.WebhookEventPing, queue[0].Event)
		assert.Equal(t, 1, queue[0].Attempts)
		assert.Empty(t, claim(), "it waits while it is being tried")

		require.NoError(t, items.WebhookDeliverySent(ctx, queue[0].ID, 204))
		assert.Empty(t, claim())
		deliveries, count, err := items.ListWebhookDeliveries(ctx, project, hook.ID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		require.Len(t, deliveries, 1)
		assert.NotNil(t, deliveries[0].DeliveredAt)
		assert.Equal(t, 204, deliveries[0].LastStatus)
	})

	t.Run("a failed delivery is tried again later, until the tries run out", func(t *testing.T) {
		require.NoError(t, items.RedeliverWebhook(ctx, project, hook.ID, mustDeliveryID(t, d, hook.ID)))
		queue := claim()
		require.Len(t, queue, 1)

		require.NoError(t, items.WebhookDeliveryFailed(ctx, queue[0].ID,
			thunderdome.WebhookResult{Status: 500, Error: "HTTP 500"}))
		assert.Empty(t, claim(), "it waits before it is tried again")

		// time passes
		_, err := d.DB.Exec(`UPDATE thunderdome.project_webhook_delivery SET next_attempt_at = NOW() - INTERVAL '1 second'
			WHERE id = $1`, queue[0].ID)
		require.NoError(t, err)
		again := claim()
		require.Len(t, again, 1)
		assert.Equal(t, 2, again[0].Attempts)

		require.NoError(t, items.WebhookDeliveryFailed(ctx, again[0].ID,
			thunderdome.WebhookResult{Status: 502, Error: "HTTP 502", Final: true}))
		_, err = d.DB.Exec(`UPDATE thunderdome.project_webhook_delivery SET next_attempt_at = NOW() - INTERVAL '1 second'`)
		require.NoError(t, err)
		assert.Empty(t, claim(), "an ended delivery isn't tried again")

		webhooks, err := items.ListProjectWebhooks(ctx, project)
		require.NoError(t, err)
		assert.True(t, webhooks[0].Active, "failing for a while doesn't turn it off yet")
		assert.NotNil(t, webhooks[0].FailingSince)
	})

	t.Run("a delivery that gets through ends the failing", func(t *testing.T) {
		require.NoError(t, items.PingProjectWebhook(ctx, project, hook.ID))
		queue := claim()
		require.Len(t, queue, 1)
		require.NoError(t, items.WebhookDeliverySent(ctx, queue[0].ID, 200))

		webhooks, err := items.ListProjectWebhooks(ctx, project)
		require.NoError(t, err)
		assert.Nil(t, webhooks[0].FailingSince)
	})

	t.Run("failing for days turns the endpoint off", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_webhook SET failing_since = NOW() - INTERVAL '4 days' WHERE id = $1`,
			hook.ID)
		require.NoError(t, err)
		require.NoError(t, items.PingProjectWebhook(ctx, project, hook.ID))
		queue := claim()
		require.Len(t, queue, 1)
		require.NoError(t, items.WebhookDeliveryFailed(ctx, queue[0].ID, thunderdome.WebhookResult{Status: 500}))

		webhooks, err := items.ListProjectWebhooks(ctx, project)
		require.NoError(t, err)
		assert.False(t, webhooks[0].Active)
		assert.Equal(t, thunderdome.WebhookDisabledFailing, webhooks[0].DisabledReason)

		// turning it on again clears why it was off
		on, err := items.UpdateProjectWebhook(ctx, project, hook.ID, hook.URL, hook.Events, true)
		require.NoError(t, err)
		assert.True(t, on.Active)
		assert.Empty(t, on.DisabledReason)
		assert.Nil(t, on.FailingSince)
	})

	t.Run("a 410 turns the endpoint off at once", func(t *testing.T) {
		require.NoError(t, items.PingProjectWebhook(ctx, project, hook.ID))
		queue := claim()
		require.Len(t, queue, 1)
		require.NoError(t, items.WebhookDeliveryFailed(ctx, queue[0].ID, thunderdome.WebhookResult{Status: 410}))

		webhooks, err := items.ListProjectWebhooks(ctx, project)
		require.NoError(t, err)
		assert.False(t, webhooks[0].Active)
		assert.Equal(t, thunderdome.WebhookDisabledGone, webhooks[0].DisabledReason)
		assert.Empty(t, claim())
	})

	t.Run("a rotated secret signs what is sent after", func(t *testing.T) {
		_, err := items.UpdateProjectWebhook(ctx, project, hook.ID, hook.URL, hook.Events, true)
		require.NoError(t, err)
		rotated, err := items.RotateProjectWebhookSecret(ctx, project, hook.ID)
		require.NoError(t, err)
		assert.NotEqual(t, hook.Secret, rotated.Secret)

		require.NoError(t, items.PingProjectWebhook(ctx, project, hook.ID))
		queue := claim()
		require.Len(t, queue, 1)
		assert.Equal(t, rotated.Secret, queue[0].Secret)
	})

	t.Run("deliveries are paged and old ones removed", func(t *testing.T) {
		_, count, err := items.ListWebhookDeliveries(ctx, project, hook.ID, 2, 0)
		require.NoError(t, err)
		page, _, err := items.ListWebhookDeliveries(ctx, project, hook.ID, 2, count-1)
		require.NoError(t, err)
		assert.Len(t, page, 1)

		_, err = d.DB.Exec(`UPDATE thunderdome.project_webhook_delivery SET created_at = NOW() - INTERVAL '40 days'`)
		require.NoError(t, err)
		require.NoError(t, items.WebhookDeliveryPrune(ctx, 30*24*time.Hour))
		_, count, err = items.ListWebhookDeliveries(ctx, project, hook.ID, 2, 0)
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("deleting an endpoint removes what was waiting", func(t *testing.T) {
		require.NoError(t, items.PingProjectWebhook(ctx, project, hook.ID))
		require.NoError(t, items.DeleteProjectWebhook(ctx, project, hook.ID))
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1`,
			hook.ID).Scan(&count))
		assert.Equal(t, 0, count)
	})
}

func mustDeliveryID(t *testing.T, d *db.Service, webhookID string) string {
	t.Helper()
	var id string
	require.NoError(t, d.DB.QueryRow(
		`SELECT id FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1 ORDER BY created_at LIMIT 1`,
		webhookID).Scan(&id))

	return id
}

func TestProjectWebhookDeliveriesNeedSubscription(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AESHashKey: "test-aes-key",
		SubscriptionsEnabled: true,
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	hook, err := items.CreateProjectWebhook(ctx, f.teamProject, user, "https://example.com/hook",
		[]string{thunderdome.WebhookEventItemCreated})
	require.NoError(t, err)
	require.NoError(t, items.PingProjectWebhook(ctx, f.teamProject, hook.ID))

	// what a project queued before its subscription ended waits, and is sent when there is one again
	queue, err := items.WebhookDeliveryClaim(ctx, time.Minute, 10)
	require.NoError(t, err)
	assert.Empty(t, queue)
}
