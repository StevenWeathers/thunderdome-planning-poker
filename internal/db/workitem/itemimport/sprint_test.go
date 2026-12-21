package itemimport

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestStructuresAsStored(t *testing.T) {
	// an import keeps this between chunks, so what an earlier version wrote must still be read
	var st Structures
	require.NoError(t, json.Unmarshal(
		[]byte(`{"sprints":{"7":{"id":"s","reused":true,"state":"active"}},"releases":{"1":"r"}}`), &st))

	assert.Equal(t, Structures{
		Sprints: map[string]Sprint{"7": {ID: "s", Reused: true, State: "active"}}, Releases: map[string]string{"1": "r"},
	}, st)
}

func TestSortedIDs(t *testing.T) {
	assert.Equal(t, []string{"2", "10", "a"}, SortedIDs(map[string]int{"10": 0, "a": 0, "2": 0}))
}

func TestPickSprint(t *testing.T) {
	sprint := func(id, state string, completed time.Time) thunderdome.ImportSprint {
		return thunderdome.ImportSprint{ID: id, State: state, CompleteDate: completed}
	}
	active := thunderdome.ImportSprintActive
	future := thunderdome.ImportSprintFuture
	closed := thunderdome.ImportSprintClosed
	st := Structures{Sprints: map[string]Sprint{
		"1": {ID: "one", State: "planned"}, "2": {ID: "two", State: "active"}, "3": {ID: "three"}, "4": {ID: "four"},
	}}
	tests := []struct {
		name     string
		category string
		sprints  []thunderdome.ImportSprint
		want     string
	}{
		{"the one that stayed running", "", []thunderdome.ImportSprint{
			sprint("2", active, time.Time{}), sprint("1", active, time.Time{}),
		}, "two"},
		{"otherwise a planned one", "", []thunderdome.ImportSprint{
			sprint("3", closed, date(1, 1)), sprint("1", future, time.Time{}),
		}, "one"},
		{"finished work in the last completed", thunderdome.ItemCategoryDone, []thunderdome.ImportSprint{
			sprint("4", closed, date(2, 1)), sprint("3", closed, date(1, 1)),
		}, "four"},
		{"unfinished work in a completed one is in none", "", []thunderdome.ImportSprint{
			sprint("3", closed, date(1, 1)),
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := thunderdome.ImportItem{StatusCategory: tt.category, Sprints: tt.sprints}

			assert.Equal(t, tt.want, PickSprint(item, st))
		})
	}
}

func TestPickRelease(t *testing.T) {
	st := Structures{Releases: map[string]string{"1": "one", "2": "two", "3": "undated"}}
	tests := []struct {
		name     string
		releases []thunderdome.ImportRelease
		want     string
	}{
		{"none", nil, ""},
		{"the latest", []thunderdome.ImportRelease{
			{ID: "2", ReleaseDate: date(2, 1)}, {ID: "1", ReleaseDate: date(1, 1)},
		}, "two"},
		{"one with no date is latest", []thunderdome.ImportRelease{
			{ID: "1", ReleaseDate: date(1, 1)}, {ID: "3"}, {ID: "2", ReleaseDate: date(2, 1)},
		}, "undated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PickRelease(thunderdome.ImportItem{Releases: tt.releases}, st))
		})
	}
}

func TestReleasedAt(t *testing.T) {
	now := date(6, 1)

	assert.Nil(t, ReleasedAt(thunderdome.ImportRelease{ReleaseDate: date(1, 1)}, now))
	assert.Equal(t, &now, ReleasedAt(thunderdome.ImportRelease{Released: true}, now))
	noon := date(1, 1).Add(12 * time.Hour)
	assert.Equal(t, &noon, ReleasedAt(thunderdome.ImportRelease{Released: true, ReleaseDate: date(1, 1)}, now))
}

func TestRunningSprint(t *testing.T) {
	sprints := map[string]thunderdome.ImportSprint{
		"1": {State: thunderdome.ImportSprintActive, StartDate: date(2, 1)},
		"2": {State: thunderdome.ImportSprintActive, StartDate: date(1, 1)},
		"3": {State: thunderdome.ImportSprintClosed, StartDate: date(3, 1)},
	}

	assert.Equal(t, "1", RunningSprint(sprints, false), "the one that began last")
	assert.Empty(t, RunningSprint(sprints, true), "the project already runs one")
}

func TestSprintName(t *testing.T) {
	long := string(make([]byte, thunderdome.SprintNameMaxLength))

	assert.Equal(t, "Sprint 1", SprintName("Sprint 1", "7", false))
	assert.Equal(t, "Sprint 1 (7)", SprintName("Sprint 1", "7", true))
	assert.Len(t, SprintName(long, "7", true), thunderdome.SprintNameMaxLength)
}

func TestScheduleSprint(t *testing.T) {
	now := date(6, 1)
	at := func(moment time.Time) *time.Time { return &moment }
	tests := []struct {
		name    string
		sprint  thunderdome.ImportSprint
		running bool
		want    Schedule
	}{
		{"completed", thunderdome.ImportSprint{
			State: thunderdome.ImportSprintClosed, StartDate: date(1, 1), EndDate: date(1, 14), CompleteDate: date(1, 15),
		}, false, Schedule{"completed", "2026-01-01", "2026-01-14", at(date(1, 1)), at(date(1, 15))}},
		{"completed with only when it was completed", thunderdome.ImportSprint{
			State: thunderdome.ImportSprintClosed, CompleteDate: date(1, 15),
		}, false, Schedule{"completed", "2026-01-15", "2026-01-15", at(date(1, 15)), at(date(1, 15))}},
		{"running without an end has two weeks", thunderdome.ImportSprint{
			State: thunderdome.ImportSprintActive, StartDate: date(5, 1),
		}, true, Schedule{"active", "2026-05-01", "2026-05-15", at(date(5, 1)), nil}},
		{"one that can't stay running is planned", thunderdome.ImportSprint{
			State: thunderdome.ImportSprintActive, StartDate: date(5, 1), EndDate: date(5, 14),
		}, false, Schedule{"planned", "2026-05-01", "2026-05-14", nil, nil}},
		{"planned with only one date has neither", thunderdome.ImportSprint{
			State: thunderdome.ImportSprintFuture, StartDate: date(5, 1),
		}, false, Schedule{State: "planned"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ScheduleSprint(tt.sprint, tt.running, now))
		})
	}
}

func TestSprintRecords(t *testing.T) {
	sprint := thunderdome.ImportSprint{
		ID: "7", State: thunderdome.ImportSprintClosed, StartDate: date(2, 1), CompleteDate: date(2, 14),
	}
	later := thunderdome.ImportSprint{ID: "8", State: thunderdome.ImportSprintClosed, CompleteDate: date(3, 1)}
	points := func(p float64) *float64 { return &p }
	member := func(id, category string, p *float64, created, resolved time.Time,
		sprints ...thunderdome.ImportSprint,
	) Member {
		return Member{ItemID: id, Category: category, Points: p, Item: thunderdome.ImportItem{
			CreatedAt: created, ResolvedAt: resolved, Sprints: sprints,
		}}
	}
	done := thunderdome.ItemCategoryDone
	doing := thunderdome.ItemCategoryInProgress
	members := []Member{
		member("story", doing, points(5), date(1, 1), time.Time{}, sprint),
		member("sub", done, points(2), date(2, 5), date(2, 10), sprint),
		member("late", done, nil, date(1, 1), date(2, 20), sprint),
		member("moved", done, nil, date(1, 1), time.Time{}, sprint, later),
		member("elsewhere", done, nil, date(1, 1), time.Time{}, later),
	}
	parents := map[string]string{"sub": "story"}

	t.Run("completed", func(t *testing.T) {
		assert.Equal(t, []Record{
			// its points are counted on the item under it
			{ItemID: "story", AtStart: true, Category: doing},
			// added after the start, so it has no points then
			{ItemID: "sub", EndPoints: points(2), Category: done},
			{ItemID: "late", AtStart: true, Unestimated: true, Category: doing},
			{ItemID: "moved", AtStart: true, Unestimated: true, Category: doing},
		}, SprintRecords("7", "completed", members, parents))
	})

	t.Run("running records who was there at the start", func(t *testing.T) {
		records := SprintRecords("7", "active", members, parents)

		var ids []string
		for _, r := range records {
			ids = append(ids, r.ItemID)
		}
		assert.Equal(t, []string{"story", "late", "moved"}, ids)
	})

	for name, made := range map[string]string{"planned": "planned", "unknown": ""} {
		t.Run(name+" has none", func(t *testing.T) {
			assert.Empty(t, SprintRecords("7", made, members, parents))
		})
	}
}
