package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemLabelsAndReporter(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	person := func(name string) string {
		id := insertUser(t, d)
		exec(`UPDATE thunderdome.users SET name = $2::text, email = $2::text || '@secret.dev' WHERE id = $1`, id, name)

		return id
	}
	join := func(table string, column string, id string, userID string) {
		exec(`INSERT INTO thunderdome.`+table+` (`+column+`, user_id, role) VALUES ($1, $2, 'MEMBER')`, id, userID)
	}

	member := person("Team Member")
	join("team_user", "team_id", f.team, member)
	join("organization_user", "organization_id", f.org, member)
	colleague := person("Org Colleague")
	join("organization_user", "organization_id", f.org, colleague)
	outsider := person("Invited Outsider")
	join("project_user", "project_id", f.teamProject, outsider)
	stranger := person("Unrelated Stranger")
	soloMember := person("Solo Member")
	join("team_user", "team_id", f.soloTeam, soloMember)
	soloGuest := person("Solo Guest")
	join("project_user", "project_id", f.soloProject, soloGuest)

	names := func(projectID string, viewerID string, isAdmin bool, search string) []string {
		users, err := items.SearchItemReporters(ctx, projectID, viewerID, isAdmin, search)
		require.NoError(t, err)
		result := make([]string, 0, len(users))
		for _, u := range users {
			result = append(result, u.Name)
		}

		return result
	}

	t.Run("who can be searched", func(t *testing.T) {
		everyone := []string{"Invited Outsider", "Org Colleague", "Team Member"}
		tests := []struct {
			name    string
			project string
			viewer  string
			isAdmin bool
			search  string
			want    []string
		}{
			{"a member searches the organization", f.teamProject, member, false, "", everyone},
			{"an organization member without project access is found", f.teamProject, member, false, "colle",
				[]string{"Org Colleague"}},
			{"an outsider only sees the project's people", f.teamProject, outsider, false, "",
				[]string{"Invited Outsider", "Team Member"}},
			{"a global admin searches the organization", f.teamProject, stranger, true, "", everyone},
			{"without an organization the team is searched", f.soloProject, soloMember, false, "",
				[]string{"Solo Guest", "Solo Member"}},
			{"emails are not searched", f.teamProject, member, false, "secret.dev", []string{}},
			{"no wildcards", f.teamProject, member, false, "%", []string{}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.Equal(t, tt.want, names(tt.project, tt.viewer, tt.isAdmin, tt.search))
			})
		}
	})

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := func(actor string, reporter string, labels ...string) thunderdome.ItemInput {
		in := thunderdome.ItemInput{
			Title: "item", TypeID: findLookup(lookups.Types, "task").ID, ActorID: actor, ReporterID: reporter,
			Labels: labels,
		}
		require.NoError(t, in.Normalize())

		return in
	}

	t.Run("reporter", func(t *testing.T) {
		item, err := items.CreateItem(ctx, f.teamProject, member, input(member, ""))
		require.NoError(t, err)
		require.NotNil(t, item.Reporter)
		assert.Equal(t, member, item.Reporter.ID, "defaults to whoever creates it")

		updated, err := items.UpdateItem(ctx, f.teamProject, item.ID, input(member, colleague))
		require.NoError(t, err)
		assert.Equal(t, "Org Colleague", updated.Reporter.Name)

		// someone who couldn't pick the reporter can still save the item as it is
		for _, reporter := range []string{"", colleague} {
			updated, err = items.UpdateItem(ctx, f.teamProject, item.ID, input(outsider, reporter))
			require.NoError(t, err)
			assert.Equal(t, colleague, updated.Reporter.ID)
		}
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, input(outsider, outsider))
		require.NoError(t, err)
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, input(outsider, colleague))
		assert.ErrorIs(t, err, thunderdome.ErrItemReporterInvalid)
		_, err = items.CreateItem(ctx, f.teamProject, member, input(member, stranger))
		assert.ErrorIs(t, err, thunderdome.ErrItemReporterInvalid)

		exec(`DELETE FROM thunderdome.users WHERE id = $1`, outsider)
		gone, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Nil(t, gone.Reporter)
	})

	t.Run("labels", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.project_item`)
		first, err := items.CreateItem(ctx, f.teamProject, member, input(member, "", "Backend", "tech debt"))
		require.NoError(t, err)
		assert.Equal(t, []string{"Backend", "tech debt"}, first.Labels)

		second, err := items.CreateItem(ctx, f.teamProject, member, input(member, "", "BACKEND", "urgent, \"quoted\""))
		require.NoError(t, err)
		assert.Equal(t, []string{"Backend", "urgent, \"quoted\""}, second.Labels, "written as the project already does")

		used, err := items.ListItemLabels(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, []string{"Backend", "tech debt", "urgent, \"quoted\""}, used)
		other, err := items.ListItemLabels(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, other)

		for label, count := range map[string]int{"backend": 2, "Tech Debt": 1, "tech": 0} {
			_, found, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Label: label}, 10, 0)
			require.NoError(t, err)
			assert.Equal(t, count, found, label)
		}

		// capitals follow the managed label, which only renaming it changes
		renamed, err := items.UpdateItem(ctx, f.teamProject, first.ID, input(member, "", "Tech Debt"))
		require.NoError(t, err)
		assert.Equal(t, []string{"tech debt"}, renamed.Labels, "written as the managed label is")
		cleared, err := items.UpdateItem(ctx, f.teamProject, first.ID, input(member, ""))
		require.NoError(t, err)
		assert.Empty(t, cleared.Labels)
	})

	t.Run("existing items get their creator as reporter", func(t *testing.T) {
		var id string
		require.NoError(t, d.DB.QueryRow(
			`SELECT id FROM thunderdome.project_item WHERE project_id = $1 LIMIT 1`, f.teamProject).Scan(&id))
		require.NoError(t, goose.DownTo(d.DB, "migrations", 20261129190000))
		require.NoError(t, goose.Up(d.DB, "migrations"))

		item, err := items.GetItem(ctx, f.teamProject, id)
		require.NoError(t, err)
		require.NotNil(t, item.Reporter)
		assert.Equal(t, member, item.Reporter.ID)
	})
}
