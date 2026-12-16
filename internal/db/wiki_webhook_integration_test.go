package db_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type queuedEvent struct {
	Event   string
	Payload map[string]any
	Waiting bool
}

func TestWikiWebhooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AppURL: "https://td.test/app",
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	scope := thunderdome.WikiScope{ProjectID: f.teamProject}
	wikiID, err := svc.EnsureWiki(ctx, scope)
	require.NoError(t, err)

	hook := func(projectID string, active bool, events ...string) string {
		return insertID(t, d,
			`INSERT INTO thunderdome.project_webhook (project_id, url, secret, secret_version, events, active)
			VALUES ($1, 'https://example.test/hook', 'secret', 1, $2, $3) RETURNING id`,
			projectID, "{"+join(events)+"}", active)
	}
	all := []string{
		thunderdome.WebhookEventWikiPageCreated, thunderdome.WebhookEventWikiPageUpdated,
		thunderdome.WebhookEventWikiPageMoved, thunderdome.WebhookEventWikiPageDeleted,
		thunderdome.WebhookEventWikiPageRestored,
	}
	listening := hook(f.teamProject, true, all...)
	onlyCreated := hook(f.teamProject, true, thunderdome.WebhookEventWikiPageCreated)
	off := hook(f.teamProject, false, all...)
	elsewhere := hook(f.orgProject, true, all...)
	itemsOnly := hook(f.teamProject, true, thunderdome.WebhookEventItemCreated)

	queued := func(webhookID string) []queuedEvent {
		rows, err := d.DB.Query(
			`SELECT event, payload::text, next_attempt_at > NOW() + INTERVAL '10 seconds'
			FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1 ORDER BY created_at, id`, webhookID)
		require.NoError(t, err)
		defer rows.Close()
		found := make([]queuedEvent, 0)
		for rows.Next() {
			var e queuedEvent
			var payload string
			require.NoError(t, rows.Scan(&e.Event, &payload, &e.Waiting))
			require.NoError(t, json.Unmarshal([]byte(payload), &e.Payload))
			found = append(found, e)
		}
		return found
	}
	events := func(webhookID string) []string {
		names := make([]string, 0)
		for _, e := range queued(webhookID) {
			names = append(names, e.Event)
		}
		return names
	}

	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plan", BodyHTML: "<p>secret body</p>"})
	require.NoError(t, err)
	other, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Notes"})
	require.NoError(t, err)

	t.Run("a created page is told to those who chose it, with no body", func(t *testing.T) {
		assert.Equal(t, []string{"wiki.page_created", "wiki.page_created"}, events(listening))
		assert.Equal(t, []string{"wiki.page_created", "wiki.page_created"}, events(onlyCreated))

		first := queued(listening)[0]
		assert.Equal(t, "wiki.page_created", first.Payload["event"])
		page := first.Payload["page"].(map[string]any)
		assert.Equal(t, pageID, page["id"])
		assert.Equal(t, "Plan", page["title"])
		assert.Nil(t, page["parentId"])
		assert.Equal(t, "https://td.test/app/projects/"+f.teamProject+"/wiki/"+pageID, page["url"])
		wikiInfo := first.Payload["wiki"].(map[string]any)
		assert.Equal(t, "project", wikiInfo["owner"])
		assert.Equal(t, f.teamProject, wikiInfo["id"])
		assert.Equal(t, f.teamProject, first.Payload["project"].(map[string]any)["id"])
		assert.Equal(t, author, first.Payload["actor"].(map[string]any)["id"])
		raw, _ := json.Marshal(first.Payload)
		assert.NotContains(t, string(raw), "secret body")
		assert.False(t, first.Waiting, "created pages are told of at once")
	})

	t.Run("an endpoint that is off, another project's, or for other events hears nothing", func(t *testing.T) {
		assert.Empty(t, queued(off))
		assert.Empty(t, queued(elsewhere))
		assert.Empty(t, queued(itemsOnly))
	})

	t.Run("a quick run of saves is told of once, with the last", func(t *testing.T) {
		for version := 1; version <= 3; version++ {
			require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, version,
				thunderdome.WikiPageInput{Title: "Plan v" + string(rune('0'+version)), Format: "rich", BodyHTML: "<p>x</p>"}))
		}
		require.NoError(t, svc.UpdatePage(ctx, wikiID, other, author, 1,
			thunderdome.WikiPageInput{Title: "Notes 2", Format: "rich"}))

		var updates []queuedEvent
		for _, e := range queued(listening) {
			if e.Event == "wiki.page_updated" {
				updates = append(updates, e)
			}
		}
		require.Len(t, updates, 2, "one for each page")
		assert.Equal(t, "Plan v3", updates[0].Payload["page"].(map[string]any)["title"])
		assert.EqualValues(t, 4, updates[0].Payload["page"].(map[string]any)["version"])
		assert.True(t, updates[0].Waiting, "updates wait for the saves that follow")
		assert.Equal(t, []string{"wiki.page_created", "wiki.page_created"}, events(onlyCreated))
	})

	t.Run("an update is told of again once the one before has been taken", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_webhook_delivery SET attempts = 1
			WHERE webhook_id = $1 AND event = 'wiki.page_updated'`, listening)
		require.NoError(t, err)

		require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 4,
			thunderdome.WikiPageInput{Title: "Plan v5", Format: "rich"}))

		count := 0
		for _, e := range queued(listening) {
			if e.Event == "wiki.page_updated" && e.Payload["page"].(map[string]any)["id"] == pageID {
				count++
			}
		}
		assert.Equal(t, 2, count)
	})

	t.Run("moves, deletes and restores are told of at once, with the parent", func(t *testing.T) {
		before := len(queued(listening))
		require.NoError(t, svc.MovePage(ctx, wikiID, other, author, &pageID, 0))
		require.NoError(t, svc.DeletePage(ctx, wikiID, other, author, true))
		require.NoError(t, svc.RestorePage(ctx, wikiID, other, author, true))

		got := queued(listening)[before:]
		require.Len(t, got, 3)
		assert.Equal(t, "wiki.page_moved", got[0].Event)
		assert.Equal(t, pageID, got[0].Payload["page"].(map[string]any)["parentId"])
		assert.Equal(t, "wiki.page_deleted", got[1].Event)
		assert.Equal(t, "wiki.page_restored", got[2].Event)
		for _, e := range got {
			assert.False(t, e.Waiting)
		}
	})

	t.Run("a clone is a created page", func(t *testing.T) {
		before := len(queued(listening))
		clone, err := svc.ClonePage(ctx, wikiID, pageID, author, "Copy", false)
		require.NoError(t, err)

		got := queued(listening)[before:]
		require.Len(t, got, 1)
		assert.Equal(t, "wiki.page_created", got[0].Event)
		assert.Equal(t, clone, got[0].Payload["page"].(map[string]any)["id"])
	})

	t.Run("a wiki of a team, department or organization tells its own endpoints only", func(t *testing.T) {
		owners := []struct {
			name   string
			column string
			id     string
			scope  thunderdome.WikiScope
			url    string
		}{
			{"team", "team_id", f.team, thunderdome.WikiScope{TeamID: f.team}, "/team/" + f.team + "/wiki"},
			{"department", "department_id", f.dept, thunderdome.WikiScope{DepartmentID: f.dept},
				"/organization/" + f.org + "/department/" + f.dept + "/wiki"},
			{"organization", "organization_id", f.org, thunderdome.WikiScope{OrganizationID: f.org},
				"/organization/" + f.org + "/wiki"},
		}
		for _, o := range owners {
			hookID := insertID(t, d,
				`INSERT INTO thunderdome.project_webhook (`+o.column+`, url, secret, secret_version, events)
				VALUES ($1, 'https://example.com/hook', 'secret', 1, $2) RETURNING id`,
				o.id, "{"+join(all)+"}")
			wikiOf, err := svc.EnsureWiki(ctx, o.scope)
			require.NoError(t, err)
			before := len(queued(listening))

			page, err := svc.CreatePage(ctx, wikiOf, author, nil,
				thunderdome.WikiPageInput{Title: "Charter", BodyHTML: "<p>private words</p>"})
			require.NoError(t, err, o.name)

			got := queued(hookID)
			require.Len(t, got, 1, o.name)
			assert.Len(t, queued(listening), before, "%s: a project's endpoint hears nothing", o.name)
			payload := got[0].Payload
			assert.Equal(t, o.id, payload[o.name].(map[string]any)["id"], o.name)
			wikiInfo := payload["wiki"].(map[string]any)
			assert.Equal(t, o.name, wikiInfo["owner"])
			assert.Equal(t, o.id, wikiInfo["id"])
			assert.Equal(t, "https://td.test/app"+o.url, wikiInfo["url"])
			assert.Equal(t, "https://td.test/app"+o.url+"/"+page, payload["page"].(map[string]any)["url"])
			assert.Equal(t, author, payload["actor"].(map[string]any)["id"])
			assert.NotContains(t, payload, "project")
			raw, _ := json.Marshal(payload)
			assert.NotContains(t, string(raw), "private words")
		}
	})
}

func join(values []string) string {
	joined := ""
	for i, value := range values {
		if i > 0 {
			joined += ","
		}
		joined += `"` + value + `"`
	}

	return joined
}
