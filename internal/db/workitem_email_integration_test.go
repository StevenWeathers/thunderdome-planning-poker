package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemEmailNotifications(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	member := func(name string, email string, verified bool) string {
		id := insertID(t, d,
			`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ($1, NULLIF($2, ''), 'REGISTERED', $3)
			RETURNING id`, name, email, verified)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)

		return id
	}
	author := member("Author", "author@example.com", true)
	verified := member("Verified", "verified@example.com", true)
	unverified := member("Unverified", "unverified@example.com", false)
	noEmail := member("NoEmail", "", true)
	optedOut := member("OptedOut", "out@example.com", true)
	require.NoError(t, notifications.SetItemEmailPreferences(ctx, optedOut,
		thunderdome.ItemEmailPreferences{Assigned: false, Mentioned: true, Watched: true, Replies: true}))

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	in := thunderdome.ItemInput{
		Title: "Story", TypeID: findLookup(lookups.Types, "story").ID, ActorID: author,
		AssigneeIDs: []string{verified, unverified, noEmail, optedOut},
	}
	require.NoError(t, in.Normalize())
	item, err := items.CreateItem(ctx, f.teamProject, author, in)
	require.NoError(t, err)

	t.Run("preferences default to everything and can be saved", func(t *testing.T) {
		prefs, err := notifications.GetItemEmailPreferences(ctx, verified)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ItemEmailPreferences{Assigned: true, Mentioned: true, Watched: true, Replies: true, Roadmaps: true,
			Wiki: true, WikiAutoWatch: true, Retros: true, SprintReviews: true, Digests: true}, prefs)

		prefs, err = notifications.GetItemEmailPreferences(ctx, optedOut)
		require.NoError(t, err)
		assert.False(t, prefs.Assigned)
	})

	t.Run("only those who verified an email and want it are emailed", func(t *testing.T) {
		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		assert.Equal(t, "verified@example.com", queued[0].UserEmail)
		assert.Equal(t, thunderdome.NotificationTypeItemAssigned, queued[0].Type)
		assert.Equal(t, item.ID, queued[0].ItemID)
		assert.Equal(t, item.ItemKey, queued[0].ItemKey)
		assert.Equal(t, "Author", queued[0].Actor)

		again, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, again, "a claimed email waits out its retry delay")
	})

	t.Run("failing keeps it for another try, sending ends it", func(t *testing.T) {
		exec(`UPDATE thunderdome.notification SET email_last_attempt_date = NOW() - INTERVAL '1 hour'
			WHERE user_id = $1`, verified)
		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		require.NoError(t, notifications.ItemEmailFailed(ctx, queued[0].ID, "smtp down"))
		require.NoError(t, notifications.ItemEmailSent(ctx, queued[0].ID))

		exec(`UPDATE thunderdome.notification SET email_last_attempt_date = NULL`)
		queued, err = notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, queued)
	})

	t.Run("an old or read notification is not emailed", func(t *testing.T) {
		exec(`UPDATE thunderdome.notification SET email_pending = true, email_attempts = 0, created_date = NOW() - INTERVAL '2 days'
			WHERE user_id = $1`, verified)
		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, queued)

		exec(`UPDATE thunderdome.notification SET created_date = NOW(), read_date = NOW() WHERE user_id = $1`, verified)
		queued, err = notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, queued)
	})
}
