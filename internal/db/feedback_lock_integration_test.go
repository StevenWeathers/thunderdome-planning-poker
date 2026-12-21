package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/publiclink"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestFeedbackPortalLock checks an admin's lock on a feedback portal against the database.
func TestFeedbackPortalLock(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	portals := &feedback.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy(), NotifyByEmail: true,
	}
	links := &publiclink.Service{DB: d.DB}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type, email, verified)
			VALUES ($1, 'REGISTERED', $2, TRUE) RETURNING id`, name, name+"@example.com")
	}
	admin, projectAdmin, member := user("admin"), user("projectadmin"), user("member")
	project := f.teamProject
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`,
		project, projectAdmin, member)

	input := thunderdome.FeedbackPortalInput{Enabled: true, Title: "Ideas", RequireLogin: true}
	portal, err := portals.SaveFeedbackPortal(ctx, project, input)
	require.NoError(t, err)
	voter := thunderdome.FeedbackVoter{Key: "a:someone1", Email: "follower@example.com"}
	submission, err := portals.CreateFeedbackPost(ctx, project, thunderdome.FeedbackPostInput{Title: "Dark mode"}, voter)
	require.NoError(t, err)
	postID := submission.Post.ID

	claim := func() []thunderdome.QueuedFeedbackEmail {
		t.Helper()
		queued, err := portals.ClaimFeedbackEmails(ctx, 3, time.Minute, 10)
		require.NoError(t, err)

		return queued
	}
	setStatus := func(status string) {
		t.Helper()
		_, err := portals.UpdateFeedbackPost(ctx, project, postID, thunderdome.FeedbackPostPatch{Status: &status})
		require.NoError(t, err)
	}
	listPortals := func() []*thunderdome.PublicLink {
		t.Helper()
		items, count, err := links.ListPublicLinks(ctx,
			thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkFeedbackPortal}, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, len(items), count)

		return items
	}

	// queued before the lock, and held while it lasts
	setStatus(thunderdome.FeedbackStatusPlanned)

	t.Run("lists an enabled portal", func(t *testing.T) {
		items := listPortals()
		require.Len(t, items, 1)
		assert.Equal(t, thunderdome.PublicLink{
			Type: thunderdome.PublicLinkFeedbackPortal, ID: project, Name: "team",
			OwnerType: thunderdome.PublicLinkOwnerTeam, OwnerName: "integration", Token: portal.Slug,
			Portal: &thunderdome.PublicLinkPortal{Title: "Ideas", RequireLogin: true, Moderated: false, Posts: 1},
		}, *items[0])
	})

	require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkFeedbackPortal, project, admin, "spam"))

	t.Run("a locked portal is as if it didn't exist", func(t *testing.T) {
		_, err := portals.FeedbackPortalProject(ctx, portal.Slug)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
		_, err = portals.GetPublicFeedbackPortal(ctx, project)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
		_, err = portals.FeedbackPortalRequiresLogin(ctx, project)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
		_, err = portals.CreateFeedbackPost(ctx, project, thunderdome.FeedbackPostInput{Title: "More"}, voter)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
		// a vote that was under way when it was locked
		_, err = portals.VoteFeedbackPost(ctx, project, postID, thunderdome.FeedbackVoter{Key: "a:someone2"})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
		_, err = portals.RemoveFeedbackVote(ctx, project, postID, voter.Key)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
	})

	t.Run("no status emails go to followers", func(t *testing.T) {
		assert.Empty(t, claim(), "one queued before")
		setStatus(thunderdome.FeedbackStatusShipped)
		var queued int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.feedback_notification WHERE post_id = $1`, postID).Scan(&queued))
		assert.Equal(t, 1, queued, "none is queued while locked")
	})

	t.Run("the project sees why and can't turn it back on", func(t *testing.T) {
		got, err := portals.GetFeedbackPortal(ctx, project)
		require.NoError(t, err)
		require.NotNil(t, got.Lock)
		assert.Equal(t, "spam", got.Lock.Reason)
		assert.True(t, got.Enabled, "the lock is apart from enabled")

		edited, err := portals.SaveFeedbackPortal(ctx, project,
			thunderdome.FeedbackPortalInput{Enabled: true, Moderate: true})
		require.NoError(t, err, "other settings can change")
		assert.NotNil(t, edited.Lock)

		off, err := portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: false})
		require.NoError(t, err)
		assert.False(t, off.Enabled)
		_, err = portals.SaveFeedbackPortal(ctx, project, input)
		assert.ErrorIs(t, err, thunderdome.ErrPublicLinkLocked)

		items := listPortals()
		require.Len(t, items, 1, "listed while locked though off")
		require.NotNil(t, items[0].Lock)
		assert.Equal(t, "spam", items[0].Lock.Reason)
	})

	t.Run("project admins are told", func(t *testing.T) {
		notice, err := notifications.NotifyPublicLinkLocked(ctx, thunderdome.PublicLinkFeedbackPortal, project, admin)
		require.NoError(t, err)
		assert.Equal(t, "team", notice.Name)
		ids := make([]string, 0)
		for _, user := range notice.Recipients {
			ids = append(ids, user.ID)
		}
		assert.Equal(t, []string{projectAdmin}, ids)
	})

	t.Run("unsubscribe links keep working", func(t *testing.T) {
		exec(`INSERT INTO thunderdome.feedback_subscriber (post_id, email, token) VALUES ($1, $2, $3)`,
			postID, "other@example.com", "0123456789012345678901234567890123456789012")
		require.NoError(t, portals.UnsubscribeFeedback(ctx, "0123456789012345678901234567890123456789012"))
	})

	t.Run("unlocking lets it be served again", func(t *testing.T) {
		require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkFeedbackPortal, project))
		assert.Empty(t, listPortals(), "off and unlocked isn't listed")
		_, err := portals.SaveFeedbackPortal(ctx, project, input)
		require.NoError(t, err)
		_, err = portals.FeedbackPortalProject(ctx, portal.Slug)
		require.NoError(t, err)
		assert.Len(t, claim(), 1)
	})

	t.Run("a project without a portal has nothing to lock", func(t *testing.T) {
		err := links.LockPublicLink(ctx, thunderdome.PublicLinkFeedbackPortal, f.orgProject, admin, "spam")
		assert.ErrorIs(t, err, thunderdome.ErrPublicLinkNotFound)
	})
}
