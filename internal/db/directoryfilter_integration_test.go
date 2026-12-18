package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDirectoryFiltersAndSkillPage(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	deptID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Research') RETURNING id`, orgID)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id, department_id)
		VALUES ('alpha', $1, $2) RETURNING id`, orgID, deptID)
	roleID := insertID(t, d, `INSERT INTO thunderdome.organization_role (organization_id, name)
		VALUES ($1, 'Architect') RETURNING id`, orgID)
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	newMember := func(name string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			orgID, id)
		return id
	}
	amy, ben, cat := newMember("Amy"), newMember("Ben"), newMember("Cat")
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2)`, teamID, amy)
	exec(`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id) VALUES ($1, $2, $3)`,
		orgID, ben, roleID)

	set := func(userID, name, level string, mentor, learning bool) {
		require.NoError(t, teams.MemberSkillSet(ctx, orgID, userID,
			thunderdome.MemberSkillUpdate{Name: name, Level: level, Mentor: mentor, Learning: learning}))
	}
	set(amy, "Go", "expert", false, false)
	set(amy, "Rust", "beginner", true, false)
	set(ben, "Go", "beginner", true, false)
	set(cat, "Go", "", false, true)

	scope := thunderdome.DirectoryScope{OrganizationID: orgID}
	names := func(t *testing.T, filter thunderdome.DirectoryFilter) ([]string, int) {
		entries, total, err := teams.DirectoryPage(ctx, scope, filter)
		require.NoError(t, err)
		found := make([]string, 0)
		for _, e := range entries {
			found = append(found, e.Name)
		}
		return found, total
	}
	level := func(name string) int {
		n, ok := thunderdome.MemberSkillUpdate{Level: name}.LevelNumber()
		require.True(t, ok)
		return n
	}

	t.Run("filters", func(t *testing.T) {
		for _, tt := range []struct {
			name   string
			filter thunderdome.DirectoryFilter
			want   []string
		}{
			{"level in any skill", thunderdome.DirectoryFilter{Level: level("expert")}, []string{"Amy"}},
			{"level of the skill asked for", thunderdome.DirectoryFilter{Skill: "rust", Level: level("expert")}, []string{}},
			{"mentor of the skill asked for", thunderdome.DirectoryFilter{Skill: "go", Mentor: true}, []string{"Ben"}},
			{"any mentor", thunderdome.DirectoryFilter{Mentor: true}, []string{"Amy", "Ben"}},
			{"wanting to learn isn't having", thunderdome.DirectoryFilter{Skill: "go"}, []string{"Amy", "Ben"}},
			{"role", thunderdome.DirectoryFilter{RoleID: roleID}, []string{"Ben"}},
			{"department through its teams", thunderdome.DirectoryFilter{DepartmentID: deptID}, []string{"Amy"}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				found, _ := names(t, tt.filter)
				assert.Equal(t, tt.want, found)
			})
		}
	})

	t.Run("pages of people and skills", func(t *testing.T) {
		found, total := names(t, thunderdome.DirectoryFilter{Limit: 2, Offset: 2})
		assert.Equal(t, []string{"Cat"}, found)
		assert.Equal(t, 3, total)

		skills, count, err := teams.DirectorySkills(ctx, scope, thunderdome.DirectorySkillFilter{Limit: 1, Offset: 1})
		require.NoError(t, err)
		require.Len(t, skills, 1)
		assert.Equal(t, "Rust", skills[0].Name)
		assert.Equal(t, 2, count)
		skills, _, err = teams.DirectorySkills(ctx, scope, thunderdome.DirectorySkillFilter{Query: "us"})
		require.NoError(t, err)
		require.Len(t, skills, 1)
	})

	t.Run("filter options", func(t *testing.T) {
		options, err := teams.DirectoryFilterOptions(ctx, scope, "", false)
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.DirectoryTeam{{ID: teamID, Name: "alpha"}}, options.Teams)
		assert.Equal(t, []thunderdome.DirectoryTeam{{ID: deptID, Name: "Research"}}, options.Departments)
		assert.Equal(t, []thunderdome.DirectoryTeam{{ID: roleID, Name: "Architect"}}, options.Roles)
	})

	t.Run("a skill's page lists only those who show it", func(t *testing.T) {
		skills, _, err := teams.DirectorySkills(ctx, scope, thunderdome.DirectorySkillFilter{Query: "Go"})
		require.NoError(t, err)
		goID := skills[0].ID
		people := func(learning bool) []string {
			list, total, err := teams.OrganizationSkillPeople(ctx, orgID, goID, learning, 20, 0)
			require.NoError(t, err)
			assert.Equal(t, len(list), total)
			found := make([]string, 0)
			for _, p := range list {
				found = append(found, p.Name)
			}
			return found
		}
		assert.Equal(t, []string{"Amy", "Ben"}, people(false))
		assert.Equal(t, []string{"Cat"}, people(true))

		hidden := false
		for _, id := range []string{amy, cat} {
			require.NoError(t, teams.MemberProfileSave(ctx, orgID, id,
				thunderdome.MemberProfileUpdate{ShowSkills: &hidden}))
		}
		assert.Equal(t, []string{"Ben"}, people(false))
		assert.Empty(t, people(true))
		found, _ := names(t, thunderdome.DirectoryFilter{Level: level("expert")})
		assert.Empty(t, found)

		skill, err := teams.OrganizationSkillGet(ctx, orgID, goID)
		require.NoError(t, err)
		assert.Equal(t, "Go", skill.Name)
		require.NoError(t, teams.OrganizationSkillSettingsSave(ctx, orgID, false))
		set(ben, "Welding", "", false, false)
		var pendingID string
		require.NoError(t, d.DB.QueryRow(
			`SELECT id FROM thunderdome.organization_skill WHERE name = 'Welding'`).Scan(&pendingID))
		_, err = teams.OrganizationSkillGet(ctx, orgID, pendingID)
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationSkillNotFound)
	})
}
