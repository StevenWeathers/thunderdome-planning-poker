package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDirectoryOnlyShowsWhatPeopleShare(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	deptID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'dept') RETURNING id`, orgID)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id, department_id)
		VALUES ('alpha', $1, $2) RETURNING id`, orgID, deptID)
	otherTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('beta', $1) RETURNING id`, orgID)
	strangerTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('stranger') RETURNING id`)

	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'GUEST') RETURNING id`, name)
	}
	sharer, hider, orgOnly, stranger := newUser("Sharer"), newUser("Hider"), newUser("OrgOnly"), newUser("Stranger")
	join := func(teamID, userID, title string) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, title) VALUES ($1, $2, $3)`, teamID, userID, title)
		require.NoError(t, err)
	}
	join(teamID, sharer, "Backend Developer")
	join(otherTeamID, sharer, "")
	join(teamID, hider, "Designer")
	join(strangerTeamID, stranger, "Outsider")
	_, err := d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, title) VALUES ($1, $2, 'Founder')`, orgID, orgOnly)
	require.NoError(t, err)

	profile := &thunderdome.DirectoryProfile{
		Skills: []string{"Go", "PostgreSQL"}, Timezone: "Europe/Berlin", AskMeAbout: "Database migrations",
		ShowTitle: true, ShowSkills: true, ShowTimezone: true, ShowAskMeAbout: true,
	}
	// those on the organization's teams belong to it, where their profile says what to ask them about
	for _, id := range []string{sharer, hider} {
		_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id) VALUES ($1, $2)`, orgID, id)
		require.NoError(t, err)
	}
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, ask_me_about)
		VALUES ($1, $2, 'Database migrations')`, orgID, sharer)
	require.NoError(t, err)
	require.NoError(t, teams.DirectoryProfileSave(ctx, sharer, profile))
	// Hider filled everything in but shares nothing
	require.NoError(t, teams.DirectoryProfileSave(ctx, hider, &thunderdome.DirectoryProfile{
		Skills: []string{"Go"}, Timezone: "Asia/Tokyo", AskMeAbout: "Secrets",
	}))

	// within an organization skills come from the profile there
	for _, id := range []string{sharer, hider} {
		require.NoError(t, teams.MemberSkillSet(ctx, orgID, id, thunderdome.MemberSkillUpdate{Name: "Go"}))
	}
	require.NoError(t, teams.MemberSkillSet(ctx, orgID, sharer, thunderdome.MemberSkillUpdate{Name: "PostgreSQL"}))
	_, err = d.DB.Exec(`UPDATE thunderdome.organization_member_profile SET show_skills = FALSE WHERE user_id = $1`, hider)
	require.NoError(t, err)

	got, err := teams.DirectoryProfileGet(ctx, sharer)
	require.NoError(t, err)
	assert.Equal(t, profile, got)
	empty, err := teams.DirectoryProfileGet(ctx, stranger)
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.DirectoryProfile{Skills: []string{}}, empty)

	byName := func(entries []*thunderdome.DirectoryEntry) map[string]*thunderdome.DirectoryEntry {
		m := map[string]*thunderdome.DirectoryEntry{}
		for _, e := range entries {
			m[e.Name] = e
		}
		return m
	}

	t.Run("team scope lists its members with shared fields only", func(t *testing.T) {
		entries, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{TeamID: teamID}, thunderdome.DirectoryFilter{})
		require.NoError(t, err)
		people := byName(entries)
		require.Len(t, people, 2)
		assert.Equal(t, "Backend Developer", people["Sharer"].Title)
		assert.Equal(t, []string{"Go", "PostgreSQL"}, people["Sharer"].Skills)
		assert.Equal(t, "Europe/Berlin", people["Sharer"].Timezone)
		assert.Equal(t, "Database migrations", people["Sharer"].AskMeAbout)
		assert.Equal(t, []thunderdome.DirectoryTeam{{ID: teamID, Name: "alpha"}}, people["Sharer"].Teams)

		hidden := people["Hider"]
		assert.Empty(t, hidden.Title)
		assert.Empty(t, hidden.Skills)
		assert.Empty(t, hidden.Timezone)
		assert.Empty(t, hidden.AskMeAbout)
	})

	t.Run("organization scope includes direct members and every team of a person", func(t *testing.T) {
		entries, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: orgID}, thunderdome.DirectoryFilter{})
		require.NoError(t, err)
		people := byName(entries)
		require.Len(t, people, 3)
		assert.NotContains(t, people, "Stranger")
		assert.Len(t, people["Sharer"].Teams, 2)
		assert.Empty(t, people["OrgOnly"].Teams)
	})

	t.Run("department scope only lists its teams", func(t *testing.T) {
		entries, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: orgID, DepartmentID: deptID}, thunderdome.DirectoryFilter{})
		require.NoError(t, err)
		assert.Len(t, byName(entries), 2)

		entries, err = teams.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: strangerTeamID, DepartmentID: deptID}, thunderdome.DirectoryFilter{})
		require.NoError(t, err)
		assert.Empty(t, entries)
	})

	t.Run("search never matches hidden fields", func(t *testing.T) {
		scope := thunderdome.DirectoryScope{OrganizationID: orgID}
		for _, tt := range []struct {
			name   string
			filter thunderdome.DirectoryFilter
			want   []string
		}{
			{"name", thunderdome.DirectoryFilter{Query: "shar"}, []string{"Sharer"}},
			{"shared skill", thunderdome.DirectoryFilter{Query: "postgres"}, []string{"Sharer"}},
			{"shared ask me about", thunderdome.DirectoryFilter{Query: "migrations"}, []string{"Sharer"}},
			{"hidden ask me about", thunderdome.DirectoryFilter{Query: "secrets"}, []string{}},
			{"hidden title", thunderdome.DirectoryFilter{Query: "designer"}, []string{}},
			{"skill lookup ignores hidden skills", thunderdome.DirectoryFilter{Skill: "go"}, []string{"Sharer"}},
			{"wildcards are literal", thunderdome.DirectoryFilter{Query: "%"}, []string{}},
			{"team", thunderdome.DirectoryFilter{TeamID: otherTeamID}, []string{"Sharer"}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				entries, err := teams.DirectoryList(ctx, scope, tt.filter)
				require.NoError(t, err)
				names := []string{}
				for _, e := range entries {
					names = append(names, e.Name)
				}
				assert.ElementsMatch(t, tt.want, names)
			})
		}
	})

	t.Run("skills count only shared skills", func(t *testing.T) {
		skills, _, err := teams.DirectorySkills(ctx, thunderdome.DirectoryScope{OrganizationID: orgID},
			thunderdome.DirectorySkillFilter{})
		require.NoError(t, err)
		require.Len(t, skills, 2)
		assert.Equal(t, []string{"Go", "PostgreSQL"}, []string{skills[0].Name, skills[1].Name})
		assert.NotEmpty(t, skills[0].ID)
	})
}
