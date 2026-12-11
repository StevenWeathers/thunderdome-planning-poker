package thunderdome

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 2027-03-01 is a Monday
var workloadNow = time.Date(2027, 3, 3, 15, 0, 0, 0, time.UTC)

func TestNewWorkloadRange(t *testing.T) {
	t.Run("defaults to the next four weeks by week", func(t *testing.T) {
		r, err := NewWorkloadRange("", "", "", "", workloadNow)
		require.NoError(t, err)
		assert.Equal(t, WorkloadUnitHours, r.Unit)
		assert.Equal(t, WorkloadWeek, r.Granularity)
		require.Len(t, r.Periods, 4)
		assert.Equal(t, WorkloadPeriod{Start: "2027-03-01", End: "2027-03-07"}, r.Periods[0])
		assert.Equal(t, "2027-03-28", r.Last())
	})

	t.Run("fills weeks and months out to whole ones", func(t *testing.T) {
		r, err := NewWorkloadRange("2027-03-03", "2027-03-10", "", WorkloadWeek, workloadNow)
		require.NoError(t, err)
		assert.Equal(t, []WorkloadPeriod{{"2027-03-01", "2027-03-07"}, {"2027-03-08", "2027-03-14"}}, r.Periods)

		r, err = NewWorkloadRange("2027-01-20", "2027-03-02", WorkloadUnitPoints, WorkloadMonth, workloadNow)
		require.NoError(t, err)
		assert.Equal(t, []WorkloadPeriod{
			{"2027-01-01", "2027-01-31"}, {"2027-02-01", "2027-02-28"}, {"2027-03-01", "2027-03-31"},
		}, r.Periods)
	})

	t.Run("a day each", func(t *testing.T) {
		r, err := NewWorkloadRange("2027-03-01", "2027-03-03", WorkloadUnitCount, WorkloadDay, workloadNow)
		require.NoError(t, err)
		assert.Len(t, r.Periods, 3)
	})

	for name, args := range map[string][4]string{
		"an unknown unit":         {"", "", "weeks", ""},
		"an unknown granularity":  {"", "", "", "year"},
		"a bad date":              {"03/01/2027", "", "", ""},
		"an end before the start": {"2027-03-10", "2027-03-01", "", ""},
		"too many periods":        {"2027-01-01", "2027-12-31", "", WorkloadDay},
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := NewWorkloadRange(args[0], args[1], args[2], args[3], workloadNow)
			assert.ErrorIs(t, err, ErrWorkloadInvalid)
		})
	}
}

func TestBuildWorkload(t *testing.T) {
	week := func(unit string) *WorkloadRange {
		r, err := NewWorkloadRange("2027-03-01", "2027-03-14", unit, WorkloadWeek, workloadNow)
		require.NoError(t, err)
		return r
	}
	build := func(unit string, p WorkloadProject) *WorkloadRow {
		return BuildWorkload(week(unit), []WorkloadProject{p}).Projects[0]
	}

	t.Run("spreads an item over its working days", func(t *testing.T) {
		// Thursday of the first week to Tuesday of the second: 2 + 2 working days
		row := build(WorkloadUnitHours, WorkloadProject{Items: []WorkloadItem{
			{StartDate: "2027-03-04", EndDate: "2027-03-09", Hours: 8},
		}})
		assert.Equal(t, 4.0, row.Cells[0].Load)
		assert.Equal(t, 4.0, row.Cells[1].Load)
	})

	t.Run("counts only the part inside the range", func(t *testing.T) {
		row := build(WorkloadUnitHours, WorkloadProject{Items: []WorkloadItem{
			{StartDate: "2027-03-12", EndDate: "2027-03-17", Hours: 8},
		}})
		assert.Equal(t, 0.0, row.Cells[0].Load)
		assert.Equal(t, 2.0, row.Cells[1].Load, "Friday of four working days")
	})

	t.Run("puts an item with one date on that day", func(t *testing.T) {
		row := build(WorkloadUnitPoints, WorkloadProject{Items: []WorkloadItem{
			{StartDate: "2027-03-09", StoryPoints: "5"}, {EndDate: "2027-03-02", StoryPoints: "3"},
		}})
		assert.Equal(t, 3.0, row.Cells[0].Load)
		assert.Equal(t, 5.0, row.Cells[1].Load)
	})

	t.Run("keeps work with no dates apart", func(t *testing.T) {
		row := build(WorkloadUnitHours, WorkloadProject{Items: []WorkloadItem{{Hours: 6}, {}}})
		assert.Equal(t, 6.0, row.Unscheduled.Load)
		assert.Equal(t, 1, row.Unscheduled.Unestimated)
		assert.Equal(t, 0.0, row.Cells[0].Load)
	})

	t.Run("counts what has no estimate in the unit separately", func(t *testing.T) {
		row := build(WorkloadUnitPoints, WorkloadProject{Items: []WorkloadItem{
			{StartDate: "2027-03-01", EndDate: "2027-03-01", StoryPoints: "?"},
			{StartDate: "2027-03-01", EndDate: "2027-03-01", StoryPoints: "XL", Hours: 9},
			{StartDate: "2027-03-01", EndDate: "2027-03-01", StoryPoints: "0.5"},
		}})
		assert.Equal(t, 2, row.Cells[0].Unestimated)
		assert.Equal(t, 0.5, row.Cells[0].Load)
	})

	t.Run("counts items, each of them estimated", func(t *testing.T) {
		row := build(WorkloadUnitCount, WorkloadProject{
			Items:   []WorkloadItem{{StartDate: "2027-03-01", EndDate: "2027-03-02"}, {}},
			Sprints: []WorkloadSprint{{StartDate: "2027-03-01", EndDate: "2027-03-14", Hours: 80}},
		})
		assert.Equal(t, 1.0, row.Cells[0].Load)
		assert.Equal(t, 1.0, row.Unscheduled.Load)
		assert.Equal(t, 0, row.Cells[0].Unestimated)
		assert.Nil(t, row.Capacity, "items have no capacity")
	})

	t.Run("sets work against what its sprints give", func(t *testing.T) {
		// a two week sprint of 10 working days giving 80 hours: 40 a week
		row := build(WorkloadUnitHours, WorkloadProject{
			Items: []WorkloadItem{
				{StartDate: "2027-03-01", EndDate: "2027-03-05", Hours: 50},
				{StartDate: "2027-03-08", EndDate: "2027-03-12", Hours: 30},
			},
			Sprints: []WorkloadSprint{{StartDate: "2027-03-01", EndDate: "2027-03-12", Hours: 80, Points: 20}},
		})
		assert.Equal(t, []float64{40, 40}, row.Capacity)
		assert.True(t, row.Cells[0].Over)
		assert.False(t, row.Cells[1].Over)
	})

	t.Run("prorates a sprint that is partly in a period", func(t *testing.T) {
		row := build(WorkloadUnitHours, WorkloadProject{
			Sprints: []WorkloadSprint{{StartDate: "2027-03-08", EndDate: "2027-03-19", Hours: 100}},
		})
		assert.Equal(t, []float64{0, 50}, row.Capacity)
	})

	t.Run("has no capacity line without a sprint, or when sprints are off", func(t *testing.T) {
		assert.Nil(t, build(WorkloadUnitHours, WorkloadProject{}).Capacity)
		assert.Nil(t, build(WorkloadUnitHours, WorkloadProject{
			NoCapacity: true, Sprints: []WorkloadSprint{{StartDate: "2027-03-01", EndDate: "2027-03-12", Hours: 80}},
		}).Capacity)
		assert.Nil(t, build(WorkloadUnitHours, WorkloadProject{
			Sprints: []WorkloadSprint{{StartDate: "2027-06-01", EndDate: "2027-06-12", Hours: 80}},
		}).Capacity, "a sprint outside the range")
	})

	t.Run("flags nothing where no capacity is set", func(t *testing.T) {
		row := build(WorkloadUnitHours, WorkloadProject{
			Items:   []WorkloadItem{{StartDate: "2027-03-01", EndDate: "2027-03-01", Hours: 8}},
			Sprints: []WorkloadSprint{{StartDate: "2027-03-01", EndDate: "2027-03-12"}},
		})
		assert.Equal(t, []float64{0, 0}, row.Capacity)
		assert.False(t, row.Cells[0].Over)
	})

	t.Run("adds the projects up in a total", func(t *testing.T) {
		w := BuildWorkload(week(WorkloadUnitHours), []WorkloadProject{
			{Items: []WorkloadItem{{StartDate: "2027-03-01", EndDate: "2027-03-01", Hours: 3}, {Hours: 1}},
				Sprints: []WorkloadSprint{{StartDate: "2027-03-01", EndDate: "2027-03-12", Hours: 80}}},
			{Items: []WorkloadItem{{StartDate: "2027-03-01", EndDate: "2027-03-01", Hours: 4}, {}}},
		})
		assert.Equal(t, 7.0, w.Total.Cells[0].Load)
		assert.Equal(t, 1.0, w.Total.Unscheduled.Load)
		assert.Equal(t, 1, w.Total.Unscheduled.Unestimated)
		assert.Equal(t, []float64{40, 40}, w.Total.Capacity)
		assert.Len(t, w.Projects, 2)
	})
}
