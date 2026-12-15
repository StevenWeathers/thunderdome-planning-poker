package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiWatch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
	user := func(name string, member bool) string {
		id := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
		if member {
			exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		}
		return id
	}
	author, editor, watcher, parentWatcher, outsider := user("author", true), user("editor", true),
		user("watcher", true), user("parentwatcher", true), user("outsider", false)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)

	listed := func(id string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)
		return result
	}
	types := func(id string) []string {
		found := make([]string, 0)
		for _, n := range listed(id) {
			found = append(found, n.Type)
		}
		return found
	}
	watch := func(page string, user string, children bool) {
		require.NoError(t, svc.SetPageWatch(ctx, user, user, page,
			thunderdome.WikiPageWatch{Watching: true, IncludeChildren: children}))
	}
	watching := func(user string) []string {
		pages, err := svc.ListWatchedPages(ctx, user, user)
		require.NoError(t, err)
		titles := make([]string, 0, len(pages))
		for _, page := range pages {
			titles = append(titles, page.Title)
		}
		return titles
	}
	forget := func() { exec(`DELETE FROM thunderdome.notification`) }

	parent, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Parent"})
	require.NoError(t, err)
	child, err := svc.CreatePage(ctx, wikiID, author, &parent, thunderdome.WikiPageInput{Title: "Child"})
	require.NoError(t, err)

	t.Run("writing a page starts watching it, and stopping is kept", func(t *testing.T) {
		assert.Equal(t, []string{"Child", "Parent"}, watching(author))

		require.NoError(t, svc.SetPageWatch(ctx, author, author, parent, thunderdome.WikiPageWatch{}))
		require.NoError(t, svc.UpdatePage(ctx, wikiID, parent, author, 1, thunderdome.WikiPageInput{Title: "Parent"}))
		assert.Equal(t, []string{"Child"}, watching(author))
		require.NoError(t, svc.SetPageWatch(ctx, author, author, child, thunderdome.WikiPageWatch{}))
		assert.Empty(t, watching(author))
	})

	t.Run("a setting turns watching by default off", func(t *testing.T) {
		quiet := user("quiet", true)
		require.NoError(t, notifications.SetItemEmailPreferences(ctx, quiet, thunderdome.ItemEmailPreferences{}))
		_, err := svc.CreatePage(ctx, wikiID, quiet, nil, thunderdome.WikiPageInput{Title: "Quiet"})
		require.NoError(t, err)
		assert.Empty(t, watching(quiet))
	})

	t.Run("watchers are told of a save, never the one who made it", func(t *testing.T) {
		forget()
		watch(parent, watcher, false)
		watch(parent, editor, false)
		require.NoError(t, svc.UpdatePage(ctx, wikiID, parent, editor, 2, thunderdome.WikiPageInput{Title: "Parent"}))

		assert.Equal(t, []string{thunderdome.NotificationTypeWikiPageUpdated}, types(watcher))
		assert.Equal(t, "Parent", listed(watcher)[0].Data["name"])
		assert.Empty(t, listed(editor))
		assert.Empty(t, listed(author))

		// a second save replaces the notice instead of adding one
		require.NoError(t, svc.UpdatePage(ctx, wikiID, parent, editor, 3, thunderdome.WikiPageInput{Title: "Parent"}))
		assert.Len(t, listed(watcher), 1)
	})

	t.Run("saves are emailed once the page has been quiet, a comment at once", func(t *testing.T) {
		forget()
		require.NoError(t, svc.UpdatePage(ctx, wikiID, parent, editor, 4, thunderdome.WikiPageInput{Title: "Parent"}))
		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, queued)

		exec(`UPDATE thunderdome.notification SET created_date = NOW() - INTERVAL '6 minutes'`)
		queued, err = notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		assert.Equal(t, thunderdome.NotificationTypeWikiPageUpdated, queued[0].Type)
		assert.Equal(t, "watcher@example.com", queued[0].UserEmail)
		assert.Equal(t, "Parent", queued[0].PageTitle)

		// those who chose not to be emailed about wiki pages are not
		forget()
		require.NoError(t, notifications.SetItemEmailPreferences(ctx, watcher,
			thunderdome.ItemEmailPreferences{Assigned: true, Mentioned: true, Watched: true, Replies: true,
				Roadmaps: true, WikiAutoWatch: true, Retros: true}))
		require.NoError(t, svc.AddComment(ctx, wikiID, parent, editor, "<p>again</p>", ""))
		queued, err = notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, queued)
		assert.Len(t, listed(watcher), 1)
	})

	t.Run("a watched page with its children tells of the pages under it", func(t *testing.T) {
		forget()
		watch(parent, parentWatcher, true)
		require.NoError(t, svc.UpdatePage(ctx, wikiID, child, editor, 1, thunderdome.WikiPageInput{Title: "Child"}))

		assert.Equal(t, []string{thunderdome.NotificationTypeWikiPageUpdated}, types(parentWatcher))
		assert.Empty(t, listed(watcher))

		forget()
		watch(parent, parentWatcher, false)
		require.NoError(t, svc.UpdatePage(ctx, wikiID, child, editor, 2, thunderdome.WikiPageInput{Title: "Child"}))
		assert.Empty(t, listed(parentWatcher))
	})

	t.Run("comments and moves are told, a page left where it is isn't", func(t *testing.T) {
		forget()
		require.NoError(t, svc.AddComment(ctx, wikiID, parent, editor, "<p>hello</p>", ""))
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiPageCommented}, types(watcher))

		forget()
		require.NoError(t, svc.MovePage(ctx, wikiID, parent, editor, nil, 0))
		assert.Empty(t, listed(watcher))
		require.NoError(t, svc.MovePage(ctx, wikiID, child, editor, nil, 0))
		watch(child, watcher, false)
		require.NoError(t, svc.MovePage(ctx, wikiID, child, editor, &parent, 0))
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiPageMoved}, types(watcher))
	})

	t.Run("a deleted page is told to those who watched it", func(t *testing.T) {
		forget()
		require.NoError(t, svc.DeletePage(ctx, wikiID, parent, editor, true))
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiPageDeleted}, types(watcher))
		assert.Empty(t, listed(editor))
	})

	t.Run("no one hears of pages they can't read", func(t *testing.T) {
		forget()
		page, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Private"})
		require.NoError(t, err)
		exec(`INSERT INTO thunderdome.wiki_page_watcher (page_id, user_id) VALUES ($1, $2)`, page, outsider)
		require.NoError(t, svc.UpdatePage(ctx, wikiID, page, editor, 1, thunderdome.WikiPageInput{Title: "Private"}))
		assert.Empty(t, listed(outsider))
	})

	t.Run("watching needs a page the person can read", func(t *testing.T) {
		err := svc.SetPageWatch(ctx, watcher, watcher, "00000000-0000-0000-0000-000000000000",
			thunderdome.WikiPageWatch{Watching: true})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		page, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Locked"})
		require.NoError(t, err)
		err = svc.SetPageWatch(ctx, outsider, outsider, page, thunderdome.WikiPageWatch{Watching: true})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
	})
}
