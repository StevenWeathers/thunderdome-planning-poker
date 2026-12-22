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

// Work closed without being delivered is closed, but doesn't count as finished
func TestWorkItemNotDelivered(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	status := func(key string) string { return findLookup(lookups.Statuses, key).ID }
	create := func(title string, typeKey string, parentID string, points string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, StoryPoints: points,
			ActorID: author,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	move := func(item *thunderdome.Item, key string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, status(key), "", ""))
	}

	t.Run("the default statuses say which drop work", func(t *testing.T) {
		for _, entry := range lookups.Statuses {
			expected := entry.Key == "canceled" || entry.Key == "wont-do" || entry.Key == "duplicate"
			assert.Equal(t, expected, entry.NotDelivered, entry.Key)
		}
	})

	t.Run("a custom done status can be set to drop work", func(t *testing.T) {
		scope := thunderdome.ItemScope{TeamID: f.team}
		// last in order, as new items take the first status
		entry := &thunderdome.ItemLookup{Name: "Abandoned", Category: "done", NotDelivered: true, SortOrder: 1000}
		require.NoError(t, thunderdome.NormalizeItemLookup(entry))
		require.NoError(t, items.CreateItemLookup(ctx, scope, thunderdome.ItemLookupStatus, entry))

		saved, err := items.GetItemLookups(ctx, scope)
		require.NoError(t, err)
		assert.True(t, findLookup(saved.Statuses, "abandoned").NotDelivered)

		entry.NotDelivered = false
		require.NoError(t, items.UpdateItemLookup(ctx, scope, thunderdome.ItemLookupStatus, entry))
		saved, err = items.GetItemLookups(ctx, scope)
		require.NoError(t, err)
		assert.False(t, findLookup(saved.Statuses, "abandoned").NotDelivered)
	})

	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "Dropping"})
	require.NoError(t, err)
	delivered := create("delivered", "story", "", "3")
	dropped := create("dropped", "story", "", "5")
	open := create("open", "story", "", "2")
	for _, item := range []*thunderdome.Item{delivered, dropped, open} {
		require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{item.ID}, sprint.ID, false,
			"", ""))
	}
	// a database clock that steps back, as Docker Desktop's can, would put what follows before the start
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item_history SET created_at = created_at - INTERVAL '1 minute'`)
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET created_at = created_at - INTERVAL '1 minute'`)
	require.NoError(t, err)
	today := time.Now().UTC()
	require.NoError(t, items.StartSprint(ctx, f.teamProject, sprint.ID, today.Format(time.DateOnly),
		today.AddDate(0, 0, 7).Format(time.DateOnly)))
	move(delivered, "done")
	move(dropped, "canceled")

	progress := thunderdome.ItemProgress{ToDo: 1, Done: 1, Points: 5, DonePoints: 3}

	t.Run("progress leaves dropped work out", func(t *testing.T) {
		running, err := items.GetSprint(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		assert.Equal(t, progress, running.Progress)

		summary, err := items.GetWorkSummary(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, progress, *summary)
	})

	t.Run("burndown takes it out of the scope", func(t *testing.T) {
		report, err := items.GetSprintBurndown(ctx, f.teamProject, sprint.ID, 0)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.Amount{Items: 3, Points: 10}, report.Start, "it was part of what was started")

		var last *thunderdome.BurndownDay
		for _, day := range report.Days {
			if day.Total != nil {
				last = day
			}
		}
		require.NotNil(t, last)
		assert.Equal(t, thunderdome.Amount{Items: 2, Points: 5}, *last.Total)
		assert.Equal(t, thunderdome.Amount{Items: 1, Points: 2}, *last.Remaining)
	})

	t.Run("cycle time leaves it out", func(t *testing.T) {
		times, err := items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30})
		require.NoError(t, err)
		require.Len(t, times, 1)
		assert.Equal(t, delivered.ID, times[0].ID)
	})

	require.NoError(t, completeSprint(items, ctx, f.teamProject, sprint.ID, author,
		thunderdome.SprintUnfinishedBacklog, ""))

	t.Run("velocity counts it as committed but not completed", func(t *testing.T) {
		velocity, err := items.ListVelocity(ctx, f.teamProject, "")
		require.NoError(t, err)
		require.Len(t, velocity, 1)
		assert.Equal(t, thunderdome.Amount{Items: 3, Points: 10}, velocity[0].Committed)
		assert.Equal(t, thunderdome.Amount{Items: 1, Points: 3}, velocity[0].Completed)
	})

	t.Run("the sprint report lists it as dropped", func(t *testing.T) {
		report, err := items.ListSprintReport(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		require.Len(t, report, 3)
		for _, entry := range report {
			assert.Equal(t, entry.ID == delivered.ID, entry.Done, entry.Title)
			assert.Equal(t, entry.ID == dropped.ID, entry.Dropped, entry.Title)
		}

		completed, err := items.GetSprint(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		assert.Equal(t, progress, completed.Progress)
	})

	t.Run("a parent is closed as delivered only when something under it was", func(t *testing.T) {
		require.NoError(t, items.SetProjectAutomation(ctx, f.teamProject,
			thunderdome.ProjectAutomation{CloseParentWhenDone: true}))
		statusOf := func(item *thunderdome.Item) string {
			saved, err := items.GetItem(ctx, f.teamProject, item.ID)
			require.NoError(t, err)

			return saved.StatusID
		}

		abandoned := create("abandoned", "story", "", "")
		first := create("first", "sub-task", abandoned.ID, "")
		second := create("second", "sub-task", abandoned.ID, "")
		move(first, "wont-do")
		move(second, "canceled")
		assert.Contains(t, []string{status("canceled"), status("wont-do"), status("duplicate")}, statusOf(abandoned))

		partly := create("partly", "story", "", "")
		built := create("built", "sub-task", partly.ID, "")
		cut := create("cut", "sub-task", partly.ID, "")
		move(built, "done")
		move(cut, "canceled")
		assert.Equal(t, status("done"), statusOf(partly))
	})
}
