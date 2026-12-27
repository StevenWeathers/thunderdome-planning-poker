package db_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestReleaseNotesEmailsAndWebhook(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), AESHashKey: "test-aes-key",
	}
	portals := &feedback.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy(), NotifyByEmail: true,
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	project := f.teamProject

	release, err := items.CreateRelease(ctx, project, author, thunderdome.ReleaseInput{Name: "1.0"})
	require.NoError(t, err)
	_, err = items.SaveReleaseNotes(ctx, project, release.ID, author,
		thunderdome.ReleaseNotesInput{Title: "Spring", Body: "<p>Faster</p>"})
	require.NoError(t, err)
	ship := func(publish bool) error {
		return items.ShipRelease(ctx, project, release.ID, author, thunderdome.ReleaseUnfinishedKeep, "", publish)
	}

	t.Run("releasing and publishing is all or nothing", func(t *testing.T) {
		assert.ErrorIs(t, ship(true), thunderdome.ErrReleaseNotesPortalOff)
		found, err := items.GetRelease(ctx, project, release.ID)
		require.NoError(t, err)
		assert.Nil(t, found.ReleasedAt)
	})

	_, err = portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: true})
	require.NoError(t, err)
	webhook, err := items.CreateProjectWebhook(ctx, project, author, "https://example.com/hook",
		[]string{thunderdome.WebhookEventReleaseNotesPublished})
	require.NoError(t, err)
	published := func() []string {
		rows, err := d.DB.Query(
			`SELECT payload FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1`, webhook.ID)
		require.NoError(t, err)
		defer rows.Close()
		titles := []string{}
		for rows.Next() {
			var raw []byte
			require.NoError(t, rows.Scan(&raw))
			var payload struct {
				Release struct{ Name, Title string }
			}
			require.NoError(t, json.Unmarshal(raw, &payload))
			titles = append(titles, payload.Release.Name+" "+payload.Release.Title)
		}
		require.NoError(t, rows.Err())

		return titles
	}

	submission, err := portals.CreateFeedbackPost(ctx, project,
		thunderdome.FeedbackPostInput{Title: "Dark mode", AuthorEmail: "ana@example.com"},
		thunderdome.FeedbackVoter{Key: "a:someone1", Email: "ana@example.com"})
	require.NoError(t, err)
	_, err = portals.LinkFeedbackPost(ctx, project, submission.Post.ID,
		thunderdome.FeedbackLinkInput{ReleaseID: release.ID})
	require.NoError(t, err)

	// the emails waiting after a sync, which are then sent
	send := func() []thunderdome.QueuedFeedbackEmail {
		require.NoError(t, portals.SyncFeedbackStatuses(ctx))
		queued, err := portals.ClaimFeedbackEmails(ctx, 5, time.Hour, 50)
		require.NoError(t, err)
		for _, email := range queued {
			require.NoError(t, portals.FeedbackEmailSent(ctx, email.ID))
		}

		return queued
	}
	send()

	t.Run("the shipped email links the notes published with the release", func(t *testing.T) {
		require.NoError(t, ship(true))
		sent := send()
		require.Len(t, sent, 1)
		assert.Equal(t, thunderdome.FeedbackStatusShipped, sent[0].Status)
		assert.Equal(t, release.ID, sent[0].ReleaseNotesID)
		assert.Equal(t, []string{"1.0 Spring"}, published())
	})

	t.Run("a follower hears it shipped once, and the webhook hears of the first publish only", func(t *testing.T) {
		require.NoError(t, items.ReopenRelease(ctx, project, release.ID))
		reopened := send()
		require.Len(t, reopened, 1)
		assert.Equal(t, thunderdome.FeedbackStatusPlanned, reopened[0].Status)
		assert.Empty(t, reopened[0].ReleaseNotesID)

		require.NoError(t, ship(true))
		assert.Empty(t, send())
		assert.Len(t, published(), 1)
	})

	t.Run("without published notes the email has no link", func(t *testing.T) {
		next, err := items.CreateRelease(ctx, project, author, thunderdome.ReleaseInput{Name: "2.0"})
		require.NoError(t, err)
		other, err := portals.CreateFeedbackPost(ctx, project, thunderdome.FeedbackPostInput{Title: "Exports"},
			thunderdome.FeedbackVoter{Key: "a:someone2", Email: "bo@example.com"})
		require.NoError(t, err)
		_, err = portals.LinkFeedbackPost(ctx, project, other.Post.ID, thunderdome.FeedbackLinkInput{ReleaseID: next.ID})
		require.NoError(t, err)
		send()
		require.NoError(t, items.ShipRelease(ctx, project, next.ID, author, thunderdome.ReleaseUnfinishedKeep, "", false))

		sent := send()
		require.Len(t, sent, 1)
		assert.Empty(t, sent[0].ReleaseNotesID)
	})
}
