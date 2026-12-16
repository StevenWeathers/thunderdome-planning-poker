package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemPokerStories(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(),
		AESHashKey: "integration-test-key"}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	member, outsider := insertUser(t, d), insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, member)
	require.NoError(t, err)
	admin := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('admin', 'ADMIN') RETURNING id`)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(title string, typeKey string, priorityKey string, description string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, Description: description, ActorID: member,
		}
		if priorityKey != "" {
			in.PriorityID = findLookup(lookups.Priorities, priorityKey).ID
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, member, in)
		require.NoError(t, err)

		return item
	}
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)
	newGame := func() string {
		g, err := games.CreateGame(ctx, member, "integration", scaleID, []string{"1", "5", "?"}, nil, false, "ceil",
			"", "", false, "", thunderdome.PokerVoteTimer{})
		require.NoError(t, err)

		return g.ID
	}
	link := func(projectID string, itemID string) string { return "https://example.com/" + projectID + "/" + itemID }
	add := func(gameID string, userID string, list ...*thunderdome.Item) error {
		ids := make([]string, 0, len(list))
		for _, item := range list {
			ids = append(ids, item.ID)
		}

		return items.AddItemsToGame(ctx, gameID, userID, ids, link)
	}
	points := func(item *thunderdome.Item) string {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return found.StoryPoints
	}
	changes := func(item *thunderdome.Item) int {
		_, count, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 100, 0)
		require.NoError(t, err)

		return count
	}

	image := insertID(t, d, `INSERT INTO thunderdome.project_image (project_id, content_type, size, data, created_at)
		VALUES ($1, 'image/png', 1, '\x00', NOW() - INTERVAL '2 days') RETURNING id`, f.teamProject)
	picture := `<img src="/api/projects/` + f.teamProject + `/images/` + image + `">`
	bug := create("First", "bug", "high", `<p>Broken `+picture+` thing</p>`)
	task := create("Second", "sub-task", "", "")
	archived := create("Third", "story", "", "")
	require.NoError(t, items.ArchiveItem(ctx, f.teamProject, archived.ID, member))

	t.Run("stories are made from items in rank order", func(t *testing.T) {
		gameID := newGame()
		require.NoError(t, add(gameID, member, task, bug, bug))
		stories := games.GetStories(gameID, "")
		require.Len(t, stories, 2)

		assert.Equal(t, "First", stories[0].Name)
		assert.Equal(t, "Bug", stories[0].Type)
		assert.Equal(t, bug.ItemKey, stories[0].ReferenceID)
		assert.Equal(t, link(f.teamProject, bug.ID), stories[0].Link)
		assert.EqualValues(t, 3, stories[0].Priority)
		assert.Contains(t, stories[0].Description, "Broken")
		assert.Contains(t, stories[0].Description, picture)
		assert.Equal(t, "Subtask", stories[1].Type)

		require.NoError(t, add(gameID, member, bug), "an item the game has")
		assert.Len(t, games.GetStories(gameID, ""), 2)
	})

	t.Run("a story shows the acceptance criteria of the item", func(t *testing.T) {
		item := create("With criteria", "story", "", "")
		met := true
		for _, in := range []thunderdome.ItemAcceptanceCriterionInput{
			{Text: "Sign in", Given: "a user", Then: "they see <b>home</b>"}, {Text: "Sign out"},
		} {
			c, err := items.AddItemAcceptanceCriterion(ctx, f.teamProject, item.ID, member, in)
			require.NoError(t, err)
			if in.Text == "Sign in" {
				_, err = items.UpdateItemAcceptanceCriterion(ctx, f.teamProject, item.ID, c.ID, member,
					thunderdome.ItemAcceptanceCriterionPatch{Met: &met})
				require.NoError(t, err)
			}
		}

		gameID := newGame()
		require.NoError(t, add(gameID, member, item))
		stories := games.GetStories(gameID, "")
		require.Len(t, stories, 1)
		assert.Contains(t, stories[0].AcceptanceCriteria, "☑ Sign in")
		assert.Contains(t, stories[0].AcceptanceCriteria, "☐ Sign out")
		assert.Contains(t, stories[0].AcceptanceCriteria, "Given")
		assert.NotContains(t, stories[0].AcceptanceCriteria, "<b>")
	})

	t.Run("only active items the user can open", func(t *testing.T) {
		gameID := newGame()
		assert.ErrorIs(t, add(gameID, outsider, bug), thunderdome.ErrGameItemInvalid)
		assert.ErrorIs(t, add(gameID, member, bug, archived), thunderdome.ErrGameItemInvalid)
		assert.ErrorIs(t, add(gameID, member), thunderdome.ErrGameItemInvalid)
		assert.Empty(t, games.GetStories(gameID, ""))

		assert.NoError(t, items.CheckGameItems(ctx, f.teamProject, member, []string{bug.ID}))
		assert.ErrorIs(t, items.CheckGameItems(ctx, f.orgProject, member, []string{bug.ID}),
			thunderdome.ErrGameItemInvalid, "another project's item")
		assert.NoError(t, add(gameID, admin, bug), "a global admin")
	})

	t.Run("estimates are written back", func(t *testing.T) {
		gameID := newGame()
		item := create("Estimated", "story", "", "")
		require.NoError(t, add(gameID, member, item))
		storyID := games.GetStories(gameID, "")[0].ID
		before := changes(item)

		require.NoError(t, items.ApplyEstimate(ctx, storyID, outsider, "5"))
		assert.Empty(t, points(item), "finalized by someone who can't open the project")

		require.NoError(t, items.ApplyEstimate(ctx, storyID, member, "5"))
		assert.Equal(t, "5", points(item))
		assert.Equal(t, before+1, changes(item))

		for _, same := range []string{"5", "?", "", "☕️"} {
			require.NoError(t, items.ApplyEstimate(ctx, storyID, member, same))
		}
		assert.Equal(t, "5", points(item))
		assert.Equal(t, before+1, changes(item))

		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, item.ID, member))
		require.NoError(t, items.ApplyEstimate(ctx, storyID, member, "1"))
		assert.Equal(t, "5", points(item), "archived")
	})

	t.Run("other stories change nothing", func(t *testing.T) {
		gameID := newGame()
		stories, err := games.CreateStory(gameID, "typed in", "Story", bug.ItemKey, "", "", "", 1)
		require.NoError(t, err)

		require.NoError(t, items.ApplyEstimate(ctx, stories[0].ID, member, "5"))
		assert.Empty(t, points(bug))
	})

	t.Run("an image is kept while a story shows it", func(t *testing.T) {
		shared := insertID(t, d, `INSERT INTO thunderdome.project_image (project_id, content_type, size, data,
			created_at) VALUES ($1, 'image/png', 1, '\x00', NOW() - INTERVAL '2 days') RETURNING id`, f.teamProject)
		src := `<img src="/api/projects/` + f.teamProject + `/images/` + shared + `">`
		item := create("Pictured", "story", "", src)
		gameID, copyID := newGame(), newGame()
		require.NoError(t, add(gameID, member, item))
		story := games.GetStories(gameID, "")[0]
		// as when a story is imported from another game
		copied, err := games.CreateStory(copyID, "copy", "Story", "", "", story.Description, "", 1)
		require.NoError(t, err)
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, item.ID, member, true))

		kept := func() bool {
			// storing an image tidies up the ones nothing shows
			_, err := items.CreateImage(ctx, f.teamProject, member,
				thunderdome.ProjectImage{ContentType: "image/png", Data: []byte{0}}, thunderdome.ProjectImagesMaxTotalBytes)
			require.NoError(t, err)
			var found bool
			require.NoError(t, d.DB.QueryRow(
				`SELECT EXISTS (SELECT 1 FROM thunderdome.project_image WHERE id = $1)`, shared).Scan(&found))

			return found
		}
		assert.True(t, kept(), "shown by both games")
		require.NoError(t, games.DeleteGame(gameID))
		assert.True(t, kept(), "shown by the copy")
		_, err = games.UpdateStory(copyID, copied[0].ID, "copy", "Story", "", "", "<p>no picture</p>", "", 1)
		require.NoError(t, err)
		assert.False(t, kept(), "no longer shown")
	})

	t.Run("deleting either side drops the link", func(t *testing.T) {
		gameID := newGame()
		item := create("Gone", "story", "", "")
		require.NoError(t, add(gameID, member, item))
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, item.ID, member, true))
		assert.Len(t, games.GetStories(gameID, ""), 1, "the story stays")
		require.NoError(t, games.DeleteGame(gameID))
	})
}
