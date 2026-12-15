package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiApproval(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
	user := func(name string, member bool) string {
		id := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
		if member {
			_, err := d.DB.ExecContext(ctx,
				`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
			require.NoError(t, err)
		}
		return id
	}
	author, alice, bob, outsider := user("author", true), user("alice", true), user("bob", true), user("outsider", false)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)

	page := func(title string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>first</p>"})
		require.NoError(t, err)
		return id
	}
	approval := func(id string) *thunderdome.WikiApproval {
		result, err := svc.GetApproval(ctx, wikiID, id)
		require.NoError(t, err)
		return result
	}
	types := func(id string) []string {
		found := make([]string, 0)
		list, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)
		for _, n := range list {
			found = append(found, n.Type)
		}
		return found
	}
	setReviewers := func(id string, settings thunderdome.WikiApprovalSettings) error {
		return svc.SetApproval(ctx, wikiID, id, author, settings)
	}
	decide := func(id, who, decision, comment string) error {
		return svc.DecideApproval(ctx, wikiID, id, who, thunderdome.WikiApprovalDecisionInput{
			Version: approval(id).Version, Decision: decision, Comment: comment})
	}
	save := func(id, body string) {
		t.Helper()
		require.NoError(t, svc.UpdatePage(ctx, wikiID, id, author, approval(id).Version,
			thunderdome.WikiPageInput{Title: "p", BodyHTML: body}))
	}

	t.Run("a page has no sign off until it has reviewers", func(t *testing.T) {
		id := page("none")
		assert.Equal(t, thunderdome.WikiApprovalNone, approval(id).Status)
		assert.ErrorIs(t, svc.RequestApproval(ctx, wikiID, id, author), thunderdome.ErrWikiApprovalInvalid)

		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{ReviewerIDs: []string{alice, bob}}))
		assert.Equal(t, thunderdome.WikiApprovalDraft, approval(id).Status)
		assert.Len(t, approval(id).Reviewers, 2)

		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{}))
		assert.Equal(t, thunderdome.WikiApprovalNone, approval(id).Status)
	})

	t.Run("reviewers must be able to read the page", func(t *testing.T) {
		id := page("readers")
		assert.ErrorIs(t, setReviewers(id, thunderdome.WikiApprovalSettings{ReviewerIDs: []string{outsider}}),
			thunderdome.ErrWikiApprovalInvalid)
		assert.ErrorIs(t, setReviewers(id, thunderdome.WikiApprovalSettings{
			ReviewerIDs: []string{alice, bob}, Rule: thunderdome.WikiApprovalRuleMin, Min: 3,
		}), thunderdome.ErrWikiApprovalInvalid)
	})

	t.Run("asking tells the reviewers, and the rule decides when it is approved", func(t *testing.T) {
		id := page("all")
		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{ReviewerIDs: []string{alice, bob}}))
		assert.ErrorIs(t, decide(id, alice, thunderdome.WikiApprovalApprove, ""), thunderdome.ErrWikiApprovalNotRequested)

		require.NoError(t, svc.RequestApproval(ctx, wikiID, id, author))
		assert.Equal(t, thunderdome.WikiApprovalInReview, approval(id).Status)
		assert.Contains(t, types(alice), thunderdome.NotificationTypeWikiApprovalRequested)
		assert.NotContains(t, types(author), thunderdome.NotificationTypeWikiApprovalRequested)

		assert.ErrorIs(t, decide(id, author, thunderdome.WikiApprovalApprove, ""), thunderdome.ErrWikiApprovalNotReviewer)
		require.NoError(t, decide(id, alice, thunderdome.WikiApprovalApprove, "looks good"))
		assert.Equal(t, thunderdome.WikiApprovalInReview, approval(id).Status)
		require.NoError(t, decide(id, bob, thunderdome.WikiApprovalApprove, ""))
		got := approval(id)
		assert.Equal(t, thunderdome.WikiApprovalApproved, got.Status)
		require.Len(t, got.History, 2)
		assert.Equal(t, "looks good", got.History[1].Comment)
		assert.Equal(t, 1, got.History[1].Version)
		assert.Contains(t, types(author), thunderdome.NotificationTypeWikiApprovalDecided)
	})

	t.Run("a minimum count is enough, and a request for changes holds it back", func(t *testing.T) {
		id := page("min")
		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{
			ReviewerIDs: []string{alice, bob}, Rule: thunderdome.WikiApprovalRuleMin, Min: 1,
		}))
		require.NoError(t, svc.RequestApproval(ctx, wikiID, id, author))
		require.NoError(t, decide(id, alice, thunderdome.WikiApprovalApprove, ""))
		assert.Equal(t, thunderdome.WikiApprovalApproved, approval(id).Status)

		assert.ErrorIs(t, decide(id, bob, thunderdome.WikiApprovalRequestChanges, ""), thunderdome.ErrWikiApprovalInvalid)
		require.NoError(t, decide(id, bob, thunderdome.WikiApprovalRequestChanges, "needs a diagram"))
		assert.Equal(t, thunderdome.WikiApprovalChangesRequested, approval(id).Status)
	})

	t.Run("a later edit takes decisions back and the page shows as changed", func(t *testing.T) {
		id := page("edit")
		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{ReviewerIDs: []string{alice}}))
		require.NoError(t, svc.RequestApproval(ctx, wikiID, id, author))
		require.NoError(t, decide(id, alice, thunderdome.WikiApprovalApprove, ""))
		require.Equal(t, thunderdome.WikiApprovalApproved, approval(id).Status)

		stale := approval(id).Version
		save(id, "<p>first, and more</p>")
		got := approval(id)
		assert.Equal(t, thunderdome.WikiApprovalInReview, got.Status)
		assert.True(t, got.Changed)
		assert.True(t, got.Reviewers[0].Stale)
		assert.False(t, got.History[0].Current)

		// a reviewer who read the old version is told to read it again
		err := svc.DecideApproval(ctx, wikiID, id, alice, thunderdome.WikiApprovalDecisionInput{
			Version: stale, Decision: thunderdome.WikiApprovalApprove})
		assert.ErrorIs(t, err, thunderdome.ErrWikiApprovalVersionChanged)

		require.NoError(t, decide(id, alice, thunderdome.WikiApprovalApprove, ""))
		got = approval(id)
		assert.Equal(t, thunderdome.WikiApprovalApproved, got.Status)
		assert.False(t, got.Changed)
		assert.Len(t, got.History, 2)
	})

	t.Run("a small edit can leave decisions as they are", func(t *testing.T) {
		id := page("tolerance")
		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{
			ReviewerIDs: []string{alice}, Tolerance: 20}))
		require.NoError(t, svc.RequestApproval(ctx, wikiID, id, author))
		require.NoError(t, decide(id, alice, thunderdome.WikiApprovalApprove, ""))

		save(id, "<p>first!</p>")
		assert.Equal(t, thunderdome.WikiApprovalApproved, approval(id).Status)

		save(id, "<p>first"+strings.Repeat(" and a good deal more", 5)+"</p>")
		got := approval(id)
		assert.Equal(t, thunderdome.WikiApprovalInReview, got.Status)
		assert.True(t, got.Changed)
	})

	t.Run("status narrows a search, and shows in the tree", func(t *testing.T) {
		id := page("findable approval")
		require.NoError(t, setReviewers(id, thunderdome.WikiApprovalSettings{ReviewerIDs: []string{alice}}))
		found, _, err := svc.SearchPages(ctx, author, thunderdome.WikiSearchParams{
			ApprovalStatus: thunderdome.WikiApprovalDraft, Limit: 50})
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, id, found[0].ID)

		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		statuses := map[string]string{}
		for _, p := range pages {
			statuses[p.ID] = p.ApprovalStatus
		}
		assert.Equal(t, thunderdome.WikiApprovalDraft, statuses[id])
	})
}
