package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRequirementApproval(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := func(name string, member bool) string {
		id := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
		if member {
			_, err := d.DB.ExecContext(ctx,
				`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
			require.NoError(t, err)
		}
		return id
	}
	author, alice, bob, outsider := user("author", true), user("alice", true), user("bob", true), user("outsider", false)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	create := func(typeKey string, title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, Description: "<p>first</p>"}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, project, author, in)
		require.NoError(t, err)

		return item
	}
	save := func(item *thunderdome.Item, description string) {
		t.Helper()
		in := thunderdome.ItemInput{Title: item.Title, TypeID: item.TypeID, StatusID: item.StatusID, Description: description,
			ActorID: author, ActorIsProjectAdmin: true}
		require.NoError(t, in.Normalize())
		_, err := items.UpdateItem(ctx, project, item.ID, in)
		require.NoError(t, err)
	}
	approval := func(item *thunderdome.Item) *thunderdome.ItemApproval {
		result, err := items.GetItemApproval(ctx, project, item.ID)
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
	setReviewers := func(item *thunderdome.Item, settings thunderdome.ItemApprovalSettings) error {
		return items.SetItemApproval(ctx, project, item.ID, author, settings)
	}
	decide := func(item *thunderdome.Item, who, decision, comment string) error {
		return items.DecideItemApproval(ctx, project, item.ID, who, thunderdome.ItemApprovalDecisionInput{
			Version: approval(item).Version, Decision: decision, Comment: comment})
	}
	statusOf := func(item *thunderdome.Item) (string, bool) {
		got, err := items.GetItem(ctx, project, item.ID)
		require.NoError(t, err)
		return got.ApprovalStatus, got.ApprovalChanged
	}

	t.Run("a project asks for sign off only once it turns it on", func(t *testing.T) {
		req := create("requirement", "off")
		assert.False(t, approval(req).Enabled)
		assert.ErrorIs(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice}}),
			thunderdome.ErrItemApprovalUnavailable)
		require.NoError(t, items.SetRequirementApproval(ctx, project, true))
		enabled, err := items.GetRequirementApproval(ctx, project)
		require.NoError(t, err)
		assert.True(t, enabled)
		assert.True(t, approval(req).Enabled)

		// only requirements are signed off
		story := create("story", "not a requirement")
		assert.False(t, approval(story).Enabled)
		assert.ErrorIs(t, setReviewers(story, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice}}),
			thunderdome.ErrItemApprovalUnavailable)
	})

	t.Run("a requirement has no sign off until it has reviewers, who must be able to open the project", func(t *testing.T) {
		req := create("requirement", "reviewers")
		assert.Equal(t, thunderdome.ItemApprovalNone, approval(req).Status)
		assert.ErrorIs(t, items.RequestItemApproval(ctx, project, req.ID, author), thunderdome.ErrItemApprovalInvalid)
		assert.ErrorIs(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{outsider}}),
			thunderdome.ErrItemApprovalInvalid)
		assert.ErrorIs(t, setReviewers(req, thunderdome.ItemApprovalSettings{
			ReviewerIDs: []string{alice, bob}, Rule: thunderdome.ItemApprovalRuleMin, Min: 3,
		}), thunderdome.ErrItemApprovalInvalid)

		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice, bob}}))
		assert.Equal(t, thunderdome.ItemApprovalDraft, approval(req).Status)
		status, _ := statusOf(req)
		assert.Equal(t, thunderdome.ItemApprovalDraft, status)

		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{}))
		assert.Equal(t, thunderdome.ItemApprovalNone, approval(req).Status)
	})

	t.Run("asking tells the reviewers, and the rule decides when it is approved", func(t *testing.T) {
		req := create("requirement", "all")
		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice, bob}}))
		assert.ErrorIs(t, decide(req, alice, thunderdome.ItemApprovalApprove, ""), thunderdome.ErrItemApprovalNotRequested)

		require.NoError(t, items.RequestItemApproval(ctx, project, req.ID, author))
		assert.Equal(t, thunderdome.ItemApprovalInReview, approval(req).Status)
		assert.Contains(t, types(alice), thunderdome.NotificationTypeItemApprovalRequested)
		assert.NotContains(t, types(author), thunderdome.NotificationTypeItemApprovalRequested)

		assert.ErrorIs(t, decide(req, author, thunderdome.ItemApprovalApprove, ""), thunderdome.ErrItemApprovalNotReviewer)
		require.NoError(t, decide(req, alice, thunderdome.ItemApprovalApprove, "looks good"))
		assert.Equal(t, thunderdome.ItemApprovalInReview, approval(req).Status)
		require.NoError(t, decide(req, bob, thunderdome.ItemApprovalApprove, ""))
		got := approval(req)
		assert.Equal(t, thunderdome.ItemApprovalApproved, got.Status)
		require.Len(t, got.History, 2)
		assert.Equal(t, "looks good", got.History[1].Comment)
		assert.Equal(t, 1, got.History[1].Version)
		assert.Contains(t, types(author), thunderdome.NotificationTypeItemApprovalDecided)
		status, _ := statusOf(req)
		assert.Equal(t, thunderdome.ItemApprovalApproved, status)
	})

	t.Run("a minimum count is enough, and a request for changes holds it back", func(t *testing.T) {
		req := create("requirement", "min")
		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{
			ReviewerIDs: []string{alice, bob}, Rule: thunderdome.ItemApprovalRuleMin, Min: 1,
		}))
		require.NoError(t, items.RequestItemApproval(ctx, project, req.ID, author))
		require.NoError(t, decide(req, alice, thunderdome.ItemApprovalApprove, ""))
		assert.Equal(t, thunderdome.ItemApprovalApproved, approval(req).Status)

		assert.ErrorIs(t, decide(req, bob, thunderdome.ItemApprovalRequestChanges, ""), thunderdome.ErrItemApprovalInvalid)
		require.NoError(t, decide(req, bob, thunderdome.ItemApprovalRequestChanges, "needs a test case"))
		assert.Equal(t, thunderdome.ItemApprovalChangesRequested, approval(req).Status)
	})

	t.Run("a later edit takes decisions back and the requirement shows as changed", func(t *testing.T) {
		req := create("requirement", "edit")
		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice}}))
		require.NoError(t, items.RequestItemApproval(ctx, project, req.ID, author))
		require.NoError(t, decide(req, alice, thunderdome.ItemApprovalApprove, ""))
		require.Equal(t, thunderdome.ItemApprovalApproved, approval(req).Status)

		stale := approval(req).Version
		save(req, "<p>first, and more</p>")
		got := approval(req)
		assert.Equal(t, thunderdome.ItemApprovalInReview, got.Status)
		assert.True(t, got.Changed)
		assert.True(t, got.Reviewers[0].Stale)
		assert.False(t, got.History[0].Current)
		status, changed := statusOf(req)
		assert.Equal(t, thunderdome.ItemApprovalInReview, status)
		assert.True(t, changed)

		// a reviewer who read the old version is told to read it again
		err := items.DecideItemApproval(ctx, project, req.ID, alice, thunderdome.ItemApprovalDecisionInput{
			Version: stale, Decision: thunderdome.ItemApprovalApprove})
		assert.ErrorIs(t, err, thunderdome.ErrItemApprovalVersionChanged)

		require.NoError(t, decide(req, alice, thunderdome.ItemApprovalApprove, ""))
		got = approval(req)
		assert.Equal(t, thunderdome.ItemApprovalApproved, got.Status)
		assert.False(t, got.Changed)
		assert.Len(t, got.History, 2)
	})

	t.Run("a save that changes neither the title nor the description leaves decisions", func(t *testing.T) {
		req := create("requirement", "other fields")
		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice}}))
		require.NoError(t, items.RequestItemApproval(ctx, project, req.ID, author))
		require.NoError(t, decide(req, alice, thunderdome.ItemApprovalApprove, ""))
		save(req, "<p>first</p>")
		assert.Equal(t, thunderdome.ItemApprovalApproved, approval(req).Status)
		assert.Equal(t, 1, approval(req).Version)
	})

	t.Run("a small edit can leave decisions as they are", func(t *testing.T) {
		req := create("requirement", "tolerance")
		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice}, Tolerance: 20}))
		require.NoError(t, items.RequestItemApproval(ctx, project, req.ID, author))
		require.NoError(t, decide(req, alice, thunderdome.ItemApprovalApprove, ""))

		save(req, "<p>first!</p>")
		assert.Equal(t, thunderdome.ItemApprovalApproved, approval(req).Status)

		save(req, "<p>first"+strings.Repeat(" and a good deal more", 5)+"</p>")
		got := approval(req)
		assert.Equal(t, thunderdome.ItemApprovalInReview, got.Status)
		assert.True(t, got.Changed)
	})

	t.Run("status narrows the list", func(t *testing.T) {
		req := create("requirement", "findable approval")
		require.NoError(t, setReviewers(req, thunderdome.ItemApprovalSettings{ReviewerIDs: []string{alice}}))
		list, _, err := items.ListItems(ctx, project, thunderdome.ItemFilter{
			Approval: thunderdome.ItemApprovalDraft, Search: "findable"}, 50, 0)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, req.ID, list[0].ID)
	})
}
