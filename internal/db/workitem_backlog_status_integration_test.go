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

// Work in a project's backlog statuses stays off its board until it moves on or goes in a sprint
func TestWorkItemBacklogStatuses(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	var toDo, started []string
	for _, status := range lookups.Statuses {
		switch status.Category {
		case thunderdome.ItemCategoryToDo:
			toDo = append(toDo, status.ID)
		case thunderdome.ItemCategoryInProgress:
			started = append(started, status.ID)
		}
	}
	require.GreaterOrEqual(t, len(toDo), 2)
	require.NotEmpty(t, started)
	later, ready := toDo[0], toDo[1]

	create := func(title string, statusID string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, "story").ID, StatusID: statusID, ActorID: author,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	titles := func(filter thunderdome.ItemFilter) []string {
		list, count, err := items.ListItems(ctx, f.teamProject, filter, 100, 0)
		require.NoError(t, err)
		assert.Len(t, list, count)
		found := make([]string, 0, len(list))
		for _, item := range list {
			found = append(found, item.Title)
		}

		return found
	}
	save := func(ids []string) error {
		return items.SetBoardSettings(ctx, f.teamProject, "", thunderdome.BoardSettings{
			ColumnMode: thunderdome.BoardColumnModeCategory, BacklogStatusIDs: ids,
		})
	}
	saved := func() []string {
		settings, err := items.GetBoardSettings(ctx, f.teamProject, "")
		require.NoError(t, err)

		return settings.BacklogStatusIDs
	}

	create("idea", later)
	create("next", ready)
	create("doing", started[0])
	committed := create("committed idea", later)
	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "Next"})
	require.NoError(t, err)
	require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{committed.ID}, sprint.ID, false,
		"", ""))

	t.Run("a project has none until it chooses", func(t *testing.T) {
		assert.Empty(t, saved())
		assert.Len(t, titles(thunderdome.ItemFilter{HideBacklog: true}), 4)
		assert.Empty(t, titles(thunderdome.ItemFilter{Stage: thunderdome.ItemStageBacklog}))
	})

	t.Run("only To do statuses can be one, and not all of them", func(t *testing.T) {
		assert.ErrorIs(t, save([]string{started[0]}), thunderdome.ErrBoardBacklogStatusInvalid)
		assert.ErrorIs(t, save([]string{"6f1c7e0a-0000-4000-8000-000000000001"}),
			thunderdome.ErrBoardBacklogStatusInvalid)
		assert.ErrorIs(t, save(toDo), thunderdome.ErrBoardBacklogStatusInvalid)
		assert.Empty(t, saved())
	})

	require.NoError(t, save([]string{later}))

	t.Run("saving without them keeps them", func(t *testing.T) {
		require.NoError(t, save(nil))
		assert.Equal(t, []string{later}, saved())
	})

	t.Run("the board leaves them out", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"next", "doing"}, titles(thunderdome.ItemFilter{HideBacklog: true}))
		assert.Len(t, titles(thunderdome.ItemFilter{}), 4, "other lists keep them")
	})

	t.Run("a sprint shows all of its own", func(t *testing.T) {
		assert.Equal(t, []string{"committed idea"},
			titles(thunderdome.ItemFilter{HideBacklog: true, SprintID: sprint.ID}))
	})

	t.Run("unstarted work is split into backlog and ready", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"idea", "committed idea"},
			titles(thunderdome.ItemFilter{Stage: thunderdome.ItemStageBacklog}))
		assert.Equal(t, []string{"next"}, titles(thunderdome.ItemFilter{Stage: thunderdome.ItemStageReady}))
	})

	t.Run("choosing none puts everything back", func(t *testing.T) {
		require.NoError(t, save([]string{}))
		assert.Empty(t, saved())
		assert.Len(t, titles(thunderdome.ItemFilter{HideBacklog: true}), 4)
	})
}
