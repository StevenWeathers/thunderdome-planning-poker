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

func TestWorkItemBulkChange(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, author)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	done := findLookup(lookups.Statuses, "done").ID
	create := func(title string, typeKey string, parentID string, labels ...string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, Labels: labels,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	get := func(item *thunderdome.Item) *thunderdome.Item {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return found
	}
	change := func(c thunderdome.ItemBulkChange, changed ...*thunderdome.Item) error {
		ids := make([]string, 0, len(changed))
		for _, item := range changed {
			ids = append(ids, item.ID)
		}
		c.ActorID = author

		return items.ChangeItems(ctx, f.teamProject, ids, c)
	}

	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "One"})
	require.NoError(t, err)

	t.Run("changes each item, keeping what isn't named", func(t *testing.T) {
		first := create("first", "story", "", "keep", "drop")
		second := create("second", "task", "", "API")
		assignees := []string{author}

		require.NoError(t, change(thunderdome.ItemBulkChange{
			StatusID: &done, SprintID: &sprint.ID, AssigneeIDs: &assignees,
			AddLabels: []string{"api"}, RemoveLabels: []string{"DROP"},
		}, first, second))

		for _, item := range []*thunderdome.Item{get(first), get(second)} {
			assert.Equal(t, done, item.StatusID, item.Title)
			assert.Equal(t, sprint.ID, *item.SprintID, item.Title)
			require.Len(t, item.Assignees, 1, item.Title)
			assert.Equal(t, author, item.Assignees[0].ID)
		}
		// written as the project already does
		assert.Equal(t, []string{"keep", "API"}, get(first).Labels)
		assert.Equal(t, []string{"API"}, get(second).Labels)

		before := get(first).UpdatedAt
		require.NoError(t, change(thunderdome.ItemBulkChange{StatusID: &done, SprintID: &sprint.ID}, first))
		assert.Equal(t, before, get(first).UpdatedAt, "an item already so is left untouched")

		empty, none := "", []string{}
		require.NoError(t, change(thunderdome.ItemBulkChange{SprintID: &empty, AssigneeIDs: &none}, first))
		assert.Nil(t, get(first).SprintID)
		assert.Empty(t, get(first).Assignees)
		assert.Equal(t, done, get(first).StatusID)
	})

	t.Run("changes nothing when any item can't be changed", func(t *testing.T) {
		fine := create("fine", "story", "")
		full := create("full", "story", "", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10")

		err := change(thunderdome.ItemBulkChange{AddLabels: []string{"one more"}}, fine, full)

		assert.ErrorIs(t, err, thunderdome.ErrItemLabelInvalid)
		assert.Empty(t, get(fine).Labels)
	})

	t.Run("archives items with those under them, after changing them", func(t *testing.T) {
		epic := create("epic", "epic", "")
		story := create("story", "story", epic.ID)
		below := create("below", "sub-task", story.ID)

		require.NoError(t, change(thunderdome.ItemBulkChange{StatusID: &done, Archive: true}, epic, story))

		for _, item := range []*thunderdome.Item{epic, story, below} {
			assert.NotNil(t, get(item).ArchivedAt, item.Title)
		}
		assert.Equal(t, done, get(story).StatusID)
		assert.NotEqual(t, done, get(below).StatusID)
		assert.ErrorIs(t, change(thunderdome.ItemBulkChange{StatusID: &done}, epic), thunderdome.ErrItemArchived)
	})

	t.Run("only reaches items of the project", func(t *testing.T) {
		item := create("mine", "story", "")

		err := items.ChangeItems(ctx, f.soloProject, []string{item.ID},
			thunderdome.ItemBulkChange{Archive: true, ActorID: author})

		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		assert.Nil(t, get(item).ArchivedAt)
	})
}
