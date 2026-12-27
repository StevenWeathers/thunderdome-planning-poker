package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPublishedReleaseNotes(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	portals := &feedback.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	project := f.teamProject
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	release, err := items.CreateRelease(ctx, project, author, thunderdome.ReleaseInput{Name: "1.0"})
	require.NoError(t, err)
	image := "11111111-1111-1111-1111-111111111111"
	save := func() {
		_, err := items.SaveReleaseNotes(ctx, project, release.ID, author, thunderdome.ReleaseNotesInput{
			Title: "Spring", Body: `<p>Faster</p><img src="/api/projects/` + project + `/images/` + image + `">`,
		})
		require.NoError(t, err)
	}
	publish := func() error {
		_, err := items.PublishReleaseNotes(ctx, project, release.ID, author)
		return err
	}
	ship := func() {
		require.NoError(t, items.ShipRelease(ctx, project, release.ID, author, thunderdome.ReleaseUnfinishedKeep, "", false))
	}
	shown := func() int {
		page, err := portals.ListPublicReleaseNotes(ctx, project, 10, 0)
		require.NoError(t, err)

		return page.Total
	}
	idea := func(title string) string {
		submission, err := portals.CreateFeedbackPost(ctx, project, thunderdome.FeedbackPostInput{Title: title},
			thunderdome.FeedbackVoter{Key: "a:someone1"})
		require.NoError(t, err)

		return submission.Post.ID
	}

	assert.ErrorIs(t, publish(), thunderdome.ErrReleaseNotesNotFound)
	save()
	assert.ErrorIs(t, publish(), thunderdome.ErrReleaseNotReleased)

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	in := thunderdome.ItemInput{
		Title: "Secret internal title", TypeID: findLookup(lookups.Types, "story").ID, ActorID: author,
		ReleaseID: &release.ID,
	}
	require.NoError(t, in.Normalize())
	item, err := items.CreateItem(ctx, project, author, in)
	require.NoError(t, err)

	ship()
	assert.ErrorIs(t, publish(), thunderdome.ErrReleaseNotesPortalOff)
	_, err = portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: true})
	require.NoError(t, err)

	byRelease, byItem := idea("Faster boards"), idea("Dark mode")
	idea("Not linked")
	_, err = portals.LinkFeedbackPost(ctx, project, byRelease, thunderdome.FeedbackLinkInput{ReleaseID: release.ID})
	require.NoError(t, err)
	_, err = portals.LinkFeedbackPost(ctx, project, byItem, thunderdome.FeedbackLinkInput{ItemID: item.ID})
	require.NoError(t, err)

	assert.Zero(t, shown(), "a draft is not public")
	draft, err := items.GetReleaseNotes(ctx, project, release.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, draft.PortalSlug)

	t.Run("published notes list their ideas, which link back", func(t *testing.T) {
		require.NoError(t, publish())

		entry, err := portals.GetPublicReleaseNotes(ctx, project, release.ID)
		require.NoError(t, err)
		assert.Equal(t, "Spring", entry.Title)
		titles := []string{}
		for _, linked := range entry.Ideas {
			titles = append(titles, linked.Title)
		}
		assert.ElementsMatch(t, []string{"Faster boards", "Dark mode"}, titles)

		portal, err := portals.GetPublicFeedbackPortal(ctx, project)
		require.NoError(t, err)
		assert.True(t, portal.HasReleaseNotes)

		_, err = portals.SaveFeedbackPortal(ctx, f.orgProject, thunderdome.FeedbackPortalInput{Enabled: true})
		require.NoError(t, err)
		quiet, err := portals.GetPublicFeedbackPortal(ctx, f.orgProject)
		require.NoError(t, err)
		assert.False(t, quiet.HasReleaseNotes, "another project's notes aren't this portal's")

		posts, err := portals.ListPublicFeedbackPosts(ctx, project, thunderdome.FeedbackPublicQuery{})
		require.NoError(t, err)
		linked := map[string]string{}
		for _, post := range posts.Posts {
			linked[post.Title] = post.ReleaseNotesID
		}
		// the story isn't done, so the idea linked to it hasn't shipped
		assert.Equal(t, map[string]string{"Faster boards": release.ID, "Dark mode": "", "Not linked": ""}, linked)

		served, err := portals.PublicReleaseNotesImage(ctx, project, image)
		require.NoError(t, err)
		assert.True(t, served)
		served, err = portals.PublicReleaseNotesImage(ctx, project, "22222222-2222-2222-2222-222222222222")
		require.NoError(t, err)
		assert.False(t, served)
	})

	t.Run("hidden while the portal is off or Releases is turned off", func(t *testing.T) {
		for name, change := range map[string]struct{ off, on string }{
			"portal off": {
				`UPDATE thunderdome.feedback_portal SET enabled = FALSE WHERE project_id = $1`,
				`UPDATE thunderdome.feedback_portal SET enabled = TRUE WHERE project_id = $1`,
			},
			"releases off": {
				`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'releases')`,
				`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`,
			},
		} {
			exec(change.off, project)
			assert.Zero(t, shown(), name)
			_, err := portals.GetPublicReleaseNotes(ctx, project, release.ID)
			assert.ErrorIs(t, err, thunderdome.ErrReleaseNotesNotFound, name)
			served, err := portals.PublicReleaseNotesImage(ctx, project, image)
			require.NoError(t, err)
			assert.False(t, served, name)
			assert.ErrorIs(t, publish(), thunderdome.ErrReleaseNotesPortalOff, name)
			exec(change.on, project)
			assert.Equal(t, 1, shown(), name)
		}
	})

	t.Run("unpublishing and reopening leave a draft", func(t *testing.T) {
		notes, err := items.UnpublishReleaseNotes(ctx, project, release.ID)
		require.NoError(t, err)
		assert.Nil(t, notes.PublishedAt)
		assert.Zero(t, shown())

		require.NoError(t, publish())
		require.NoError(t, items.ReopenRelease(ctx, project, release.ID))
		notes, err = items.GetReleaseNotes(ctx, project, release.ID)
		require.NoError(t, err)
		assert.Nil(t, notes.PublishedAt)
		assert.Equal(t, "Spring", notes.Title)
		assert.Zero(t, shown())
	})
}
