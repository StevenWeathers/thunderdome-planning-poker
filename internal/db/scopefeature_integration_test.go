package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/scopefeature"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestScopeFeatures(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	userID := insertUser(t, d)
	features := &scopefeature.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}

	org, err := orgs.OrganizationCreate(ctx, userID, "Acme", "")
	require.NoError(t, err)
	dept, err := orgs.DepartmentCreate(ctx, org.ID, "Platform", "")
	require.NoError(t, err)
	deptTeam, err := orgs.DepartmentTeamCreate(ctx, dept.ID, "Core", "")
	require.NoError(t, err)
	orgTeam, err := orgs.OrganizationTeamCreate(ctx, org.ID, "Ops", "")
	require.NoError(t, err)

	get := func(kind thunderdome.ScopeFeatureKind, id string) thunderdome.ScopeFeatureSettings {
		settings, err := features.GetScopeFeatures(ctx, kind, id)
		require.NoError(t, err)
		return settings
	}

	t.Run("everything is visible by default", func(t *testing.T) {
		for kind, id := range map[thunderdome.ScopeFeatureKind]string{
			thunderdome.ScopeFeatureOrganization: org.ID,
			thunderdome.ScopeFeatureDepartment:   dept.ID,
			thunderdome.ScopeFeatureTeam:         deptTeam.ID,
		} {
			assert.Equal(t, thunderdome.ScopeFeatureSettings{Hidden: []string{}, Inherited: []string{}}, get(kind, id))
		}
	})

	t.Run("children inherit what their parents hide", func(t *testing.T) {
		require.NoError(t, features.SetScopeFeatures(ctx, thunderdome.ScopeFeatureOrganization, org.ID, []string{"wiki", "poker"}))
		require.NoError(t, features.SetScopeFeatures(ctx, thunderdome.ScopeFeatureDepartment, dept.ID, []string{"retro"}))
		require.NoError(t, features.SetScopeFeatures(ctx, thunderdome.ScopeFeatureTeam, deptTeam.ID, []string{"checkin"}))

		assert.Equal(t, []string{"poker", "wiki"}, get(thunderdome.ScopeFeatureOrganization, org.ID).Hidden)
		assert.Empty(t, get(thunderdome.ScopeFeatureOrganization, org.ID).Inherited)

		deptSettings := get(thunderdome.ScopeFeatureDepartment, dept.ID)
		assert.Equal(t, []string{"retro"}, deptSettings.Hidden)
		assert.Equal(t, []string{"poker", "wiki"}, deptSettings.Inherited)

		teamSettings := get(thunderdome.ScopeFeatureTeam, deptTeam.ID)
		assert.Equal(t, []string{"checkin"}, teamSettings.Hidden)
		assert.Equal(t, []string{"poker", "retro", "wiki"}, teamSettings.Inherited)

		// a team straight in the organization has no department between
		assert.Equal(t, []string{"poker", "wiki"}, get(thunderdome.ScopeFeatureTeam, orgTeam.ID).Inherited)
	})

	t.Run("saving replaces the list and keeps the data of others", func(t *testing.T) {
		require.NoError(t, features.SetScopeFeatures(ctx, thunderdome.ScopeFeatureOrganization, org.ID, []string{}))

		assert.Empty(t, get(thunderdome.ScopeFeatureOrganization, org.ID).Hidden)
		assert.Equal(t, []string{"retro"}, get(thunderdome.ScopeFeatureDepartment, dept.ID).Hidden)
		assert.Equal(t, []string{"retro"}, get(thunderdome.ScopeFeatureTeam, deptTeam.ID).Inherited)
	})
}
