package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCloneItem(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	owner, cloner := insertUser(t, d), insertUser(t, d)
	for _, id := range []string{owner, cloner} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, id)
		require.NoError(t, err)
	}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(in thunderdome.ItemInput) *thunderdome.Item {
		in.ActorID = owner
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, owner, in)
		require.NoError(t, err)
		return item
	}

	epic := create(thunderdome.ItemInput{Title: "Epic", TypeID: findLookup(lookups.Types, "epic").ID})
	source := create(thunderdome.ItemInput{
		Title: "Login fails", Description: "<p>Steps</p>", TypeID: findLookup(lookups.Types, "bug").ID,
		ParentID: epic.ID, PriorityID: findLookup(lookups.Priorities, "high").ID, StoryPoints: "5",
		StartDate: "2026-01-02", EndDate: "2026-01-09", ExternalReferenceID: "JIRA-1",
		AssigneeIDs: []string{owner}, Labels: []string{"web", "urgent"},
	})
	// things that belong to the original alone
	create(thunderdome.ItemInput{Title: "Sub-item", TypeID: findLookup(lookups.Types, "sub-task").ID, ParentID: source.ID})
	_, err = items.CreateItemComment(ctx, f.teamProject, source.ID, owner, "", "<p>a comment</p>")
	require.NoError(t, err)
	_, err = items.CreateItemWebLink(ctx, f.teamProject, source.ID, owner,
		thunderdome.ItemWebLinkInput{URL: "https://example.com", Title: "Doc"})
	require.NoError(t, err)
	_, err = items.SetItemFlag(ctx, f.teamProject, source.ID, owner, "stuck")
	require.NoError(t, err)

	t.Run("the copy has the fields that make the item and belongs to whoever cloned it", func(t *testing.T) {
		clone, err := items.CloneItem(ctx, f.teamProject, source.ID, cloner, "")
		require.NoError(t, err)

		assert.NotEqual(t, source.ID, clone.ID)
		assert.NotEqual(t, source.ItemKey, clone.ItemKey)
		assert.Equal(t, "Clone of Login fails", clone.Title)
		assert.Equal(t, "<p>Steps</p>", clone.Description)
		assert.Equal(t, source.TypeID, clone.TypeID)
		assert.Equal(t, source.PriorityID, clone.PriorityID)
		assert.Equal(t, "5", clone.StoryPoints)
		assert.ElementsMatch(t, []string{"web", "urgent"}, clone.Labels)
		require.NotNil(t, clone.ParentID)
		assert.Equal(t, epic.ID, *clone.ParentID)
		require.Len(t, clone.Assignees, 1)
		assert.Equal(t, owner, clone.Assignees[0].ID)
		require.NotNil(t, clone.Reporter)
		assert.Equal(t, cloner, clone.Reporter.ID)
		assert.Greater(t, clone.Rank, source.Rank, "goes to the end of the project's order")
	})

	t.Run("what belongs to the original alone is left", func(t *testing.T) {
		clone, err := items.CloneItem(ctx, f.teamProject, source.ID, cloner, "Copy")
		require.NoError(t, err)

		assert.Nil(t, clone.Flag)
		assert.Empty(t, clone.StartDate)
		assert.Empty(t, clone.EndDate)
		assert.Empty(t, clone.ExternalReferenceID)

		children, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{ParentID: clone.ID}, 10, 0)
		require.NoError(t, err)
		assert.Empty(t, children)
		comments, err := items.ListItemComments(ctx, f.teamProject, clone.ID)
		require.NoError(t, err)
		assert.Empty(t, comments)
		links, err := items.ListItemWebLinks(ctx, f.teamProject, clone.ID)
		require.NoError(t, err)
		assert.Empty(t, links)
	})

	t.Run("the original is as it was", func(t *testing.T) {
		got, err := items.GetItem(ctx, f.teamProject, source.ID)
		require.NoError(t, err)
		assert.Equal(t, "Login fails", got.Title)
		require.NotNil(t, got.Flag)
		assert.Equal(t, "2026-01-02", got.StartDate)
	})

	t.Run("a title can be given, and one that is too long is refused", func(t *testing.T) {
		clone, err := items.CloneItem(ctx, f.teamProject, source.ID, cloner, "  Login fails again ")
		require.NoError(t, err)
		assert.Equal(t, "Login fails again", clone.Title)

		_, err = items.CloneItem(ctx, f.teamProject, source.ID, cloner, strings.Repeat("a", thunderdome.ItemTitleMaxLength+1))
		assert.ErrorIs(t, err, thunderdome.ErrItemInvalid)
	})

	t.Run("a long title is shortened for the default name", func(t *testing.T) {
		long := create(thunderdome.ItemInput{
			Title: strings.Repeat("é", thunderdome.ItemTitleMaxLength), TypeID: findLookup(lookups.Types, "task").ID,
		})
		clone, err := items.CloneItem(ctx, f.teamProject, long.ID, cloner, "")
		require.NoError(t, err)
		assert.Len(t, []rune(clone.Title), thunderdome.ItemTitleMaxLength)
		assert.True(t, strings.HasPrefix(clone.Title, "Clone of "))
	})

	t.Run("an item of another project, or none, can't be cloned", func(t *testing.T) {
		_, err := items.CloneItem(ctx, f.orgProject, source.ID, cloner, "")
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.CloneItem(ctx, f.teamProject, "00000000-0000-0000-0000-000000000000", cloner, "")
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
	})

	t.Run("the copy of an archived item is active", func(t *testing.T) {
		old := create(thunderdome.ItemInput{Title: "Old", TypeID: findLookup(lookups.Types, "task").ID})
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, old.ID)
		require.NoError(t, err)

		clone, err := items.CloneItem(ctx, f.teamProject, old.ID, cloner, "")
		require.NoError(t, err)
		assert.Nil(t, clone.ArchivedAt)
	})
}
