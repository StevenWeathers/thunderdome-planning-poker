package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestListItemsByQuery(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	owner := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('Ada Lovelace', 'GUEST') RETURNING id`)
	other := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('Grace Hopper', 'GUEST') RETURNING id`)
	for _, id := range []string{owner, other} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, id)
		require.NoError(t, err)
	}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	risk, err := items.CreateOrganizationCustomField(ctx, f.org,
		thunderdome.CustomFieldInput{Name: "Customer tier", Type: thunderdome.CustomFieldSelect, Options: []string{"Gold", "Silver"}})
	require.NoError(t, err)
	sprint, err := items.CreateSprint(ctx, f.teamProject, owner, thunderdome.SprintInput{Name: "Sprint 1"})
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.project_sprint SET started_at = NOW() WHERE id = $1`, sprint.ID)
	require.NoError(t, err)

	create := func(in thunderdome.ItemInput) *thunderdome.Item {
		in.ActorID = owner
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, owner, in)
		require.NoError(t, err)
		return item
	}
	bug, story, task := findLookup(lookups.Types, "bug").ID, findLookup(lookups.Types, "story").ID, findLookup(lookups.Types, "task").ID
	high, low := findLookup(lookups.Priorities, "high").ID, findLookup(lookups.Priorities, "low").ID
	create(thunderdome.ItemInput{Title: "A", TypeID: bug, PriorityID: high, AssigneeIDs: []string{owner},
		Labels: []string{"web"}, StoryPoints: "5", SprintID: &sprint.ID})
	b := create(thunderdome.ItemInput{Title: "B", TypeID: story, PriorityID: low, AssigneeIDs: []string{other},
		Labels: []string{"wontfix"}, StoryPoints: "2", EndDate: "2027-05-01"})
	create(thunderdome.ItemInput{Title: "C", TypeID: task, StoryPoints: "13"})
	d1 := create(thunderdome.ItemInput{Title: "D login", TypeID: bug, PriorityID: low})
	_, err = items.SetItemCustomFields(ctx, f.teamProject, b.ID, owner, map[string]any{risk.ID: "Gold"})
	require.NoError(t, err)
	_, err = items.SetItemFlag(ctx, f.teamProject, d1.ID, owner, "stuck")
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET updated_at = NOW() - INTERVAL '30 days' WHERE id = $1`, d1.ID)
	require.NoError(t, err)

	list := func(t *testing.T, query string) []string {
		t.Helper()
		listed, count, err := items.ListItems(ctx, f.teamProject,
			thunderdome.ItemFilter{Query: query, QueryUserID: owner, Sort: "title"}, 50, 0)
		require.NoError(t, err, query)
		assert.Equal(t, len(listed), count)
		titles := make([]string, 0, len(listed))
		for _, item := range listed {
			titles = append(titles, item.Title)
		}
		return titles
	}

	tests := []struct {
		name, query string
		want        []string
	}{
		{"one of several values", "type in (Bug, Story) ORDER BY title", []string{"A", "B", "D login"}},
		{"not a value", "type != Bug", []string{"B", "C"}},
		{"not in", "type NOT IN (Bug, Story)", []string{"C"}},
		{"names ignore case", "priority = HIGH", []string{"A"}},
		{"standard names as they are shown", "type in (\"Sub task\", Bug) AND status = \"Not started\"", []string{"A", "D login"}},
		{"either of two conditions", "assignee = me() OR reporter = \"Grace Hopper\"", []string{"A"}},
		{"assignee by name", "assignee = \"Grace Hopper\"", []string{"B"}},
		{"nobody assigned", "assignee is empty", []string{"C", "D login"}},
		{"someone assigned", "assignee is not empty", []string{"A", "B"}},
		{"no priority", "priority is empty", []string{"C"}},
		{"a label that is not there", "NOT label = wontfix", []string{"A", "C", "D login"}},
		{"a label in a list", "label in (web, wontfix)", []string{"A", "B"}},
		{"changed lately", "updated >= -7d", []string{"A", "B", "C"}},
		{"changed long ago", "updated < -7d", []string{"D login"}},
		{"a date column", "endDate >= 2027-05-01 AND endDate <= endOfMonth()", nil},
		{"an exact date", "endDate = 2027-05-01", []string{"B"}},
		{"no end date", "endDate is empty", []string{"A", "C", "D login"}},
		{"points compare as numbers", "points > 3", []string{"A", "C"}},
		{"points in a list", "points in (2, 13)", []string{"B", "C"}},
		{"flagged", "flagged = true", []string{"D login"}},
		{"not flagged", "flagged = false", []string{"A", "B", "C"}},
		{"title contains", "title ~ LOGIN", []string{"D login"}},
		{"text search", "text ~ login", []string{"D login"}},
		{"the active sprint", "sprint = activeSprint()", []string{"A"}},
		{"a sprint by name", "sprint = \"sprint 1\"", []string{"A"}},
		{"no sprint", "sprint is empty", []string{"B", "C", "D login"}},
		{"a status category", "statusCategory = todo", []string{"A", "B", "C", "D login"}},
		{"nothing done", "statusCategory = done", []string{}},
		{"a custom field by name", "\"customer tier\" = gold", []string{"B"}},
		{"a custom field empty", "\"Customer tier\" is empty", []string{"A", "C", "D login"}},
		{"brackets", "(type = Bug OR type = Task) AND NOT priority = Low", []string{"A", "C"}},
		{"the key", "key = TEAM-1", []string{"A"}},
		{"only an order", "ORDER BY title DESC", []string{"D login", "C", "B", "A"}},
		{"an order by points", "type != Epic ORDER BY points DESC", []string{"C", "A", "B", "D login"}},
		{"archived items are left out", "archived = false", []string{"A", "B", "C", "D login"}},
		{"and can be asked for", "archived = true", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := list(t, tt.query)
			if tt.want == nil {
				tt.want = []string{}
			}
			if len(tt.want) == 0 {
				assert.Empty(t, got)
				return
			}
			if tt.query == "ORDER BY title DESC" || tt.query == "type != Epic ORDER BY points DESC" {
				assert.Equal(t, tt.want, got)
				return
			}
			assert.ElementsMatch(t, tt.want, got)
		})
	}

	t.Run("a day is in the person's time zone", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET created_at = $2 WHERE id = $1`, d1.ID,
			time.Date(2025, 6, 1, 23, 30, 0, 0, time.UTC))
		require.NoError(t, err)
		run := func(zone string) []string {
			listed, _, err := items.ListItems(ctx, f.teamProject,
				thunderdome.ItemFilter{Query: "created = 2025-06-01", QueryTimeZone: zone}, 50, 0)
			require.NoError(t, err)
			titles := make([]string, 0, len(listed))
			for _, item := range listed {
				titles = append(titles, item.Title)
			}
			return titles
		}
		assert.Equal(t, []string{"D login"}, run("UTC"))
		assert.Empty(t, run("Asia/Tokyo"))
	})

	t.Run("it works beside the other filters", func(t *testing.T) {
		listed, count, err := items.ListItems(ctx, f.teamProject,
			thunderdome.ItemFilter{Query: "type = Bug", PriorityID: high}, 50, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		assert.Equal(t, "A", listed[0].Title)
	})

	t.Run("text that is not a query is refused where it went wrong", func(t *testing.T) {
		for query, position := range map[string]int{
			"colour = red":                  0,
			"type = Epicc":                  7,
			"priority = Nope":               11,
			"sprint = \"Sprint 9\"":         9,
			"assignee = \"Nobody\"":         11,
			"type > Bug":                    0,
			"points = many":                 9,
			"\"Customer tier\" = Bronze":    18,
			"type = Bug; DROP TABLE users":  10,
			"updated >= 2026":               11,
			"flagged = maybe":               10,
			"statusCategory = started":      17,
			"assignee = startOfWeek()":      11,
			"title ~ \"x\" AND (type = Bug": 27,
		} {
			_, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Query: query}, 50, 0)
			var invalid *thunderdome.ItemQueryError
			if assert.True(t, errors.As(err, &invalid), query) {
				assert.Equal(t, position, invalid.Position, query)
			}
		}
	})

	t.Run("an unknown time zone is refused", func(t *testing.T) {
		_, _, err := items.ListItems(ctx, f.teamProject,
			thunderdome.ItemFilter{Query: "type = Bug", QueryTimeZone: "Mars/Base"}, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrItemQueryInvalid)
	})

	t.Run("me() needs someone", func(t *testing.T) {
		_, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Query: "assignee = me()"}, 50, 0)
		var invalid *thunderdome.ItemQueryError
		assert.True(t, errors.As(err, &invalid))
	})

	t.Run("values never become SQL", func(t *testing.T) {
		for _, query := range []string{
			`title ~ "'; DROP TABLE thunderdome.project_item; --"`,
			`label = "x') OR 1=1 --"`,
			`"Customer tier\" = x`,
		} {
			listed, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Query: query}, 50, 0)
			if err == nil {
				assert.Empty(t, listed, query)
			}
		}
		_, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{}, 50, 0)
		require.NoError(t, err)
		assert.Equal(t, 4, count)
	})
}
