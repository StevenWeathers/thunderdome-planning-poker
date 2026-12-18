package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSkillMatrix(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('Core', $1) RETURNING id`, orgID)
	newMember := func(name string, onTeam bool) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
		execSQL(t, d, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			orgID, id)
		if onTeam {
			execSQL(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		}
		return id
	}
	amy, ben, cat := newMember("Amy", true), newMember("Ben", true), newMember("Cat", false)
	newMember("Dee", true)

	set := func(userID string, update thunderdome.MemberSkillUpdate) {
		require.NoError(t, teams.MemberSkillSet(ctx, orgID, userID, update))
	}
	set(amy, thunderdome.MemberSkillUpdate{Name: "Go", Level: "expert", Mentor: true})
	set(ben, thunderdome.MemberSkillUpdate{Name: "Go"})
	set(cat, thunderdome.MemberSkillUpdate{Name: "Go", Learning: true})
	set(amy, thunderdome.MemberSkillUpdate{Name: "Rust", Level: "beginner"})
	set(ben, thunderdome.MemberSkillUpdate{Name: "Rust", Learning: true})
	execSQL(t, d, `UPDATE thunderdome.organization_skill SET category = 'Languages' WHERE organization_id = $1 AND name = 'Go'`, orgID)

	org := thunderdome.DirectoryScope{OrganizationID: orgID}
	matrix := func(t *testing.T, scope thunderdome.DirectoryScope, filter thunderdome.SkillMatrixFilter) *thunderdome.SkillMatrix {
		t.Helper()
		m, err := teams.DirectorySkillMatrix(ctx, scope, filter)
		require.NoError(t, err)
		return m
	}
	names := func(m *thunderdome.SkillMatrix) ([]string, []string) {
		skills, people := []string{}, []string{}
		for _, s := range m.Skills {
			skills = append(skills, s.Name)
		}
		for _, p := range m.People {
			people = append(people, p.Name)
		}
		return skills, people
	}

	t.Run("counts keep learners apart from holders", func(t *testing.T) {
		m := matrix(t, org, thunderdome.SkillMatrixFilter{})
		skills, people := names(m)
		assert.Equal(t, []string{"Rust", "Go"}, skills)
		assert.Equal(t, []string{"Amy", "Ben", "Cat"}, people, "Dee shares no skill")
		assert.Equal(t, 1, m.Skills[0].Holders)
		assert.Equal(t, 1, m.Skills[0].Learners)
		assert.Equal(t, 2, m.Skills[1].Holders)
		assert.Equal(t, 1, m.Skills[1].Learners)
		assert.Equal(t, []string{"", "Languages"}, m.Categories)
		assert.Contains(t, m.People[0].Cells, thunderdome.SkillMatrixCell{
			SkillID: m.Skills[1].ID, Level: "expert", Mentor: true,
		})
	})

	t.Run("a team has only its own", func(t *testing.T) {
		m := matrix(t, thunderdome.DirectoryScope{OrganizationID: orgID, TeamID: teamID}, thunderdome.SkillMatrixFilter{})
		_, people := names(m)
		assert.Equal(t, []string{"Amy", "Ben"}, people)
		assert.Equal(t, 0, m.Skills[1].Learners)
	})

	t.Run("narrows and pages", func(t *testing.T) {
		category := "languages"
		m := matrix(t, org, thunderdome.SkillMatrixFilter{Category: &category})
		skills, _ := names(m)
		assert.Equal(t, []string{"Go"}, skills)

		m = matrix(t, org, thunderdome.SkillMatrixFilter{Focus: thunderdome.SkillMatrixSingle})
		skills, people := names(m)
		assert.Equal(t, []string{"Rust"}, skills)
		assert.Equal(t, []string{"Amy", "Ben"}, people)

		assert.Empty(t, matrix(t, org, thunderdome.SkillMatrixFilter{Focus: thunderdome.SkillMatrixWanted}).Skills)

		m = matrix(t, org, thunderdome.SkillMatrixFilter{SkillLimit: 1, SkillOffset: 1, PeopleLimit: 1, PeopleOffset: 1})
		skills, people = names(m)
		assert.Equal(t, []string{"Go"}, skills)
		assert.Equal(t, []string{"Ben"}, people)
		assert.Equal(t, 2, m.SkillTotal)
		assert.Equal(t, 3, m.PeopleTotal)
	})

	t.Run("hidden skills and turned off profiles leave nothing", func(t *testing.T) {
		hidden := false
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, amy, thunderdome.MemberProfileUpdate{ShowSkills: &hidden}))
		m := matrix(t, org, thunderdome.SkillMatrixFilter{})
		skills, people := names(m)
		assert.Equal(t, []string{"Rust", "Go"}, skills)
		assert.Equal(t, []string{"Ben", "Cat"}, people)
		assert.Equal(t, 0, m.Skills[0].Holders)
		assert.Equal(t, 1, m.Skills[1].Holders)

		execSQL(t, d, `UPDATE thunderdome.organization SET profiles_enabled = FALSE WHERE id = $1`, orgID)
		m = matrix(t, org, thunderdome.SkillMatrixFilter{})
		assert.Empty(t, m.Skills)
		assert.Empty(t, m.People)
		assert.Empty(t, m.Categories)
	})
}
