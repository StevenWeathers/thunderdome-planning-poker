package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/competency"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCompetencyLibrary(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	s := &competency.Service{DB: f.s.DB}
	boss, ann, dan, outsider := f.ids["boss"], f.ids["ann"], f.ids["dan"], f.ids["outsider"]
	f.exec(`UPDATE thunderdome.organization_user SET role = 'ADMIN' WHERE user_id = $1`, boss)
	f.exec(`UPDATE thunderdome.department_user SET role = 'ADMIN' WHERE user_id = $1`, ann)
	var orgRole, deptRole string
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.organization_role (organization_id, name)
		VALUES ($1, 'Engineer') RETURNING id`, f.org).Scan(&orgRole))
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.organization_role (organization_id, department_id, name)
		VALUES ($1, $2, 'Data engineer') RETURNING id`, f.org, f.dept).Scan(&deptRole))
	f.exec(`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id) VALUES ($1, $2, $3)`,
		f.org, dan, orgRole)

	input := thunderdome.CompetencyInput{Name: "Delivery", Levels: []string{"Ships with help", "Ships alone"}}
	require.NoError(t, input.Normalize())
	require.NoError(t, s.Save(ctx, boss, f.org, "", input))
	assert.ErrorIs(t, s.Save(ctx, boss, f.org, "", input), thunderdome.ErrCompetencyExists)

	library, err := s.Library(ctx, boss, f.org)
	require.NoError(t, err)
	require.True(t, library.CanManage)
	require.Len(t, library.Competencies, 1)
	id := library.Competencies[0].ID
	level := func(n int) []thunderdome.CompetencyExpectation {
		return []thunderdome.CompetencyExpectation{{CompetencyID: id, Level: n}}
	}

	require.NoError(t, s.SetExpected(ctx, boss, f.org, "", orgRole, level(2)))
	assert.ErrorIs(t, s.SetExpected(ctx, boss, f.org, "", orgRole, level(3)), thunderdome.ErrCompetencyInvalid)
	// a department reaches its own roles only
	require.NoError(t, s.SetExpected(ctx, ann, f.org, f.dept, deptRole, level(1)))
	assert.ErrorIs(t, s.SetExpected(ctx, ann, f.org, f.dept, orgRole, level(1)), thunderdome.ErrCompetencyNotFound)

	library, err = s.Library(ctx, dan, f.org)
	require.NoError(t, err)
	assert.False(t, library.CanManage)
	roles := map[string]*thunderdome.CompetencyRole{}
	for _, r := range library.Roles {
		roles[r.ID] = r
	}
	assert.True(t, roles[orgRole].Mine)
	assert.Equal(t, level(2), roles[orgRole].Expected, "a refused change keeps what was there")
	assert.False(t, roles[deptRole].CanManage)
	library, err = s.Library(ctx, ann, f.org)
	require.NoError(t, err)
	for _, r := range library.Roles {
		assert.Equal(t, r.DepartmentID == f.dept, r.CanManage, r.Name)
	}

	// an expected level stays
	shorter := thunderdome.CompetencyInput{Name: "Delivery", Levels: []string{"Ships"}}
	assert.ErrorIs(t, s.Save(ctx, boss, f.org, id, shorter), thunderdome.ErrCompetencyLevelInUse)

	// only members see it, and not with the feature off
	_, err = s.Library(ctx, outsider, f.org)
	assert.ErrorIs(t, err, thunderdome.ErrCompetencyNotFound)
	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'competencies')`, f.team)
	_, err = s.Library(ctx, dan, f.org)
	assert.ErrorIs(t, err, thunderdome.ErrCompetencyNotFound)
	orgs, err := s.Organizations(ctx, dan)
	require.NoError(t, err)
	assert.Empty(t, orgs)

	// a team's choice doesn't stop the organization's admin managing, the organization's does
	f.exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, f.team, boss)
	_, err = s.Library(ctx, boss, f.org)
	require.NoError(t, err)
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature)
		VALUES ($1, 'competencies')`, f.org)
	_, err = s.Library(ctx, boss, f.org)
	assert.ErrorIs(t, err, thunderdome.ErrCompetencyNotFound)
	f.exec(`DELETE FROM thunderdome.organization_hidden_feature WHERE organization_id = $1`, f.org)

	// a department's role merged into an organization one keeps what it expected
	merged := &thunderdome.OrganizationRole{OrganizationID: f.org, Name: "Data engineer",
		Kind: thunderdome.OrganizationRoleKindReporting, ReviewAccess: thunderdome.OrganizationRoleReviewAccessNone}
	_, err = (&team.OrganizationService{DB: f.s.DB, Logger: f.s.Logger}).OrganizationRoleMerge(ctx, boss, merged, false)
	require.NoError(t, err)
	library, err = s.Library(ctx, boss, f.org)
	require.NoError(t, err)
	for _, r := range library.Roles {
		if r.ID == merged.ID {
			assert.Equal(t, level(1), r.Expected)
		}
	}

	// another organization can neither change nor expect it
	var other string
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`).Scan(&other))
	f.exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
		other, outsider)
	assert.ErrorIs(t, s.Delete(ctx, outsider, other, id), thunderdome.ErrCompetencyNotFound)
	assert.ErrorIs(t, s.SetExpected(ctx, outsider, other, "", orgRole, level(1)), thunderdome.ErrCompetencyNotFound)

	// switching roles off hides them and keeps the library
	f.exec(`UPDATE thunderdome.organization SET structure_enabled = FALSE WHERE id = $1`, f.org)
	library, err = s.Library(ctx, boss, f.org)
	require.NoError(t, err)
	assert.Empty(t, library.Roles)
	assert.Len(t, library.Competencies, 1)
	require.NoError(t, s.Delete(ctx, boss, f.org, id))
}
