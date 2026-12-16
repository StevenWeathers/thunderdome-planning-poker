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

func TestWorkitemWorkload(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "task").ID
	var open, done string
	for _, status := range lookups.Statuses {
		switch {
		case status.Category == thunderdome.ItemCategoryToDo && open == "":
			open = status.ID
		case status.Category == thunderdome.ItemCategoryDone && done == "":
			done = status.ID
		}
	}
	require.NotEmpty(t, open)
	require.NotEmpty(t, done)

	newItem := func(projectID string, in thunderdome.ItemInput) *thunderdome.Item {
		in.TypeID, in.StatusID = task, open
		if in.Title == "" {
			in.Title = "work"
		}
		item, err := items.CreateItem(ctx, projectID, author, in)
		require.NoError(t, err)
		return item
	}

	// the week of Monday 2027-03-01
	r, err := thunderdome.NewWorkloadRange("2027-03-01", "2027-03-14", thunderdome.WorkloadUnitHours, "",
		time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	team := thunderdome.ProjectOwnerFilter{TeamID: f.team}
	rowOf := func(w *thunderdome.Workload, projectID string) *thunderdome.WorkloadRow {
		for _, row := range w.Projects {
			if row.ProjectID == projectID {
				return row
			}
		}
		return nil
	}

	newItem(f.teamProject, thunderdome.ItemInput{StartDate: "2027-03-01", EndDate: "2027-03-05", OriginalEstimateHours: 10})
	newItem(f.teamProject, thunderdome.ItemInput{StartDate: "2027-03-08", EndDate: "2027-03-08"})
	newItem(f.teamProject, thunderdome.ItemInput{OriginalEstimateHours: 3})
	newItem(f.teamProject, thunderdome.ItemInput{StartDate: "2027-06-01", EndDate: "2027-06-02", OriginalEstimateHours: 99})
	finished := newItem(f.teamProject, thunderdome.ItemInput{StartDate: "2027-03-01", EndDate: "2027-03-01", OriginalEstimateHours: 50})
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET status_id = $2 WHERE id = $1`, finished.ID, done)
	require.NoError(t, err)
	archived := newItem(f.teamProject, thunderdome.ItemInput{StartDate: "2027-03-01", EndDate: "2027-03-01", OriginalEstimateHours: 60})
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
	require.NoError(t, err)

	t.Run("spreads open work and leaves out what is done, archived or out of range", func(t *testing.T) {
		w, err := items.GetWorkload(ctx, team, "", r)
		require.NoError(t, err)
		row := rowOf(w, f.teamProject)
		require.NotNil(t, row)
		assert.Equal(t, 10.0, row.Cells[0].Load)
		assert.Equal(t, 0.0, row.Cells[1].Load)
		assert.Equal(t, 1, row.Cells[1].Unestimated)
		assert.Equal(t, 3.0, row.Unscheduled.Load)
		assert.Nil(t, row.Capacity)
		assert.Equal(t, 10.0, w.Total.Cells[0].Load)
	})

	t.Run("sets work against the capacity of sprints", func(t *testing.T) {
		sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{
			Name: "S1", StartDate: "2027-03-01", EndDate: "2027-03-12"})
		require.NoError(t, err)
		other := insertUser(t, d)
		for _, u := range []string{author, other} {
			_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')
				ON CONFLICT DO NOTHING`, f.team, u)
			require.NoError(t, err)
		}
		require.NoError(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, author,
			thunderdome.SprintCapacityInput{Hours: 80, AllocationPercent: 100}))
		require.NoError(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, other,
			thunderdome.SprintCapacityInput{Hours: 40, DaysOff: 5, AllocationPercent: 100}))

		w, err := items.GetWorkload(ctx, team, "", r)
		require.NoError(t, err)
		row := rowOf(w, f.teamProject)
		// 80 hours, and 20 after the week off, over two weeks
		assert.Equal(t, []float64{50, 50}, row.Capacity)

		// the capacity of points is not that of hours
		points := *r
		points.Unit = thunderdome.WorkloadUnitPoints
		w, err = items.GetWorkload(ctx, team, "", &points)
		require.NoError(t, err)
		assert.Equal(t, []float64{0, 0}, rowOf(w, f.teamProject).Capacity)

		// a holiday and time off take days from what each gives
		_, err = d.DB.Exec(`INSERT INTO thunderdome.calendar_holiday (team_id, name, holiday_date)
			VALUES ($1, 'Founders Day', '2027-03-02')`, f.team)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.user_time_off (user_id, start_date, end_date)
			VALUES ($1, '2027-03-08', '2027-03-09')`, author)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.user_availability (user_id, focus_percent) VALUES ($1, 50)`, other)
		require.NoError(t, err)
		w, err = items.GetWorkload(ctx, team, "", r)
		require.NoError(t, err)
		// author works 7 of 10 days, so 56 hours, and other 9 of 10 at half focus, less the 5 days off, so 8
		total := 0.0
		for _, c := range rowOf(w, f.teamProject).Capacity {
			total += c
		}
		assert.InDelta(t, 64, total, 0.01)

		// a project that turned sprints off has no capacity line
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'sprints')`,
			f.teamProject)
		require.NoError(t, err)
		w, err = items.GetWorkload(ctx, team, "", r)
		require.NoError(t, err)
		assert.Nil(t, rowOf(w, f.teamProject).Capacity)
	})

	t.Run("leaves out projects without time tracking for hours only", func(t *testing.T) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'timeTracking')`,
			f.teamProject)
		require.NoError(t, err)

		w, err := items.GetWorkload(ctx, team, "", r)
		require.NoError(t, err)
		assert.Nil(t, rowOf(w, f.teamProject))

		count := *r
		count.Unit = thunderdome.WorkloadUnitCount
		w, err = items.GetWorkload(ctx, team, "", &count)
		require.NoError(t, err)
		assert.NotNil(t, rowOf(w, f.teamProject))
	})

	t.Run("reads the projects each owner lists, and not archived ones", func(t *testing.T) {
		w, err := items.GetWorkload(ctx, thunderdome.ProjectOwnerFilter{OrganizationID: f.org}, "", r)
		require.NoError(t, err)
		require.Len(t, w.Projects, 1)
		assert.Equal(t, f.orgProject, w.Projects[0].ProjectID)

		w, err = items.GetWorkload(ctx, thunderdome.ProjectOwnerFilter{DepartmentID: f.dept}, "", r)
		require.NoError(t, err)
		require.Len(t, w.Projects, 1)
		assert.Equal(t, f.deptProject, w.Projects[0].ProjectID)

		_, err = d.DB.Exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.deptProject)
		require.NoError(t, err)
		w, err = items.GetWorkload(ctx, thunderdome.ProjectOwnerFilter{DepartmentID: f.dept}, "", r)
		require.NoError(t, err)
		assert.Empty(t, w.Projects)
		assert.Len(t, w.Total.Cells, 2)

		_, err = items.GetWorkload(ctx, thunderdome.ProjectOwnerFilter{}, "", r)
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	})

	t.Run("lists the items of a period", func(t *testing.T) {
		list := func(filter thunderdome.ItemFilter) int {
			_, count, err := items.ListItems(ctx, f.teamProject, filter, 50, 0)
			require.NoError(t, err)
			return count
		}
		assert.Equal(t, 1, list(thunderdome.ItemFilter{Open: true, ScheduledFrom: "2027-03-01", ScheduledTo: "2027-03-07"}))
		assert.Equal(t, 1, list(thunderdome.ItemFilter{Open: true, ScheduledFrom: "2027-03-08", ScheduledTo: "2027-03-14"}))
		assert.Equal(t, 1, list(thunderdome.ItemFilter{Open: true, Unscheduled: true}))
		assert.Equal(t, 2, list(thunderdome.ItemFilter{Open: true, ScheduledFrom: "2027-03-01", ScheduledTo: "2027-03-14"}))
	})
}
