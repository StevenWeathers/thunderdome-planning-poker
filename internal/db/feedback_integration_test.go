package db_test

import (
	"context"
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

func TestFeedbackPortal(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	portals := &feedback.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy(), NotifyByEmail: true,
	}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	userID := insertUser(t, d)

	project := f.teamProject
	otherProject := f.soloProject

	setup := func(t *testing.T, moderate bool) *thunderdome.FeedbackPortal {
		t.Helper()
		portal, err := portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{
			Enabled: true, Title: "Ideas", Description: "Tell us", Moderate: moderate,
		})
		require.NoError(t, err)

		return portal
	}
	voter := func(key string, email string) thunderdome.FeedbackVoter {
		return thunderdome.FeedbackVoter{Key: key, Email: email}
	}
	post := func(t *testing.T, title string, v thunderdome.FeedbackVoter) *thunderdome.FeedbackPublicPost {
		t.Helper()
		submission, err := portals.CreateFeedbackPost(ctx, project,
			thunderdome.FeedbackPostInput{Title: title, Body: "Because"}, v)
		require.NoError(t, err)
		require.NotNil(t, submission.Post)

		return submission.Post
	}

	t.Run("a portal is off until it is turned on, and gets an address of its own", func(t *testing.T) {
		portal, err := portals.GetFeedbackPortal(ctx, project)
		require.NoError(t, err)
		assert.False(t, portal.Enabled)
		assert.Empty(t, portal.Slug)

		_, err = portals.FeedbackPortalProject(ctx, "nothing-here")
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)

		portal = setup(t, false)
		assert.True(t, portal.Enabled)
		assert.Len(t, portal.Slug, 10)

		found, err := portals.FeedbackPortalProject(ctx, portal.Slug)
		require.NoError(t, err)
		assert.Equal(t, project, found)

		again, err := portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: true})
		require.NoError(t, err)
		assert.Equal(t, portal.Slug, again.Slug, "saving again keeps the address")

		off, err := portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: false})
		require.NoError(t, err)
		assert.False(t, off.Enabled)
		_, err = portals.FeedbackPortalProject(ctx, portal.Slug)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound, "a portal that is off isn't there")
		_, err = portals.GetPublicFeedbackPortal(ctx, project)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound)
	})

	t.Run("a portal doesn't ask for an account until it is told to, and keeps what it was told", func(t *testing.T) {
		portal := setup(t, false)
		assert.False(t, portal.RequireLogin, "existing portals stay open")
		required, err := portals.FeedbackPortalRequiresLogin(ctx, project)
		require.NoError(t, err)
		assert.False(t, required)

		portal, err = portals.SaveFeedbackPortal(ctx, project,
			thunderdome.FeedbackPortalInput{Enabled: true, RequireLogin: true})
		require.NoError(t, err)
		assert.True(t, portal.RequireLogin)
		required, err = portals.FeedbackPortalRequiresLogin(ctx, project)
		require.NoError(t, err)
		assert.True(t, required)
		public, err := portals.GetPublicFeedbackPortal(ctx, project)
		require.NoError(t, err)
		assert.True(t, public.RequireLogin)

		_, err = portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: false})
		require.NoError(t, err)
		_, err = portals.FeedbackPortalRequiresLogin(ctx, project)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPortalNotFound, "a portal that is off isn't there")
	})

	t.Run("an address is taken by one portal", func(t *testing.T) {
		_, err := portals.SaveFeedbackPortal(ctx, project, thunderdome.FeedbackPortalInput{Enabled: true, Slug: "Acme-Ideas"})
		require.NoError(t, err)

		_, err = portals.SaveFeedbackPortal(ctx, otherProject, thunderdome.FeedbackPortalInput{Enabled: true, Slug: "acme-ideas"})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackSlugTaken)
	})

	t.Run("categories are named once and capped", func(t *testing.T) {
		setup(t, false)
		category, err := portals.CreateFeedbackCategory(ctx, project, thunderdome.FeedbackCategoryInput{Name: "Reports"})
		require.NoError(t, err)
		_, err = portals.CreateFeedbackCategory(ctx, project, thunderdome.FeedbackCategoryInput{Name: "reports"})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackCategoryExists)

		renamed, err := portals.UpdateFeedbackCategory(ctx, project, category.ID,
			thunderdome.FeedbackCategoryInput{Name: "Reporting"})
		require.NoError(t, err)
		assert.Equal(t, "Reporting", renamed.Name)
		_, err = portals.UpdateFeedbackCategory(ctx, otherProject, category.ID,
			thunderdome.FeedbackCategoryInput{Name: "Mine"})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackCategoryNotFound, "another project's category isn't theirs")

		for i := 1; i < thunderdome.FeedbackMaxCategories; i++ {
			_, err = portals.CreateFeedbackCategory(ctx, project,
				thunderdome.FeedbackCategoryInput{Name: "c" + time.Duration(i).String()})
			require.NoError(t, err)
		}
		_, err = portals.CreateFeedbackCategory(ctx, project, thunderdome.FeedbackCategoryInput{Name: "one too many"})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackLimitReached)

		require.NoError(t, portals.DeleteFeedbackCategory(ctx, project, category.ID))
		assert.ErrorIs(t, portals.DeleteFeedbackCategory(ctx, project, category.ID),
			thunderdome.ErrFeedbackCategoryNotFound)
	})

	t.Run("posts are cleaned, voted for once, and counted", func(t *testing.T) {
		setup(t, false)
		created := post(t, "Dark <b>mode</b><script>alert(1)</script>", voter("a:author-browser-1", "ana@example.com"))
		assert.Equal(t, "Dark mode", created.Title)
		assert.Equal(t, 1, created.VoteCount, "the author votes for their own post")
		assert.True(t, created.Voted)

		voted, err := portals.VoteFeedbackPost(ctx, project, created.ID, voter("a:other-browser-2", ""))
		require.NoError(t, err)
		assert.Equal(t, 2, voted.VoteCount)
		voted, err = portals.VoteFeedbackPost(ctx, project, created.ID, voter("a:other-browser-2", ""))
		require.NoError(t, err)
		assert.Equal(t, 2, voted.VoteCount, "a voter counts once")

		taken, err := portals.RemoveFeedbackVote(ctx, project, created.ID, "a:other-browser-2")
		require.NoError(t, err)
		assert.Equal(t, 1, taken.VoteCount)
		assert.False(t, taken.Voted)

		_, err = portals.VoteFeedbackPost(ctx, otherProject, created.ID, voter("a:other-browser-2", ""))
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostNotFound, "a post is voted for in its own portal")

		admin, err := portals.ListFeedbackPosts(ctx, project, thunderdome.FeedbackPostFilter{})
		require.NoError(t, err)
		var seen *thunderdome.FeedbackPost
		for _, p := range admin {
			if p.ID == created.ID {
				seen = p
			}
		}
		require.NotNil(t, seen)
		assert.Equal(t, "ana@example.com", seen.AuthorEmail, "admins see the address")
		assert.Equal(t, 1, seen.Subscribers)
	})

	t.Run("the public lists approved posts only, sorted and searched", func(t *testing.T) {
		setup(t, true)
		submission, err := portals.CreateFeedbackPost(ctx, project,
			thunderdome.FeedbackPostInput{Title: "Waiting zebra"}, voter("a:zebra-author-1", ""))
		require.NoError(t, err)
		assert.True(t, submission.Pending)
		assert.Nil(t, submission.Post)

		page, err := portals.ListPublicFeedbackPosts(ctx, project, thunderdome.FeedbackPublicQuery{Search: "zebra"})
		require.NoError(t, err)
		assert.Empty(t, page.Posts, "a post waiting for approval isn't shown")

		pending, err := portals.ListFeedbackPosts(ctx, project, thunderdome.FeedbackPostFilter{State: "pending"})
		require.NoError(t, err)
		var waiting *thunderdome.FeedbackPost
		for _, p := range pending {
			if p.Title == "Waiting zebra" {
				waiting = p
			}
		}
		require.NotNil(t, waiting)
		open := thunderdome.FeedbackStateOpen
		_, err = portals.UpdateFeedbackPost(ctx, project, waiting.ID, thunderdome.FeedbackPostPatch{State: &open})
		require.NoError(t, err)

		page, err = portals.ListPublicFeedbackPosts(ctx, project,
			thunderdome.FeedbackPublicQuery{Search: "zebra", VoterKey: "a:zebra-author-1"})
		require.NoError(t, err)
		require.Len(t, page.Posts, 1)
		assert.True(t, page.Posts[0].Voted)

		page, err = portals.ListPublicFeedbackPosts(ctx, project, thunderdome.FeedbackPublicQuery{Search: "100%_"})
		require.NoError(t, err)
		assert.Empty(t, page.Posts, "wildcards in a search are text")

		limit := thunderdome.FeedbackPublicQuery{Sort: "recent", Limit: 1}
		page, err = portals.ListPublicFeedbackPosts(ctx, project, limit)
		require.NoError(t, err)
		assert.Len(t, page.Posts, 1)
		assert.Greater(t, page.Total, 1)
	})

	t.Run("a post the checks doubt waits for a moderator on a portal that doesn't moderate", func(t *testing.T) {
		setup(t, false)
		submission, err := portals.CreateFeedbackPost(ctx, project,
			thunderdome.FeedbackPostInput{Title: "Held quokka", Hold: true}, voter("a:quokka-author-1", ""))
		require.NoError(t, err)
		assert.True(t, submission.Pending)

		page, err := portals.ListPublicFeedbackPosts(ctx, project, thunderdome.FeedbackPublicQuery{Search: "quokka"})
		require.NoError(t, err)
		assert.Empty(t, page.Posts)
	})

	t.Run("what the checks turned away is counted by reason, for this project only", func(t *testing.T) {
		before, err := portals.GetFeedbackPortal(ctx, project)
		require.NoError(t, err)
		require.NoError(t, portals.RecordFeedbackBlocked(ctx, project, thunderdome.FeedbackBlockHoneypot))
		require.NoError(t, portals.RecordFeedbackBlocked(ctx, project, thunderdome.FeedbackBlockHoneypot))
		require.NoError(t, portals.RecordFeedbackBlocked(ctx, project, thunderdome.FeedbackBlockLinks))

		after, err := portals.GetFeedbackPortal(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, before.Blocked[thunderdome.FeedbackBlockHoneypot]+2, after.Blocked[thunderdome.FeedbackBlockHoneypot])
		assert.Equal(t, before.Blocked[thunderdome.FeedbackBlockLinks]+1, after.Blocked[thunderdome.FeedbackBlockLinks])

		other, err := portals.GetFeedbackPortal(ctx, otherProject)
		require.NoError(t, err)
		assert.Empty(t, other.Blocked)
	})

	t.Run("a closed post takes no more votes, a pending one can't be voted on", func(t *testing.T) {
		setup(t, false)
		created := post(t, "Closing soon", voter("a:closing-author-1", ""))
		closed := thunderdome.FeedbackStateClosed
		_, err := portals.UpdateFeedbackPost(ctx, project, created.ID, thunderdome.FeedbackPostPatch{State: &closed})
		require.NoError(t, err)

		_, err = portals.VoteFeedbackPost(ctx, project, created.ID, voter("a:late-voter-0001", ""))
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostClosed)

		pending := thunderdome.FeedbackStatePending
		_, err = portals.UpdateFeedbackPost(ctx, project, created.ID, thunderdome.FeedbackPostPatch{State: &pending})
		require.NoError(t, err)
		_, err = portals.VoteFeedbackPost(ctx, project, created.ID, voter("a:late-voter-0001", ""))
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostNotFound)
	})

	t.Run("only so many posts wait for approval", func(t *testing.T) {
		setup(t, true)
		_, err := d.DB.Exec(`UPDATE thunderdome.feedback_post SET state = 'open' WHERE project_id = $1`, project)
		require.NoError(t, err)
		for i := 0; i < thunderdome.FeedbackMaxPendingPosts; i++ {
			_, err = d.DB.Exec(`INSERT INTO thunderdome.feedback_post (project_id, title) VALUES ($1, 'queued')`, project)
			require.NoError(t, err)
		}

		_, err = portals.CreateFeedbackPost(ctx, project, thunderdome.FeedbackPostInput{Title: "Too many"}, voter("", ""))
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackQueueFull)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.feedback_post WHERE project_id = $1`, project)
		require.NoError(t, err)
	})

	t.Run("merging moves votes and followers to the other post", func(t *testing.T) {
		setup(t, false)
		first := post(t, "Export to PDF", voter("a:pdf-author-0001", "pdf@example.com"))
		second := post(t, "PDF export please", voter("a:pdf-author-0002", "pdf2@example.com"))
		_, err := portals.VoteFeedbackPost(ctx, project, second.ID, voter("a:pdf-author-0001", ""))
		require.NoError(t, err)

		_, err = portals.MergeFeedbackPost(ctx, project, first.ID, first.ID)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackMergeInvalid)
		_, err = portals.MergeFeedbackPost(ctx, otherProject, first.ID, second.ID)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostNotFound)

		merged, err := portals.MergeFeedbackPost(ctx, project, first.ID, second.ID)
		require.NoError(t, err)
		assert.Equal(t, 2, merged.VoteCount, "a voter of both counts once")
		assert.Equal(t, 2, merged.Subscribers)

		page, err := portals.ListPublicFeedbackPosts(ctx, project, thunderdome.FeedbackPublicQuery{Search: "Export to PDF"})
		require.NoError(t, err)
		assert.Empty(t, page.Posts, "the merged post is no longer shown")
		_, err = portals.MergeFeedbackPost(ctx, project, second.ID, first.ID)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackMergeInvalid, "a post merged away can't be merged into")
	})

	t.Run("a post follows the work it is linked to, and its followers are emailed once per change", func(t *testing.T) {
		setup(t, false)
		lookups, err := items.GetProjectItemLookups(ctx, project)
		require.NoError(t, err)
		in := thunderdome.ItemInput{Title: "Build dark mode", TypeID: findLookup(lookups.Types, "task").ID}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, project, userID, in)
		require.NoError(t, err)
		move := func(key string) {
			require.NoError(t, items.MoveItem(ctx, project, item.ID, userID, findLookup(lookups.Statuses, key).ID, "", ""))
		}

		created := post(t, "Dark mode", voter("a:dark-author-0001", "dark@example.com"))
		assert.Equal(t, "under_review", created.Status)

		_, err = portals.LinkFeedbackPost(ctx, project, created.ID, thunderdome.FeedbackLinkInput{ItemID: "00000000-0000-0000-0000-000000000000"})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackLinkInvalid)
		_, err = portals.LinkFeedbackPost(ctx, otherProject, created.ID, thunderdome.FeedbackLinkInput{ItemID: item.ID})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackLinkInvalid, "work of another project can't be linked")

		linked, err := portals.LinkFeedbackPost(ctx, project, created.ID, thunderdome.FeedbackLinkInput{ItemID: item.ID})
		require.NoError(t, err)
		assert.Equal(t, "planned", linked.Status)
		require.NotNil(t, linked.Link)
		assert.Equal(t, item.ItemKey, linked.Link.ItemKey)

		shipped := thunderdome.FeedbackStatusShipped
		_, err = portals.UpdateFeedbackPost(ctx, project, created.ID, thunderdome.FeedbackPostPatch{Status: &shipped})
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostInvalid, "linked work decides the status")

		move("in-progress")
		require.NoError(t, portals.SyncFeedbackStatuses(ctx))
		move("done")
		require.NoError(t, portals.SyncFeedbackStatuses(ctx))
		require.NoError(t, portals.SyncFeedbackStatuses(ctx), "syncing again changes nothing")

		got, err := portals.GetFeedbackPost(ctx, project, created.ID)
		require.NoError(t, err)
		assert.Equal(t, "shipped", got.Status)

		queued, err := portals.ClaimFeedbackEmails(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		var statuses []string
		for _, q := range queued {
			if q.PostID == created.ID {
				statuses = append(statuses, q.Status)
				assert.Equal(t, "dark@example.com", q.Email)
				assert.Len(t, q.Token, thunderdome.FeedbackUnsubscribeTokenLength)
			}
		}
		assert.Equal(t, []string{"planned", "in_progress", "shipped"}, statuses)
		for _, q := range queued {
			require.NoError(t, portals.FeedbackEmailSent(ctx, q.ID))
		}
		queued, err = portals.ClaimFeedbackEmails(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		assert.Empty(t, queued, "an email that was sent isn't sent again")

		summary, err := portals.GetItemFeedbackSummary(ctx, project, item.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.FeedbackItemSummary{Posts: 1, Votes: 1, Requesters: 1}, *summary)

		unlinked, err := portals.LinkFeedbackPost(ctx, project, created.ID, thunderdome.FeedbackLinkInput{})
		require.NoError(t, err)
		assert.Nil(t, unlinked.Link)
	})

	t.Run("creates work for a post and ties it in one step", func(t *testing.T) {
		setup(t, false)
		lookups, err := items.GetProjectItemLookups(ctx, project)
		require.NoError(t, err)
		typeID := findLookup(lookups.Types, "task").ID
		made := post(t, "Export to CSV", voter("a:csv-author-0001", "csv@example.com"))

		in := thunderdome.ItemInput{Title: "Export to CSV", TypeID: typeID}
		require.NoError(t, in.Normalize())

		itemID, err := items.CreateItemForFeedbackPost(ctx, project, made.ID, userID, in)
		require.NoError(t, err)
		require.NoError(t, portals.SyncFeedbackStatuses(ctx))
		got, err := portals.GetFeedbackPost(ctx, project, made.ID)
		require.NoError(t, err)
		require.NotNil(t, got.Link)
		assert.Equal(t, itemID, got.Link.ItemID)
		assert.Equal(t, "planned", got.Status)

		_, err = items.CreateItemForFeedbackPost(ctx, project, made.ID, userID, in)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostLinked)
		_, err = items.CreateItemForFeedbackPost(ctx, otherProject, made.ID, userID, in)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostNotFound, "a post of another project")

		other := post(t, "Import from CSV", voter("a:csv-author-0002", ""))
		bad := thunderdome.ItemInput{Title: "Import", TypeID: "00000000-0000-0000-0000-000000000000"}
		_, err = items.CreateItemForFeedbackPost(ctx, project, other.ID, userID, bad)
		require.Error(t, err)
		untouched, err := portals.GetFeedbackPost(ctx, project, other.ID)
		require.NoError(t, err)
		assert.Nil(t, untouched.Link, "a failed item leaves the post unlinked")
	})

	t.Run("an unsubscribe link stops the emails to that address in the portal", func(t *testing.T) {
		setup(t, false)
		first := post(t, "First ask", voter("a:unsub-author-0001", "stop@example.com"))
		second := post(t, "Second ask", voter("a:unsub-author-0002", "STOP@example.com"))
		var token string
		require.NoError(t, d.DB.QueryRow(`SELECT token FROM thunderdome.feedback_subscriber WHERE post_id = $1`, first.ID).Scan(&token))

		assert.ErrorIs(t, portals.UnsubscribeFeedback(ctx, "short"), thunderdome.ErrFeedbackUnsubscribeNotFound)
		require.NoError(t, portals.UnsubscribeFeedback(ctx, token))
		assert.ErrorIs(t, portals.UnsubscribeFeedback(ctx, token), thunderdome.ErrFeedbackUnsubscribeNotFound)

		var left int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.feedback_subscriber WHERE post_id = ANY($1)`,
			[]string{first.ID, second.ID}).Scan(&left))
		assert.Zero(t, left)
	})

	t.Run("deleting a post removes it with its votes", func(t *testing.T) {
		setup(t, false)
		created := post(t, "Delete me", voter("a:delete-author-001", ""))
		assert.ErrorIs(t, portals.DeleteFeedbackPost(ctx, otherProject, created.ID), thunderdome.ErrFeedbackPostNotFound)
		require.NoError(t, portals.DeleteFeedbackPost(ctx, project, created.ID))
		_, err := portals.GetFeedbackPost(ctx, project, created.ID)
		assert.ErrorIs(t, err, thunderdome.ErrFeedbackPostNotFound)
	})
}
