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

func TestListItemsSorted(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "task").ID
	high := findLookup(lookups.Priorities, "high").ID
	lowest := lookups.Priorities[len(lookups.Priorities)-1].ID
	require.NotEqual(t, high, lowest)
	sprintA, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "Alpha"})
	require.NoError(t, err)
	sprintB, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "Beta"})
	require.NoError(t, err)

	// created in this order, which is the rank order and the order of the keys
	type spec struct {
		title, points, status, priority, sprint, start string
	}
	specs := []spec{
		{title: "banana", points: "8", status: "done", priority: lowest, sprint: sprintB.ID, start: "2027-03-01"},
		{title: "Apple", points: "2", status: "to-do", priority: high, sprint: sprintA.ID, start: "2027-01-01"},
		{title: "cherry", points: "13", status: "in-progress", sprint: "", start: ""},
		{title: "date", points: "", status: "to-do", priority: high, sprint: sprintA.ID, start: "2027-02-01"},
		{title: "elder", points: "?", status: "done", priority: lowest, sprint: "", start: ""},
	}
	byTitle := map[string]string{}
	for _, entry := range specs {
		input := thunderdome.ItemInput{
			Title: entry.title, TypeID: task, StoryPoints: entry.points, PriorityID: entry.priority,
			StartDate: entry.start, StatusID: findLookup(lookups.Statuses, entry.status).ID,
		}
		if entry.sprint != "" {
			input.SprintID = &entry.sprint
		}
		item, err := items.CreateItem(ctx, f.teamProject, author, input)
		require.NoError(t, err)
		byTitle[entry.title] = item.ID
	}
	// the numbers of keys pass nine, which text order would get wrong
	for i := 0; i < 6; i++ {
		_, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{Title: "zz filler", TypeID: task})
		require.NoError(t, err)
	}
	titles := func(filter thunderdome.ItemFilter) []string {
		listed, _, err := items.ListItems(ctx, f.teamProject, filter, 100, 0)
		require.NoError(t, err)
		out := make([]string, 0, len(listed))
		for _, item := range listed {
			if item.Title != "zz filler" {
				out = append(out, item.Title)
			}
		}
		return out
	}

	tests := []struct {
		name   string
		filter thunderdome.ItemFilter
		want   []string
	}{
		{"rank is the default", thunderdome.ItemFilter{}, []string{"banana", "Apple", "cherry", "date", "elder"}},
		{"title ignores case", thunderdome.ItemFilter{Sort: "title"}, []string{"Apple", "banana", "cherry", "date", "elder"}},
		{"title descending", thunderdome.ItemFilter{Sort: "title", Descending: true},
			[]string{"elder", "date", "cherry", "banana", "Apple"}},
		{"points are numbers first, then text, then none",
			thunderdome.ItemFilter{Sort: "points"}, []string{"Apple", "banana", "cherry", "elder", "date"}},
		{"points descending keeps the unestimated after the numbers",
			thunderdome.ItemFilter{Sort: "points", Descending: true},
			[]string{"cherry", "banana", "Apple", "elder", "date"}},
		{"status goes by category then order",
			thunderdome.ItemFilter{Sort: "status"}, []string{"Apple", "date", "cherry", "banana", "elder"}},
		{"priority goes from the highest, with none last",
			thunderdome.ItemFilter{Sort: "priority"}, []string{"Apple", "date", "banana", "elder", "cherry"}},
		{"sprint goes by name, with none last",
			thunderdome.ItemFilter{Sort: "sprint"}, []string{"Apple", "date", "banana", "cherry", "elder"}},
		{"dates put the unset last either way",
			thunderdome.ItemFilter{Sort: "startDate", Descending: true},
			[]string{"banana", "date", "Apple", "cherry", "elder"}},
		{"rank can be reversed", thunderdome.ItemFilter{Sort: "rank", Descending: true},
			[]string{"elder", "date", "cherry", "Apple", "banana"}},
		{"a group comes before the sort", thunderdome.ItemFilter{GroupBy: "sprint", Sort: "title", Descending: true},
			[]string{"date", "Apple", "banana", "elder", "cherry"}},
		{"the newest changes first", thunderdome.ItemFilter{RecentFirst: true},
			[]string{"elder", "date", "cherry", "Apple", "banana"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, titles(tt.filter))
		})
	}

	t.Run("every sort and group runs", func(t *testing.T) {
		for _, sort := range thunderdome.ItemSorts {
			for _, group := range append([]string{""}, thunderdome.ItemGroups...) {
				_, _, err := items.ListItems(ctx, f.teamProject,
					thunderdome.ItemFilter{Sort: sort, GroupBy: group, Descending: true}, 10, 0)
				assert.NoError(t, err, "%s grouped by %s", sort, group)
			}
		}
	})

	t.Run("keys are sorted by their number", func(t *testing.T) {
		listed, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Sort: "key", Descending: true}, 3, 0)
		require.NoError(t, err)
		require.Len(t, listed, 3)
		// the last created has the largest number, which text order would put after KEY-9 only by luck
		assert.Greater(t, len(listed[0].ItemKey), 0)
		newest, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{}, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, newest[len(newest)-1].ID, listed[0].ID)
	})

	t.Run("pages follow one order with ties", func(t *testing.T) {
		seen := map[string]bool{}
		for offset := 0; offset < 11; offset += 3 {
			page, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Sort: "type"}, 3, offset)
			require.NoError(t, err)
			for _, item := range page {
				assert.False(t, seen[item.ID], "an item repeated across pages")
				seen[item.ID] = true
			}
		}
		assert.Len(t, seen, 11)
	})
}
