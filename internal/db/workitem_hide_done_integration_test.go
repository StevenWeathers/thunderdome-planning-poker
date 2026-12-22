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

// A board leaves out done work of completed sprints, and other work done longer ago than the project says
func TestWorkItemHideOldDone(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "story").ID, ActorID: author}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	move := func(item *thunderdome.Item, status string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author,
			findLookup(lookups.Statuses, status).ID, "", ""))
	}
	// makes everything recorded of an item as though it happened days ago
	age := func(item *thunderdome.Item, days int) {
		exec(`UPDATE thunderdome.project_item_history SET created_at = created_at - make_interval(days => $2)
			WHERE item_id = $1`, item.ID, days)
		exec(`UPDATE thunderdome.project_item SET created_at = created_at - make_interval(days => $2) WHERE id = $1`,
			item.ID, days)
	}
	sprint := func(name string, list ...*thunderdome.Item) *thunderdome.Sprint {
		created, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: name})
		require.NoError(t, err)
		for _, item := range list {
			require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{item.ID}, created.ID, false,
				"", ""))
		}

		return created
	}
	start := func(s *thunderdome.Sprint) {
		today := time.Now().UTC()
		require.NoError(t, items.StartSprint(ctx, f.teamProject, s.ID, today.Format(time.DateOnly),
			today.AddDate(0, 0, 14).Format(time.DateOnly)))
	}
	shown := func(hide bool) []string {
		list, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{HideOldDone: hide}, 100, 0)
		require.NoError(t, err)
		assert.Len(t, list, count)
		titles := make([]string, 0, len(list))
		for _, item := range list {
			titles = append(titles, item.Title)
		}

		return titles
	}
	setDays := func(days int) {
		require.NoError(t, items.SetBoardSettings(ctx, f.teamProject, "", thunderdome.BoardSettings{
			ColumnMode: thunderdome.BoardColumnModeCategory, HideDoneAfterDays: &days,
		}))
	}

	oldOpen := create("old open")
	age(oldOpen, 100)

	recent := create("done recently")
	move(recent, "done")
	age(recent, 13)

	old := create("done long ago")
	move(old, "done")
	age(old, 15)

	// created long ago but only just finished
	late := create("finished late")
	age(late, 100)
	move(late, "done")

	// a change between done statuses doesn't start the wait again
	changed := create("canceled after done")
	move(changed, "done")
	age(changed, 20)
	move(changed, "canceled")

	// as an imported item, with nothing saying when it was done
	imported := create("no record")
	move(imported, "done")
	exec(`DELETE FROM thunderdome.project_item_history WHERE item_id = $1`, imported.ID)
	exec(`UPDATE thunderdome.project_item SET created_at = NOW() - INTERVAL '15 days' WHERE id = $1`, imported.ID)

	inPlanned := create("old in a planned sprint")
	move(inPlanned, "done")
	age(inPlanned, 15)

	inActive := create("old in the running sprint")
	move(inActive, "done")
	age(inActive, 15)

	finished := create("just done in the sprint")
	unfinished := create("open in the sprint")

	sprint("Next", inPlanned)
	running := sprint("Now", inActive, finished, unfinished)
	start(running)
	move(finished, "done")

	t.Run("everything is listed unless asked to hide", func(t *testing.T) {
		assert.Len(t, shown(false), 10)
	})

	t.Run("old done work is hidden, other than in the running sprint", func(t *testing.T) {
		assert.ElementsMatch(t, []string{
			"old open", "done recently", "finished late", "old in the running sprint", "just done in the sprint",
			"open in the sprint",
		}, shown(true))
	})

	t.Run("the days are the project's to set", func(t *testing.T) {
		setDays(30)
		assert.Contains(t, shown(true), "done long ago")

		setDays(1)
		assert.NotContains(t, shown(true), "done recently")

		setDays(0)
		assert.Len(t, shown(true), 10, "never hides")

		// saving without the days keeps them
		require.NoError(t, items.SetBoardSettings(ctx, f.teamProject, "",
			thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeStatus}))
		settings, err := items.GetBoardSettings(ctx, f.teamProject, "")
		require.NoError(t, err)
		require.NotNil(t, settings.HideDoneAfterDays)
		assert.Zero(t, *settings.HideDoneAfterDays)
	})

	require.NoError(t, completeSprint(items, ctx, f.teamProject, running.ID, author,
		thunderdome.SprintUnfinishedBacklog, ""))

	t.Run("completing a sprint hides its done work, however the days are set", func(t *testing.T) {
		list := shown(true)
		assert.NotContains(t, list, "just done in the sprint")
		assert.NotContains(t, list, "old in the running sprint")
		assert.Contains(t, list, "open in the sprint")
	})

	t.Run("reopening it brings them back", func(t *testing.T) {
		require.NoError(t, items.ReopenSprint(ctx, f.teamProject, running.ID, author))
		assert.Contains(t, shown(true), "just done in the sprint")
	})
}

func TestWorkItemHideOldDoneDefault(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	settings, err := items.GetBoardSettings(ctx, f.teamProject, "")
	require.NoError(t, err)
	require.NotNil(t, settings.HideDoneAfterDays)
	assert.Equal(t, thunderdome.BoardHideDoneDefaultDays, *settings.HideDoneAfterDays)
}
