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

func TestWorkItemFlowReports(t *testing.T) {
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
	create := func(title string, typeKey string, points string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, StoryPoints: points, ActorID: author,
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
	// moves what has been recorded back in time, as though it happened days ago
	age := func(days int) {
		seconds := (time.Duration(days) * 24 * time.Hour).Seconds()
		exec(`UPDATE thunderdome.project_item_history SET created_at = created_at - make_interval(secs => $1)`, seconds)
		exec(`UPDATE thunderdome.project_item SET created_at = created_at - make_interval(secs => $1)`, seconds)
	}
	var today time.Time
	require.NoError(t, d.DB.QueryRow(`SELECT NOW()`).Scan(&today))
	date := func(daysAgo int) string { return today.UTC().AddDate(0, 0, -daysAgo).Format(time.DateOnly) }

	release, err := items.CreateRelease(ctx, f.teamProject, author,
		thunderdome.ReleaseInput{Name: "1.0", StartDate: date(3)})
	require.NoError(t, err)

	// three days ago two stories were created, and one of them put in the release
	first := create("first", "story", "5")
	second := create("second", "story", "3")
	require.NoError(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{first.ID}, release.ID, false, true))
	age(1)
	// two days ago the first was started and the second added to the release
	move(first, "in-progress")
	require.NoError(t, items.SetItemsRelease(ctx, f.teamProject, author, []string{second.ID}, release.ID, false, true))
	age(1)
	// yesterday the first was finished and a bug raised
	move(first, "done")
	create("bug", "bug", "")
	age(1)

	byDate := func(days []*thunderdome.FlowDay) map[string]*thunderdome.FlowDay {
		result := make(map[string]*thunderdome.FlowDay)
		for _, day := range days {
			result[day.Date] = day
		}
		return result
	}

	t.Run("cumulative flow replays the statuses", func(t *testing.T) {
		flow, err := items.GetCumulativeFlow(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30}, 0)
		require.NoError(t, err)
		require.Len(t, flow.Days, 30)
		days := byDate(flow.Days)

		assert.Equal(t, thunderdome.FlowDay{Date: date(3), ToDo: 2}, *days[date(3)])
		assert.Equal(t, thunderdome.FlowDay{Date: date(2), ToDo: 1, InProgress: 1}, *days[date(2)])
		assert.Equal(t, thunderdome.FlowDay{Date: date(0), ToDo: 2, Done: 1}, *days[date(0)])
		assert.Equal(t, 0, days[date(10)].ToDo+days[date(10)].InProgress+days[date(10)].Done)

		bugs, err := items.GetCumulativeFlow(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30, TypeID: findLookup(lookups.Types, "bug").ID}, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, byDate(bugs.Days)[date(0)].ToDo)

		other, err := items.GetCumulativeFlow(ctx, f.soloProject, thunderdome.ReportFilter{Days: 30}, 0)
		require.NoError(t, err)
		assert.Equal(t, 0, byDate(other.Days)[date(0)].ToDo)
	})

	t.Run("created and resolved count by day", func(t *testing.T) {
		report, err := items.GetCreatedResolved(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30}, 0)
		require.NoError(t, err)
		require.Len(t, report.Days, 30)
		days := make(map[string]*thunderdome.CreatedResolvedDay)
		for _, day := range report.Days {
			days[day.Date] = day
		}

		assert.Equal(t, 2, days[date(3)].Created)
		assert.Equal(t, 1, days[date(1)].Created)
		assert.Equal(t, 1, days[date(1)].Resolved)
		assert.Equal(t, 0, days[date(2)].Resolved, "starting work isn't resolving it")

		stories, err := items.GetCreatedResolved(ctx, f.teamProject, thunderdome.ReportFilter{Days: 30, TypeID: findLookup(lookups.Types, "bug").ID}, 0)
		require.NoError(t, err)
		created := 0
		for _, day := range stories.Days {
			created += day.Created
		}
		assert.Equal(t, 1, created)
	})

	t.Run("release burnup follows scope and what is done", func(t *testing.T) {
		burnup, err := items.GetReleaseBurnup(ctx, f.teamProject, release.ID, 0)
		require.NoError(t, err)
		days := make(map[string]*thunderdome.ReleaseBurnupDay)
		for _, day := range burnup.Days {
			days[day.Date] = day
		}

		assert.Equal(t, thunderdome.Amount{Items: 1, Points: 5}, *days[date(3)].Scope)
		assert.Equal(t, thunderdome.Amount{}, *days[date(3)].Done)
		assert.Equal(t, thunderdome.Amount{Items: 2, Points: 8}, *days[date(2)].Scope)
		assert.Equal(t, thunderdome.Amount{Items: 1, Points: 5}, *days[date(0)].Done)

		_, err = items.GetReleaseBurnup(ctx, f.soloProject, release.ID, 0)
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotFound)
	})
}
