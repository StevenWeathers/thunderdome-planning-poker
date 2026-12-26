package workitem

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemquery"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// fakeNames is the people and named rows of a project, without a database
type fakeNames struct {
	users []*thunderdome.ItemAssignee
	ids   map[string]map[string][]string
	reads int
}

func (f *fakeNames) assignableUsers(context.Context, string) ([]*thunderdome.ItemAssignee, error) {
	f.reads++

	return f.users, nil
}

func (f *fakeNames) idsByName(_ context.Context, _ string, table string, _ string,
	names []string) (map[string][]string, error) {
	found := make(map[string][]string)
	for _, name := range names {
		if ids, ok := f.ids[table][name]; ok {
			found[name] = ids
		}
	}

	return found, nil
}

func testQueryInput(t *testing.T, query string, names *fakeNames) queryInput {
	t.Helper()
	parsed, err := itemquery.Parse(query)
	require.NoError(t, err)

	return queryInput{
		query: parsed, names: names, projectID: "project", userID: "me-id", loc: time.UTC,
		now: time.Date(2026, 1, 14, 12, 0, 0, 0, time.UTC), args: []any{"project"},
		lookups: &thunderdome.ItemLookups{
			Types:      []*thunderdome.ItemLookup{{ID: "type-bug", Name: "Bug"}, {ID: "type-task", Name: "Task"}},
			Statuses:   []*thunderdome.ItemLookup{{ID: "status-open", Name: "Open", Category: "todo"}},
			Priorities: []*thunderdome.ItemLookup{{ID: "prio-high", Name: "High"}},
		},
	}
}

func compile(t *testing.T, query string, names *fakeNames) (*compiledQuery, []any, error) {
	t.Helper()

	return compileQuery(context.Background(), testQueryInput(t, query, names))
}

func TestCompileQueryConditions(t *testing.T) {
	names := &fakeNames{
		users: []*thunderdome.ItemAssignee{{ID: "ann-id", Name: "Ann"}, {ID: "bob-id", Name: "Bob"}},
	}
	tests := []struct {
		name, query string
		sql         string
		args        []any
	}{
		{"lookup by name", `type = Bug`, "i.type_id = ANY($2::uuid[])", []any{"project", []string{"type-bug"}}},
		{"lookup list", `type in (Bug, Task)`, "i.type_id = ANY($2::uuid[])", []any{"project", []string{"type-bug", "type-task"}}},
		{"names are not case sensitive", `type = bug`, "i.type_id = ANY($2::uuid[])", []any{"project", []string{"type-bug"}}},
		{"me stands for the signed in person", `assignee = me()`, "a.user_id = ANY($2::uuid[])", []any{"project", []string{"me-id"}}},
		{"a person by name", `assignee = ann`, "a.user_id = ANY($2::uuid[])", []any{"project", []string{"ann-id"}}},
		{"both sides of an and", `type = Bug AND assignee = Bob`, " AND ", []any{"project", []string{"type-bug"}, []string{"bob-id"}}},
		{"not", `NOT type = Bug`, "NOT (", []any{"project", []string{"type-bug"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, args, err := compile(t, tc.query, names)

			require.NoError(t, err)
			assert.Contains(t, out.condition, tc.sql)
			assert.Equal(t, tc.args, args)
		})
	}
}

func TestCompileQueryNeverPutsValuesInTheSQL(t *testing.T) {
	out, args, err := compile(t, `type = Bug AND title ~ "x'; DROP TABLE users;--"`, &fakeNames{})

	require.NoError(t, err)
	assert.NotContains(t, out.condition, "DROP")
	assert.NotContains(t, out.condition, "Bug")
	assert.Contains(t, args, "x'; DROP TABLE users;--")
}

func TestCompileQueryReadsPeopleOnce(t *testing.T) {
	names := &fakeNames{users: []*thunderdome.ItemAssignee{{ID: "ann-id", Name: "Ann"}, {ID: "bob-id", Name: "Bob"}}}

	_, _, err := compile(t, `assignee = Ann OR assignee = Bob`, names)

	require.NoError(t, err)
	assert.Equal(t, 1, names.reads)
}

func TestCompileQueryErrors(t *testing.T) {
	names := &fakeNames{users: []*thunderdome.ItemAssignee{{ID: "ann-id", Name: "Ann"}}}
	tests := []struct {
		name, query, message string
		userID               string
	}{
		{"a person who is not in the project", `assignee = Zed`, `No one with access is named "Zed"`, "me-id"},
		{"me without anyone signed in", `assignee = me()`, "me() needs a signed in person", ""},
		{"a type that does not exist", `type = Nope`, "", "me-id"},
		{"a field that does not exist", `colour = red`, "", "me-id"},
		{"ordering by an unknown field", `type = Bug ORDER BY colour`, `Can't order by "colour"`, "me-id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := testQueryInput(t, tc.query, names)
			in.userID = tc.userID

			_, _, err := compileQuery(context.Background(), in)

			var queryErr *thunderdome.ItemQueryError
			require.ErrorAs(t, err, &queryErr)
			if tc.message != "" {
				assert.Equal(t, tc.message, queryErr.Message)
			}
		})
	}
}

func TestCompileQueryOrder(t *testing.T) {
	out, _, err := compile(t, `type = Bug ORDER BY priority DESC, created`, &fakeNames{})

	require.NoError(t, err)
	require.Len(t, out.order, 2)
	assert.True(t, out.order[0].descending)
	assert.False(t, out.order[1].descending)
	assert.NotEmpty(t, out.order[0].terms)
}
