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

func TestWorkItemReports(t *testing.T) {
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
	move := func(item *thunderdome.Item, status string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author,
			findLookup(lookups.Statuses, status).ID, "", ""))
	}
	set := func(sprintID string, list ...*thunderdome.Item) {
		for _, item := range list {
			require.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{item.ID}, sprintID, false,
				"", ""))
		}
	}
	// moves what has been recorded of the project back in time, as though it happened days ago
	age := func(days int) {
		interval := time.Duration(days) * 24 * time.Hour
		seconds := interval.Seconds()
		exec(`UPDATE thunderdome.project_item_history SET created_at = created_at - make_interval(secs => $1)`, seconds)
		exec(`UPDATE thunderdome.project_item SET created_at = created_at - make_interval(secs => $1)`, seconds)
		exec(`UPDATE thunderdome.project_sprint SET started_at = started_at - make_interval(secs => $1),
			completed_at = completed_at - make_interval(secs => $1)`, seconds)
	}
	var today time.Time
	require.NoError(t, d.DB.QueryRow(`SELECT NOW()`).Scan(&today))
	date := func(daysAgo int) string { return today.UTC().AddDate(0, 0, -daysAgo).Format(time.DateOnly) }

	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "Reported"})
	require.NoError(t, err)

	_, err = items.GetSprintBurndown(ctx, f.teamProject, sprint.ID, 0)
	assert.ErrorIs(t, err, thunderdome.ErrSprintNotActive, "nothing to follow before it starts")
	_, err = items.GetSprintBurndown(ctx, f.soloProject, sprint.ID, 0)
	assert.ErrorIs(t, err, thunderdome.ErrSprintNotFound)

	// the story's points give way to its sub-task's
	story := create("story", "story", "", "8")
	sub := create("sub", "sub-task", story.ID, "3")
	skips := create("skips", "story", "", "5")
	later := create("later", "story", "", "2")
	set(sprint.ID, story, sub, skips)
	// the history compares what happened before the start with when it started, which a database clock that steps
	// back, as Docker Desktop's can, would get wrong for things done moments apart
	exec(`UPDATE thunderdome.project_item_history SET created_at = created_at - INTERVAL '1 minute'`)
	exec(`UPDATE thunderdome.project_item SET created_at = created_at - INTERVAL '1 minute'`)
	require.NoError(t, items.StartSprint(ctx, f.teamProject, sprint.ID, date(4), date(-3)))
	age(2)

	// two days ago the sub-task was started and another item added
	move(sub, "in-progress")
	set(sprint.ID, later)
	age(1)

	// yesterday it was finished, and one item went straight to done
	move(sub, "done")
	move(skips, "done")
	age(1)

	amount := func(items float64, points float64) thunderdome.Amount {
		return thunderdome.Amount{Items: items, Points: points}
	}

	t.Run("follows the sprint from its history", func(t *testing.T) {
		report, err := items.GetSprintBurndown(ctx, f.teamProject, sprint.ID, 0)
		require.NoError(t, err)
		assert.Equal(t, amount(3, 8), report.Start)

		byDate := make(map[string]*thunderdome.BurndownDay)
		for _, day := range report.Days {
			byDate[day.Date] = day
		}
		assert.Equal(t, amount(3, 8), *byDate[date(4)].Remaining)
		assert.Equal(t, amount(4, 10), *byDate[date(2)].Remaining)
		assert.Equal(t, amount(2, 2), *byDate[date(1)].Remaining)
		assert.Equal(t, amount(4, 10), *byDate[date(0)].Total)
		assert.Nil(t, byDate[date(-1)].Remaining)
	})

	require.NoError(t, completeSprint(items, ctx, f.teamProject, sprint.ID, author,
		thunderdome.SprintUnfinishedBacklog, ""))

	t.Run("a completed sprint ends as it was before moving the unfinished out", func(t *testing.T) {
		report, err := items.GetSprintBurndown(ctx, f.teamProject, sprint.ID, 0)
		require.NoError(t, err)

		var last *thunderdome.BurndownDay
		for _, day := range report.Days {
			if day.Remaining != nil {
				last = day
			}
		}
		require.NotNil(t, last)
		assert.Equal(t, amount(2, 2), *last.Remaining)
		assert.Equal(t, amount(4, 10), *last.Total)
	})

	t.Run("velocity counts what was committed and finished", func(t *testing.T) {
		velocity, err := items.ListVelocity(ctx, f.teamProject, "")
		require.NoError(t, err)
		require.Len(t, velocity, 1)
		assert.Equal(t, "Reported", velocity[0].Name)
		assert.Equal(t, amount(3, 8), velocity[0].Committed)
		assert.Equal(t, amount(2, 8), velocity[0].Completed)

		none, err := items.ListVelocity(ctx, f.soloProject, "")
		require.NoError(t, err)
		assert.Empty(t, none)
	})

	t.Run("cycle and lead time of what is done", func(t *testing.T) {
		list, err := items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30})
		require.NoError(t, err)
		require.Len(t, list, 2)
		byTitle := map[string]*thunderdome.CycleTimeItem{list[0].Title: list[0], list[1].Title: list[1]}

		// created four days ago, started two days ago, finished yesterday
		require.NotNil(t, byTitle["sub"].CycleDays)
		assert.InDelta(t, 1, *byTitle["sub"].CycleDays, 0.01)
		assert.InDelta(t, 3, byTitle["sub"].LeadDays, 0.01)
		assert.Nil(t, byTitle["skips"].CycleDays, "never in progress")

		typed, err := items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{
			Days: 30, TypeID: findLookup(lookups.Types, "sub-task").ID,
		})
		require.NoError(t, err)
		assert.Len(t, typed, 1)

		// finished again later, the last finish counts
		move(sub, "in-progress")
		listed, err := items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30})
		require.NoError(t, err)
		assert.Len(t, listed, 1, "not done any more")
		move(sub, "done")
		listed, err = items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{
			Days: 30, TypeID: findLookup(lookups.Types, "sub-task").ID,
		})
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.InDelta(t, 2, *listed[0].CycleDays, 0.01)

		age(40)
		old, err := items.ListCycleTimes(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30})
		require.NoError(t, err)
		assert.Empty(t, old)
	})
}
