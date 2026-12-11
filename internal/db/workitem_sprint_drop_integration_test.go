package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Completing a sprint can drop its unfinished work, and reopening it takes that back
func TestWorkItemSprintDrop(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	status := func(key string) string { return findLookup(lookups.Statuses, key).ID }
	wontDo, done, canceled := status("wont-do"), status("done"), status("canceled")
	toDo := lookups.Statuses[0].ID
	inProgress := ""
	for _, entry := range lookups.Statuses {
		if entry.Category == thunderdome.ItemCategoryInProgress {
			inProgress = entry.ID
			break
		}
	}
	require.NotEmpty(t, inProgress)

	create := func(title string, typeKey string, parentID string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, ActorID: author,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	move := func(item *thunderdome.Item, statusID string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, statusID, "", ""))
	}
	get := func(item *thunderdome.Item) *thunderdome.Item {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return found
	}

	story := create("unfinished story", "story", "")
	started := create("started story", "story", "")
	move(started, inProgress)
	finished := create("finished story", "story", "")
	epic := create("unfinished epic", "epic", "")

	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "Cut short"})
	require.NoError(t, err)
	for _, item := range []*thunderdome.Item{story, started, finished, epic} {
		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{item.ID}, sprint.ID, false,
			"", ""))
	}
	today := time.Now().UTC()
	require.NoError(t, items.StartSprint(ctx, f.teamProject, sprint.ID, today.Format(time.DateOnly),
		today.AddDate(0, 0, 14).Format(time.DateOnly)))
	move(finished, done)

	// under the epic but outside the sprint
	child := create("child story", "story", epic.ID)
	require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{child.ID}, "", false, "", ""))
	grandchild := create("grandchild", "sub-task", child.ID)
	require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{grandchild.ID}, "", false, "", ""))
	doneChild := create("done child", "story", epic.ID)
	require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{doneChild.ID}, "", false, "", ""))
	move(doneChild, done)
	// under finished work, which drops nothing
	leftover := create("under finished work", "sub-task", finished.ID)
	require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{leftover.ID}, "", false, "", ""))

	t.Run("says how many sub-items outside the sprint go too", func(t *testing.T) {
		preview, err := items.GetSprintDropPreview(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		assert.Equal(t, 2, preview.SubItems)
	})

	t.Run("only takes a status that doesn't deliver", func(t *testing.T) {
		for _, id := range []string{done, toDo, "6f1c7e0a-0000-4000-8000-000000000001"} {
			_, err := items.DropSprint(ctx, f.teamProject, sprint.ID, author, id)
			assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid)
		}
	})

	kept, err := items.DropSprint(ctx, f.teamProject, sprint.ID, author, wontDo)
	require.NoError(t, err)
	assert.Empty(t, kept)

	t.Run("drops the unfinished work and what is under it", func(t *testing.T) {
		for _, item := range []*thunderdome.Item{story, started, epic, child, grandchild} {
			assert.Equal(t, wontDo, get(item).StatusID, item.Title)
		}
		assert.Equal(t, done, get(finished).StatusID)
		assert.Equal(t, done, get(doneChild).StatusID)
		assert.Equal(t, toDo, get(leftover).StatusID)
	})

	t.Run("keeps what it dropped in the sprint's record", func(t *testing.T) {
		assert.Equal(t, sprint.ID, *get(story).SprintID)
		assert.Nil(t, get(child).SprintID)

		report, err := items.ListSprintReport(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		dropped := make([]string, 0)
		for _, row := range report {
			if row.Dropped {
				dropped = append(dropped, row.Title)
			}
		}
		assert.ElementsMatch(t, []string{"unfinished story", "started story", "unfinished epic"}, dropped)
	})

	// changed since, so reopening leaves them alone
	move(started, canceled)
	move(grandchild, toDo)
	move(grandchild, wontDo)

	require.NoError(t, items.ReopenSprint(ctx, f.teamProject, sprint.ID, author))

	t.Run("reopening gives back the status of what hasn't changed since", func(t *testing.T) {
		assert.Equal(t, toDo, get(story).StatusID)
		assert.Equal(t, toDo, get(epic).StatusID)
		assert.Equal(t, toDo, get(child).StatusID)
		assert.Equal(t, canceled, get(started).StatusID)
		assert.Equal(t, wontDo, get(grandchild).StatusID)
	})

	t.Run("an item its workflow keeps from the status goes to the backlog", func(t *testing.T) {
		scope := thunderdome.ItemScope{TeamID: f.team}
		typeID := findLookup(lookups.Types, "story").ID
		workflow := thunderdome.ItemWorkflow{
			TypeID:      typeID,
			Transitions: []*thunderdome.ItemWorkflowTransition{{FromStatusID: toDo, ToStatusID: inProgress}},
		}
		require.NoError(t, workflow.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, scope, workflow))

		kept, err := items.DropSprint(ctx, f.teamProject, sprint.ID, author, wontDo)
		require.NoError(t, err)

		titles := make([]string, 0, len(kept))
		for _, item := range kept {
			titles = append(titles, item.Title)
		}
		// the epic isn't bound by the story workflow, the story under it is and stays where it was
		assert.ElementsMatch(t, []string{"unfinished story", "child story"}, titles)
		assert.Equal(t, toDo, get(story).StatusID)
		assert.Nil(t, get(story).SprintID)
		assert.Equal(t, wontDo, get(epic).StatusID)
		assert.Equal(t, toDo, get(child).StatusID)
	})
}
