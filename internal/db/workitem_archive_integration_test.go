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

func TestWorkItemArchive(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := func(title string, typeKey string, parentID string, labels ...string) thunderdome.ItemInput {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, Labels: labels,
		}
		require.NoError(t, in.Normalize())

		return in
	}
	create := func(in thunderdome.ItemInput) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	titles := func(archived bool) []string {
		found, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Archived: archived}, 100, 0)
		require.NoError(t, err)
		assert.Len(t, found, count)
		result := make([]string, 0, len(found))
		for _, item := range found {
			assert.Equal(t, archived, item.ArchivedAt != nil, item.Title)
			result = append(result, item.Title)
		}

		return result
	}
	archive := func(item *thunderdome.Item) {
		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, item.ID, author))
	}
	restore := func(item *thunderdome.Item) {
		require.NoError(t, items.RestoreItem(ctx, f.teamProject, item.ID, author))
	}
	latest := func(item *thunderdome.Item) *thunderdome.ItemHistoryEntry {
		entries, _, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 1, 0)
		require.NoError(t, err)
		require.Len(t, entries, 1)

		return entries[0]
	}

	epic := create(input("epic", "epic", "", "old"))
	story := create(input("story", "story", epic.ID))
	sub := create(input("sub", "sub-task", story.ID))
	early := create(input("early", "story", epic.ID))
	other := create(input("other", "story", "", "kept"))

	comment, err := items.CreateItemComment(ctx, f.teamProject, story.ID, author, "", "<p>before</p>")
	require.NoError(t, err)

	archive(early)
	archive(epic)

	t.Run("takes the items under it out of the listing", func(t *testing.T) {
		assert.Equal(t, []string{"other"}, titles(false))
		assert.Equal(t, []string{"epic", "story", "sub", "early"}, titles(true))

		labels, err := items.ListItemLabels(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, []string{"kept"}, labels)
	})

	t.Run("keeps history, naming what an item was archived with", func(t *testing.T) {
		entry := latest(epic)
		assert.Equal(t, thunderdome.ItemHistoryArchived, entry.Field)
		assert.Equal(t, author, entry.User.ID)
		assert.Empty(t, entry.To)

		entry = latest(sub)
		assert.Equal(t, thunderdome.ItemHistoryArchived, entry.Field)
		require.Len(t, entry.To, 1)
		assert.Equal(t, epic.ItemKey, entry.To[0].Name)

		// archiving again changes nothing
		archive(story)
		assert.Equal(t, entry.ID, latest(sub).ID)
	})

	t.Run("an archived item can be read but not changed", func(t *testing.T) {
		found, err := items.GetItem(ctx, f.teamProject, story.ID)
		require.NoError(t, err)
		assert.NotNil(t, found.ArchivedAt)

		_, err = items.UpdateItem(ctx, f.teamProject, story.ID, input("renamed", "story", epic.ID))
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		assert.ErrorIs(t, items.MoveItem(ctx, f.teamProject, story.ID, author, "", other.ID, ""),
			thunderdome.ErrItemArchived)
		assert.ErrorIs(t, items.RankItem(ctx, f.teamProject, story.ID, other.ID, ""), thunderdome.ErrItemArchived)
		_, err = items.CreateItemComment(ctx, f.teamProject, story.ID, author, "", "<p>after</p>")
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		_, err = items.UpdateItemComment(ctx, f.teamProject, story.ID, comment.ID, author, "<p>after</p>")
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		comments, err := items.ListItemComments(ctx, f.teamProject, story.ID)
		require.NoError(t, err)
		assert.Len(t, comments, 1)

		_, err = items.CreateItem(ctx, f.teamProject, author, input("child", "story", epic.ID))
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)
		_, err = items.UpdateItem(ctx, f.teamProject, other.ID, input("other", "story", epic.ID))
		assert.ErrorIs(t, err, thunderdome.ErrItemParentInvalid)
	})

	t.Run("restoring needs an active parent", func(t *testing.T) {
		assert.ErrorIs(t, items.RestoreItem(ctx, f.teamProject, sub.ID, author), thunderdome.ErrItemParentArchived)
		assert.ErrorIs(t, items.RestoreItem(ctx, f.soloProject, epic.ID, author), thunderdome.ErrItemNotFound)
	})

	t.Run("restores what was archived together", func(t *testing.T) {
		restore(epic)
		assert.Equal(t, []string{"epic", "story", "sub", "other"}, titles(false))
		assert.Equal(t, []string{"early"}, titles(true), "archived on its own before")
		assert.Equal(t, thunderdome.ItemHistoryRestored, latest(sub).Field)

		restore(early)
		assert.Empty(t, titles(true))
		assert.Empty(t, latest(early).To)
	})

	t.Run("part of what was archived together can come back alone once its parent has gone", func(t *testing.T) {
		archive(epic)
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, epic.ID, author, false))
		assert.Equal(t, []string{"story", "sub", "early"}, titles(true))

		restore(story)
		assert.Equal(t, []string{"story", "sub", "other"}, titles(false))
		assert.Equal(t, []string{"early"}, titles(true))
	})
}
