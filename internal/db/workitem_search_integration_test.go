package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemWorkAndSearch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	member := func(teams ...string) thunderdome.ItemViewer {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('finder', 'REGISTERED') RETURNING id`)
		for _, team := range teams {
			exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, team, id)
		}

		return thunderdome.ItemViewer{UserID: id}
	}
	both := member(f.team, f.soloTeam)
	one := member(f.team)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(projectID string, title string, description string, change func(*thunderdome.ItemInput),
	) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, "story").ID, Description: description, ActorID: both.UserID,
		}
		if change != nil {
			change(&in)
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, both.UserID, in)
		require.NoError(t, err)

		return item
	}
	assignMe := func(in *thunderdome.ItemInput) { in.AssigneeIDs = []string{both.UserID} }

	titled := create(f.teamProject, "Zebra sign in", "", assignMe)
	described := create(f.teamProject, "Passwords", "<p>Let the zeb<b>ra</b> don&#39;t &amp; can&#39;t</p>"+
		"<p>next paragraph</p>", nil)
	commented := create(f.teamProject, "Sessions", "", nil)
	comment, err := items.CreateItemComment(ctx, f.teamProject, commented.ID, both.UserID, "",
		"<p>A very long note about how the Zebra herd should be handled when signing out of everything</p>")
	require.NoError(t, err)
	far := create(f.soloProject, "Zebra elsewhere", "", assignMe)

	search := func(viewer thunderdome.ItemViewer, text string) []string {
		results, count, err := items.SearchItems(ctx, viewer, text, 50, 0)
		require.NoError(t, err)
		assert.Len(t, results, count)
		titles := make([]string, 0, len(results))
		for _, result := range results {
			titles = append(titles, result.Title)
		}

		return titles
	}
	found := func(viewer thunderdome.ItemViewer, text string, title string) *thunderdome.ItemSearchResult {
		results, _, err := items.SearchItems(ctx, viewer, text, 50, 0)
		require.NoError(t, err)
		for _, result := range results {
			if result.Title == title {
				return result
			}
		}
		require.Fail(t, "not found", title)

		return nil
	}

	t.Run("searches key, title, description and comments, titles first", func(t *testing.T) {
		titles := search(one, "ZEBRA")
		require.Len(t, titles, 3)
		assert.Equal(t, "Zebra sign in", titles[0])

		result := found(one, "zebra", "Passwords")
		assert.Equal(t, thunderdome.MatchedDescription, result.MatchedIn)
		assert.Equal(t, "Let the zebra don't & can't next paragraph", result.Snippet)
		result = found(one, "zebra", "Sessions")
		assert.Equal(t, thunderdome.MatchedComment, result.MatchedIn)
		assert.Contains(t, result.Snippet, "Zebra herd")
		result = found(one, "zebra", "Zebra sign in")
		assert.Equal(t, thunderdome.MatchedTitle, result.MatchedIn)
		assert.Empty(t, result.Snippet)
		assert.Equal(t, "story", result.Type.Key)

		assert.Equal(t, []string{"Passwords"}, search(one, "can't paragraph"), "all words, anywhere")
		assert.Empty(t, search(one, "zebra giraffe"))
		assert.Empty(t, search(one, "<p>"), "markup isn't searched")
		assert.Empty(t, search(one, "   "))
		assert.Equal(t, described.Title, search(one, described.ItemKey)[0])
	})

	t.Run("only in the projects the viewer can open", func(t *testing.T) {
		assert.NotContains(t, search(one, "zebra"), "Zebra elsewhere")
		assert.Contains(t, search(both, "zebra"), "Zebra elsewhere")
		assert.Contains(t, search(thunderdome.ItemViewer{UserID: one.UserID, IsAdmin: true}, "zebra"),
			"Zebra elsewhere")

		subscribed := both
		subscribed.SubscribedOnly = true
		assert.Empty(t, search(subscribed, "zebra"))
		exec(`INSERT INTO thunderdome.subscription (user_id, team_id, customer_id, subscription_id, expires, type)
			VALUES ($1, $2, 'c', 's', NOW() + INTERVAL '1 day', 'team')`, both.UserID, f.soloTeam)
		assert.Equal(t, []string{"Zebra elsewhere"}, search(subscribed, "zebra"))
	})

	t.Run("a deleted comment no longer matches, archived items still do", func(t *testing.T) {
		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, commented.ID, comment.ID, both.UserID, false))
		assert.NotContains(t, search(one, "herd"), "Sessions")

		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, titled.ID, both.UserID))
		result := found(one, "sign", "Zebra sign in")
		assert.True(t, result.Archived)
		require.NoError(t, items.RestoreItem(ctx, f.teamProject, titled.ID, both.UserID))
	})

	t.Run("the project list searches the same text", func(t *testing.T) {
		list, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Search: "zebra next"}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		assert.Equal(t, "Passwords", list[0].Title)
	})

	work := func(viewer thunderdome.ItemViewer, view string, done bool) []string {
		list, count, err := items.ListWork(ctx, viewer, view, done, 50, 0)
		require.NoError(t, err)
		assert.Len(t, list, count)
		titles := make([]string, 0, len(list))
		for _, item := range list {
			titles = append(titles, item.Title)
		}

		return titles
	}

	t.Run("lists what is assigned, reported and watched, what is under way first", func(t *testing.T) {
		require.NoError(t, items.MoveItem(ctx, f.soloProject, far.ID, both.UserID,
			findLookup(lookups.Statuses, "in-progress").ID, "", ""))
		assert.Equal(t, []string{"Zebra elsewhere", "Zebra sign in"}, work(both, thunderdome.WorkViewAssigned, false))
		assert.Empty(t, work(one, thunderdome.WorkViewAssigned, false))
		assert.Len(t, work(both, thunderdome.WorkViewReported, false), 4)
		assert.Len(t, work(both, thunderdome.WorkViewWatching, false), 4)

		require.NoError(t, items.SetItemWatch(ctx, f.teamProject, described.ID, both.UserID, false))
		assert.Len(t, work(both, thunderdome.WorkViewWatching, false), 3)

		require.NoError(t, items.MoveItem(ctx, f.teamProject, titled.ID, both.UserID,
			findLookup(lookups.Statuses, "done").ID, "", ""))
		assert.Equal(t, []string{"Zebra elsewhere"}, work(both, thunderdome.WorkViewAssigned, false))
		assert.Equal(t, []string{"Zebra elsewhere", "Zebra sign in"}, work(both, thunderdome.WorkViewAssigned, true))

		require.NoError(t, items.ArchiveItem(ctx, f.soloProject, far.ID, both.UserID))
		assert.Empty(t, work(both, thunderdome.WorkViewAssigned, false))
		require.NoError(t, items.RestoreItem(ctx, f.soloProject, far.ID, both.UserID))
	})

	t.Run("work is gone with access to its project", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.soloTeam, both.UserID)
		assert.Empty(t, work(both, thunderdome.WorkViewAssigned, false))
		assert.NotContains(t, search(both, "zebra"), "Zebra elsewhere")

		_, _, err := items.ListWork(ctx, both, "everything", false, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrItemInvalid)
	})

	// last, as its items would change what the cases above count
	t.Run("by external reference", func(t *testing.T) {
		referenced := create(f.teamProject, "Imported", "", func(in *thunderdome.ItemInput) {
			in.ExternalReferenceID = "JIRA-4821"
		})
		mentioned := create(f.teamProject, "Follow up to jira-4821", "", nil)

		assert.Equal(t, []string{referenced.Title, mentioned.Title}, search(one, "jira-4821"),
			"a whole reference ranks above a title")
		result := found(one, "4821", referenced.Title)
		assert.Equal(t, thunderdome.MatchedReference, result.MatchedIn)
		assert.Equal(t, "JIRA-4821", result.Snippet)

		_, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Search: "ra-482"}, 50, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, count)

		candidates, err := items.SearchItemRelationCandidates(ctx, f.teamProject, titled.ID, one, "Jira-4821")
		require.NoError(t, err)
		require.Len(t, candidates, 2)
		assert.Equal(t, referenced.ID, candidates[0].ID)
	})
}
