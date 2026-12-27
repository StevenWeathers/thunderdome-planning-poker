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

// TestFeedbackPortalOfAClosedProject checks that a portal goes with its project: it isn't served while the project is
// archived or has Feedback turned off.
func TestFeedbackPortalOfAClosedProject(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	portals := &feedback.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	project := f.teamProject

	portal, err := portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: true})
	require.NoError(t, err)
	voter := thunderdome.FeedbackVoter{Key: "a:someone1"}
	input := thunderdome.FeedbackPostInput{Title: "Dark mode"}
	submission, err := portals.CreateFeedbackPost(ctx, project, input, voter)
	require.NoError(t, err)
	postID := submission.Post.ID

	for name, closing := range map[string]struct{ close, reopen string }{
		"the project is archived": {
			`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`,
			`UPDATE thunderdome.project SET archived_at = NULL WHERE id = $1`,
		},
		"Feedback is turned off": {
			`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'feedback')`,
			`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			exec(closing.close, project)

			_, err := portals.FeedbackPortalProject(ctx, portal.Slug)
			assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
			_, err = portals.GetPublicFeedbackPortal(ctx, project)
			assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
			_, err = portals.FeedbackPortalRequiresLogin(ctx, project)
			assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
			// a request that found the portal just before it closed changes nothing
			_, err = portals.CreateFeedbackPost(ctx, project, input, voter)
			assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
			_, err = portals.VoteFeedbackPost(ctx, project, postID, thunderdome.FeedbackVoter{Key: "a:someone2"})
			assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
			_, err = portals.RemoveFeedbackVote(ctx, project, postID, voter.Key)
			assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)

			exec(closing.reopen, project)
			found, err := portals.FeedbackPortalProject(ctx, portal.Slug)
			require.NoError(t, err)
			assert.Equal(t, project, found, "what was posted is kept")
		})
	}
}

// TestFeedbackEmailsOfAPortalNotServed checks that followers aren't sent to a page that isn't there.
func TestFeedbackEmailsOfAPortalNotServed(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	portals := &feedback.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy(), NotifyByEmail: true,
		SubscriptionsEnabled: true,
	}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	project := f.teamProject
	exec(`INSERT INTO thunderdome.subscription
		(user_id, team_id, customer_id, subscription_id, type, expires)
		VALUES ($1, $2, 'cus', 'sub', 'team', NOW() + INTERVAL '1 day')`, insertUser(t, d), f.team)

	input := thunderdome.FeedbackPortalInput{Enabled: true}
	_, err := portals.SaveFeedbackPortal(ctx, project, input)
	require.NoError(t, err)
	submission, err := portals.CreateFeedbackPost(ctx, project, thunderdome.FeedbackPostInput{Title: "Dark mode"},
		thunderdome.FeedbackVoter{Key: "a:someone1", Email: "follower@example.com"})
	require.NoError(t, err)
	postID := submission.Post.ID

	setStatus := func(status string) {
		t.Helper()
		_, err := portals.UpdateFeedbackPost(ctx, project, postID, thunderdome.FeedbackPostPatch{Status: &status})
		require.NoError(t, err)
	}
	claimed := func() []string {
		t.Helper()
		queued, err := portals.ClaimFeedbackEmails(ctx, 3, 0, 10)
		require.NoError(t, err)
		statuses := make([]string, 0, len(queued))
		for _, q := range queued {
			statuses = append(statuses, q.Status)
			require.NoError(t, portals.FeedbackEmailSent(ctx, q.ID))
		}

		return statuses
	}

	setStatus(thunderdome.FeedbackStatusPlanned)
	assert.Equal(t, []string{thunderdome.FeedbackStatusPlanned}, claimed(), "a served portal writes")

	for name, closing := range map[string]struct{ close, reopen string }{
		"the portal is off": {
			`UPDATE thunderdome.feedback_portal SET enabled = FALSE WHERE project_id = $1`,
			`UPDATE thunderdome.feedback_portal SET enabled = TRUE WHERE project_id = $1`,
		},
		"the project is archived": {
			`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`,
			`UPDATE thunderdome.project SET archived_at = NULL WHERE id = $1`,
		},
		"the subscription lapsed": {
			`UPDATE thunderdome.subscription SET active = FALSE WHERE team_id = (SELECT team_id FROM thunderdome.project WHERE id = $1)`,
			`UPDATE thunderdome.subscription SET active = TRUE WHERE team_id = (SELECT team_id FROM thunderdome.project WHERE id = $1)`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			// one email waits from before, and one change happens while the portal isn't served
			setStatus(thunderdome.FeedbackStatusUnderReview)
			exec(closing.close, project)
			assert.Empty(t, claimed())
			setStatus(thunderdome.FeedbackStatusInProgress)

			exec(closing.reopen, project)
			assert.Empty(t, claimed(), "neither is sent once it is served again")
		})
	}
}

// TestFeedbackPostsOfAMovedItem checks that a post doesn't follow work that left its project.
func TestFeedbackPostsOfAMovedItem(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	portals := &feedback.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	_, err := portals.SaveFeedbackPortal(ctx, f.teamProject, thunderdome.FeedbackPortalInput{Enabled: true})
	require.NoError(t, err)
	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	epic, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
		Title: "Epic", TypeID: findLookup(lookups.Types, "epic").ID,
	})
	require.NoError(t, err)
	child, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
		Title: "Child", TypeID: findLookup(lookups.Types, "task").ID, ParentID: epic.ID,
	})
	require.NoError(t, err)

	// the sub-item goes along with its parent, so its post is unlinked too
	submission, err := portals.CreateFeedbackPost(ctx, f.teamProject,
		thunderdome.FeedbackPostInput{Title: "Dark mode"}, thunderdome.FeedbackVoter{Key: "a:someone1"})
	require.NoError(t, err)
	_, err = portals.LinkFeedbackPost(ctx, f.teamProject, submission.Post.ID,
		thunderdome.FeedbackLinkInput{ItemID: child.ID})
	require.NoError(t, err)

	_, err = items.MoveItemToProject(ctx, f.teamProject, epic.ID, author, f.soloProject,
		thunderdome.ItemMoveMapping{}, false)
	require.NoError(t, err)

	posts, err := portals.ListFeedbackPosts(ctx, f.teamProject, thunderdome.FeedbackPostFilter{})
	require.NoError(t, err)
	require.Len(t, posts, 1)
	assert.Nil(t, posts[0].Link)
	assert.Equal(t, thunderdome.FeedbackStatusPlanned, posts[0].Status, "it keeps the status it had")
}
