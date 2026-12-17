package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestQueryItemsAcrossProjects(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	ada := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('Ada Lovelace', 'GUEST') RETURNING id`)
	grace := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('Grace Hopper', 'GUEST') RETURNING id`)
	member := func(team string, user string, role string) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, team, user, role)
		require.NoError(t, err)
	}
	// Ada is in the team and the solo team, Grace in the solo team alone
	member(f.team, ada, "ADMIN")
	member(f.soloTeam, ada, "MEMBER")
	member(f.soloTeam, grace, "ADMIN")
	_, err := d.DB.Exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.dept, ada)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, ada)
	require.NoError(t, err)
	// and a project nobody of the two can open
	hidden := insert(`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('HID', 'hidden', $1) RETURNING id`,
		insert(`INSERT INTO thunderdome.team (name) VALUES ('elsewhere') RETURNING id`))

	create := func(project string, user string, in thunderdome.ItemInput) {
		lookups, err := items.GetProjectItemLookups(ctx, project)
		require.NoError(t, err)
		in.ActorID = user
		in.TypeID = findLookup(lookups.Types, in.TypeID).ID
		require.NoError(t, in.Normalize())
		_, err = items.CreateItem(ctx, project, user, in)
		require.NoError(t, err)
	}
	create(f.teamProject, ada, thunderdome.ItemInput{Title: "team bug", TypeID: "bug", AssigneeIDs: []string{ada}})
	create(f.teamProject, ada, thunderdome.ItemInput{Title: "team task", TypeID: "task"})
	create(f.soloProject, grace, thunderdome.ItemInput{Title: "solo bug", TypeID: "bug", AssigneeIDs: []string{grace}})
	create(hidden, grace, thunderdome.ItemInput{Title: "hidden bug", TypeID: "bug"})

	run := func(t *testing.T, viewer string, input thunderdome.CrossItemQuery) []string {
		t.Helper()
		found, count, err := items.QueryItems(ctx, thunderdome.ItemViewer{UserID: viewer}, input, 50, 0)
		require.NoError(t, err, input.Query)
		assert.Equal(t, len(found), count)
		titles := make([]string, 0, len(found))
		for _, item := range found {
			assert.NotEmpty(t, item.ProjectName)
			assert.NotEmpty(t, item.Type.Name)
			titles = append(titles, item.Title)
		}
		return titles
	}

	tests := []struct {
		name  string
		input thunderdome.CrossItemQuery
		want  []string
	}{
		{"every project the person can open", thunderdome.CrossItemQuery{}, []string{"team bug", "team task", "solo bug"}},
		{"types match by name in each", thunderdome.CrossItemQuery{Query: "type = Bug"}, []string{"team bug", "solo bug"}},
		{"a project by key", thunderdome.CrossItemQuery{Query: "project = team"}, []string{"team bug", "team task"}},
		{"projects in a list", thunderdome.CrossItemQuery{Query: "project in (TEAM, SOLO) AND type != Task"},
			[]string{"team bug", "solo bug"}},
		{"a project they can't open is no error and no items", thunderdome.CrossItemQuery{Query: "project = HID"}, nil},
		{"me", thunderdome.CrossItemQuery{Query: "assignee = me()"}, []string{"team bug"}},
		{"people by name", thunderdome.CrossItemQuery{Query: "assignee = \"Grace Hopper\""}, []string{"solo bug"}},
		{"nobody", thunderdome.CrossItemQuery{Query: "assignee is empty"}, []string{"team task"}},
		{"a status category", thunderdome.CrossItemQuery{Query: "statusCategory != done AND type = bug"},
			[]string{"team bug", "solo bug"}},
		{"a name no project has", thunderdome.CrossItemQuery{Query: "status = Nope"}, nil},
		{"the dashboard list", thunderdome.CrossItemQuery{TimeZone: "UTC", Query: "assignee = me() AND statusCategory != done ORDER BY priority ASC, updated DESC"},
			[]string{"team bug"}},
		{"grouped by project", thunderdome.CrossItemQuery{GroupBy: "project", Query: "type in (bug, task) ORDER BY title"},
			[]string{"solo bug", "team bug", "team task"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, ada, tt.input)
			if tt.want == nil {
				assert.Empty(t, got)
			} else if tt.input.GroupBy != "" {
				assert.Equal(t, tt.want, got)
			} else {
				assert.ElementsMatch(t, tt.want, got)
			}
		})
	}

	t.Run("each person sees their own projects", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"solo bug"}, run(t, grace, thunderdome.CrossItemQuery{}))
		assert.Equal(t, []string{"solo bug"}, run(t, grace, thunderdome.CrossItemQuery{Query: "type = Bug"}))
	})

	t.Run("a global admin sees every project", func(t *testing.T) {
		found, _, err := items.QueryItems(ctx, thunderdome.ItemViewer{UserID: ada, IsAdmin: true},
			thunderdome.CrossItemQuery{Query: "type = Bug"}, 50, 0)
		require.NoError(t, err)
		assert.Len(t, found, 3)
	})

	t.Run("archived projects are left out unless asked for", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.soloProject)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"team bug", "team task"}, run(t, ada, thunderdome.CrossItemQuery{}))
		assert.ElementsMatch(t, []string{"team bug", "team task", "solo bug"},
			run(t, ada, thunderdome.CrossItemQuery{IncludeArchivedProjects: true}))
	})

	t.Run("custom fields and bad queries are refused", func(t *testing.T) {
		for _, query := range []string{"\"Customer tier\" = Gold", "colour = red", "type =", "status = x; DROP TABLE y"} {
			_, _, err := items.QueryItems(ctx, thunderdome.ItemViewer{UserID: ada}, thunderdome.CrossItemQuery{Query: query}, 50, 0)
			var invalid *thunderdome.ItemQueryError
			assert.True(t, errors.As(err, &invalid), query)
		}
	})

	t.Run("my work is views of this kind", func(t *testing.T) {
		for _, view := range thunderdome.SystemQueryViews() {
			found, _, err := items.QueryItems(ctx, thunderdome.ItemViewer{UserID: ada},
				thunderdome.CrossItemQuery{Query: view.Query, GroupBy: view.GroupBy}, 50, 0)
			require.NoError(t, err, view.ID)
			if view.ID == thunderdome.WorkViewAssigned {
				require.Len(t, found, 1)
				assert.Equal(t, "team bug", found[0].Title)
			}
		}
	})
}

func TestQueryViews(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	admin := insertUser(t, d)
	member := insertUser(t, d)
	outsider := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`,
		f.team, admin, member)
	require.NoError(t, err)

	save := func(user string, in thunderdome.QueryViewInput) (*thunderdome.QueryView, error) {
		require.NoError(t, in.Normalize())
		return items.CreateQueryView(ctx, user, in)
	}
	names := func(user string) []string {
		views, err := items.ListQueryViews(ctx, user)
		require.NoError(t, err)
		out := make([]string, 0, len(views))
		for _, v := range views {
			out = append(out, v.Name)
		}
		return out
	}

	mine, err := save(member, thunderdome.QueryViewInput{Name: "Mine", Query: "type = bug", GroupBy: "project"})
	require.NoError(t, err)
	assert.True(t, mine.CanEdit)
	shared, err := save(admin, thunderdome.QueryViewInput{
		Name: "Team bugs", Query: "type = bug", Scope: thunderdome.QueryViewScopeTeam, ScopeID: f.team})
	require.NoError(t, err)
	assert.Equal(t, "integration", shared.ScopeName)

	t.Run("the system views come first, then own and shared", func(t *testing.T) {
		assert.Equal(t, []string{"assigned", "reported", "watching", "Mine", "Team bugs"}, names(member))
		assert.Equal(t, []string{"assigned", "reported", "watching", "Team bugs"}, names(admin))
		assert.Equal(t, []string{"assigned", "reported", "watching"}, names(outsider))
	})

	t.Run("only an admin shares", func(t *testing.T) {
		_, err := save(member, thunderdome.QueryViewInput{
			Name: "Nope", Query: "type = bug", Scope: thunderdome.QueryViewScopeTeam, ScopeID: f.team})
		assert.ErrorIs(t, err, thunderdome.ErrQueryViewForbidden)
		_, err = save(outsider, thunderdome.QueryViewInput{
			Name: "Nope", Query: "type = bug", Scope: thunderdome.QueryViewScopeOrganization, ScopeID: f.org})
		assert.ErrorIs(t, err, thunderdome.ErrQueryViewForbidden)
	})

	t.Run("a member opens a shared view but doesn't change it", func(t *testing.T) {
		views, err := items.ListQueryViews(ctx, member)
		require.NoError(t, err)
		for _, v := range views {
			if v.ID == shared.ID {
				assert.False(t, v.CanEdit)
			}
		}
		_, err = items.UpdateQueryView(ctx, member, shared.ID, thunderdome.QueryViewInput{Name: "x", Query: "type = task"})
		assert.ErrorIs(t, err, thunderdome.ErrQueryViewForbidden)
		assert.ErrorIs(t, items.DeleteQueryView(ctx, member, shared.ID), thunderdome.ErrQueryViewForbidden)
		_, err = items.UpdateQueryView(ctx, outsider, shared.ID, thunderdome.QueryViewInput{Name: "x", Query: "type = task"})
		assert.ErrorIs(t, err, thunderdome.ErrQueryViewNotFound)
	})

	t.Run("names are unique in a scope, ignoring case", func(t *testing.T) {
		_, err := save(member, thunderdome.QueryViewInput{Name: "mine", Query: "type = task"})
		assert.ErrorIs(t, err, thunderdome.ErrQueryViewExists)
		_, err = save(admin, thunderdome.QueryViewInput{Name: "mine", Query: "type = task"})
		assert.NoError(t, err)
	})

	t.Run("an admin updates and deletes a shared view", func(t *testing.T) {
		updated, err := items.UpdateQueryView(ctx, admin, shared.ID,
			thunderdome.QueryViewInput{Name: "Team tasks", Query: "type = task", GroupBy: "status"})
		require.NoError(t, err)
		assert.Equal(t, "Team tasks", updated.Name)
		assert.Equal(t, thunderdome.QueryViewScopeTeam, updated.Scope)
		require.NoError(t, items.DeleteQueryView(ctx, admin, shared.ID))
		assert.NotContains(t, names(member), "Team tasks")
	})

	t.Run("the limit of a person's views", func(t *testing.T) {
		for i := range thunderdome.QueryViewMaxPerUser - 1 {
			_, err := save(outsider, thunderdome.QueryViewInput{Name: "v" + string(rune('A'+i/26)) + string(rune('a'+i%26)), Query: "type = bug"})
			require.NoError(t, err)
		}
		_, err := save(outsider, thunderdome.QueryViewInput{Name: "one too many", Query: "type = bug"})
		// the outsider has 49 so far, one more fits
		require.NoError(t, err)
		_, err = save(outsider, thunderdome.QueryViewInput{Name: "past it", Query: "type = bug"})
		assert.ErrorIs(t, err, thunderdome.ErrQueryViewLimitReached)
	})
}
