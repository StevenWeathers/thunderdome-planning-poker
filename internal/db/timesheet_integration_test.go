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

func TestTimesheet(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	sam := insertUser(t, d)
	alex := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(project string, title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, project, sam,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item
	}
	at := func(value string) time.Time {
		parsed, err := time.Parse(time.RFC3339, value)
		require.NoError(t, err)
		return parsed
	}
	day := func(value string) time.Time {
		parsed, err := time.Parse(time.DateOnly, value)
		require.NoError(t, err)
		return parsed
	}
	log := func(project string, item *thunderdome.Item, who string, minutes int, started string) {
		_, err := items.CreateItemWorklog(ctx, project, item.ID, who, thunderdome.ItemWorklogInput{
			TimeSpentMinutes: minutes, StartedAt: at(started),
		})
		require.NoError(t, err)
	}

	login := newItem(f.teamProject, "Login page")
	search := newItem(f.teamProject, "Search")
	other := newItem(f.orgProject, "Another project")

	log(f.teamProject, login, sam, 60, "2026-12-01T09:00:00Z")
	log(f.teamProject, login, sam, 30, "2026-12-01T15:00:00Z")
	log(f.teamProject, login, alex, 45, "2026-12-01T10:00:00Z")
	log(f.teamProject, search, sam, 120, "2026-12-02T09:00:00Z")
	log(f.teamProject, search, alex, 15, "2026-12-03T23:30:00Z")
	// outside the week, and in another project
	log(f.teamProject, login, sam, 500, "2026-11-29T09:00:00Z")
	log(f.teamProject, login, sam, 500, "2026-12-07T00:00:00Z")
	log(f.orgProject, other, sam, 500, "2026-12-02T09:00:00Z")

	rowsOf := func(timesheet *thunderdome.Timesheet) map[string]int {
		rows := map[string]int{}
		for _, row := range timesheet.Rows {
			rows[row.ItemKey+" "+row.Date+" "+row.UserID] += row.Minutes
		}
		return rows
	}

	t.Run("a week is added up by member, work item and day", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, f.teamProject, day("2026-11-30"), day("2026-12-06"), 0, "")
		require.NoError(t, err)

		assert.Equal(t, "2026-11-30", timesheet.From)
		assert.Equal(t, "2026-12-06", timesheet.To)
		assert.Equal(t, map[string]int{
			login.ItemKey + " 2026-12-01 " + sam:   90,
			login.ItemKey + " 2026-12-01 " + alex:  45,
			search.ItemKey + " 2026-12-02 " + sam:  120,
			search.ItemKey + " 2026-12-03 " + alex: 15,
		}, rowsOf(timesheet))
		for _, row := range timesheet.Rows {
			assert.NotEmpty(t, row.ItemID)
			assert.NotEmpty(t, row.ItemTitle)
		}
		assert.Equal(t, "2026-12-01", timesheet.Rows[0].Date, "the earliest day first")
	})

	t.Run("everyone who logged work is a member, with what they logged", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, f.teamProject, day("2026-11-30"), day("2026-12-06"), 0, "")
		require.NoError(t, err)

		totals := map[string]int{}
		for _, member := range timesheet.Members {
			assert.NotEmpty(t, member.Name)
			totals[member.ID] = member.TotalMinutes
		}
		assert.Equal(t, map[string]int{sam: 210, alex: 60}, totals)
	})

	t.Run("one member's work is picked out, without losing the others as members", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, f.teamProject, day("2026-11-30"), day("2026-12-06"), 0, alex)
		require.NoError(t, err)

		assert.Equal(t, map[string]int{
			login.ItemKey + " 2026-12-01 " + alex:  45,
			search.ItemKey + " 2026-12-03 " + alex: 15,
		}, rowsOf(timesheet))
		assert.Len(t, timesheet.Members, 2)
	})

	t.Run("days are the viewer's, so work near midnight falls on their day", func(t *testing.T) {
		// 23:30 UTC on the 3rd is the 4th an hour ahead, and still the 3rd five hours behind
		ahead, err := items.ListTimesheet(ctx, f.teamProject, day("2026-12-04"), day("2026-12-04"), 60, "")
		require.NoError(t, err)
		assert.Equal(t, map[string]int{search.ItemKey + " 2026-12-04 " + alex: 15}, rowsOf(ahead))

		behind, err := items.ListTimesheet(ctx, f.teamProject, day("2026-12-03"), day("2026-12-03"), -300, "")
		require.NoError(t, err)
		assert.Equal(t, map[string]int{search.ItemKey + " 2026-12-03 " + alex: 15}, rowsOf(behind))

		// the 7th starts at midnight UTC, which is the evening of the 6th five hours behind
		edge, err := items.ListTimesheet(ctx, f.teamProject, day("2026-12-06"), day("2026-12-06"), -300, "")
		require.NoError(t, err)
		assert.Equal(t, map[string]int{login.ItemKey + " 2026-12-06 " + sam: 500}, rowsOf(edge))
	})

	t.Run("a day with no work has nothing", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, f.teamProject, day("2026-12-05"), day("2026-12-05"), 0, "")
		require.NoError(t, err)

		assert.Empty(t, timesheet.Rows)
		assert.Empty(t, timesheet.Members)
	})

	t.Run("only the project's own work is counted", func(t *testing.T) {
		timesheet, err := items.ListTimesheet(ctx, f.orgProject, day("2026-11-30"), day("2026-12-06"), 0, "")
		require.NoError(t, err)

		assert.Equal(t, map[string]int{other.ItemKey + " 2026-12-02 " + sam: 500}, rowsOf(timesheet))
	})

	t.Run("work on an archived item still counts", func(t *testing.T) {
		archived := newItem(f.teamProject, "Archived")
		log(f.teamProject, archived, alex, 20, "2026-12-04T09:00:00Z")
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
		require.NoError(t, err)

		timesheet, err := items.ListTimesheet(ctx, f.teamProject, day("2026-12-04"), day("2026-12-04"), 0, "")
		require.NoError(t, err)
		assert.Equal(t, map[string]int{archived.ItemKey + " 2026-12-04 " + alex: 20}, rowsOf(timesheet))
	})

	t.Run("work whose author's account is gone is kept, without a name", func(t *testing.T) {
		gone := insertUser(t, d)
		log(f.teamProject, search, gone, 10, "2026-12-05T09:00:00Z")
		_, err := d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, gone)
		require.NoError(t, err)

		timesheet, err := items.ListTimesheet(ctx, f.teamProject, day("2026-12-05"), day("2026-12-05"), 0, "")
		require.NoError(t, err)
		require.Len(t, timesheet.Members, 1)
		assert.Equal(t, "", timesheet.Members[0].ID)
		assert.Equal(t, "", timesheet.Members[0].Name)
		assert.Equal(t, 10, timesheet.Members[0].TotalMinutes)
		assert.Equal(t, map[string]int{search.ItemKey + " 2026-12-05 ": 10}, rowsOf(timesheet))
	})
}
