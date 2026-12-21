package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestEntityColors(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	userID := insertUser(t, d)
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}

	t.Run("everything that exists starts gray", func(t *testing.T) {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('plain') RETURNING id`)

		got, err := teams.TeamGetByID(ctx, teamID)
		require.NoError(t, err)
		assert.Equal(t, "gray", got.Color)
	})

	t.Run("a team", func(t *testing.T) {
		created, err := teams.TeamCreate(ctx, userID, "colored", "teal")
		require.NoError(t, err)
		assert.Equal(t, "teal", created.Color)

		plain, err := teams.TeamCreate(ctx, userID, "plain", "")
		require.NoError(t, err)
		assert.Equal(t, "gray", plain.Color)

		// the creator still becomes its admin
		listed := teams.TeamListByUser(ctx, userID, 20, 0)
		colors := map[string]string{}
		for _, listedTeam := range listed {
			colors[listedTeam.ID] = listedTeam.Color
		}
		assert.Equal(t, "teal", colors[created.ID])
		assert.Equal(t, "gray", colors[plain.ID])
		assert.Equal(t, "teal", teams.TeamListByUserNonOrg(ctx, userID, 20, 0)[0].Color)

		renamed, err := teams.TeamUpdate(ctx, created.ID, "renamed", "")
		require.NoError(t, err)
		assert.Equal(t, "renamed", renamed.Name)
		assert.Equal(t, "teal", renamed.Color, "leaving the color out keeps it")

		recolored, err := teams.TeamUpdate(ctx, created.ID, "renamed", "rose")
		require.NoError(t, err)
		assert.Equal(t, "rose", recolored.Color)

		got, err := teams.TeamGetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, "rose", got.Color)
	})

	t.Run("an organization, its departments and their teams", func(t *testing.T) {
		org, err := orgs.OrganizationCreate(ctx, userID, "Acme", "indigo")
		require.NoError(t, err)
		assert.Equal(t, "indigo", org.Color)

		got, err := orgs.OrganizationGetByID(ctx, org.ID)
		require.NoError(t, err)
		assert.Equal(t, "indigo", got.Color)
		assert.Equal(t, "indigo", orgs.OrganizationListByUser(ctx, userID, 20, 0)[0].Color)
		assert.Equal(t, "indigo", listedOrgs(t, orgs)[0].Color)

		kept, err := orgs.OrganizationUpdate(ctx, org.ID, "Acme Inc", "")
		require.NoError(t, err)
		assert.Equal(t, "indigo", kept.Color)
		changed, err := orgs.OrganizationUpdate(ctx, org.ID, "Acme Inc", "amber")
		require.NoError(t, err)
		assert.Equal(t, "amber", changed.Color)

		dept, err := orgs.DepartmentCreate(ctx, org.ID, "Platform", "lime")
		require.NoError(t, err)
		assert.Equal(t, "lime", dept.Color)
		plainDept, err := orgs.DepartmentCreate(ctx, org.ID, "Ops", "")
		require.NoError(t, err)
		assert.Equal(t, "gray", plainDept.Color)

		gotDept, err := orgs.DepartmentGetByID(ctx, dept.ID)
		require.NoError(t, err)
		assert.Equal(t, "lime", gotDept.Color)
		depts := map[string]string{}
		for _, listed := range orgs.OrganizationDepartmentList(ctx, org.ID, 20, 0) {
			depts[listed.ID] = listed.Color
		}
		assert.Equal(t, map[string]string{dept.ID: "lime", plainDept.ID: "gray"}, depts)

		keptDept, err := orgs.DepartmentUpdate(ctx, dept.ID, "Platform Eng", "")
		require.NoError(t, err)
		assert.Equal(t, "lime", keptDept.Color)
		changedDept, err := orgs.DepartmentUpdate(ctx, dept.ID, "Platform Eng", "cyan")
		require.NoError(t, err)
		assert.Equal(t, "cyan", changedDept.Color)

		orgTeam, err := orgs.OrganizationTeamCreate(ctx, org.ID, "Core", "pink")
		require.NoError(t, err)
		assert.Equal(t, "pink", orgTeam.Color)
		assert.Equal(t, "pink", orgs.OrganizationTeamList(ctx, org.ID, 20, 0)[0].Color)

		deptTeam, err := orgs.DepartmentTeamCreate(ctx, dept.ID, "Infra", "sky")
		require.NoError(t, err)
		assert.Equal(t, "sky", deptTeam.Color)
		assert.Equal(t, "sky", orgs.DepartmentTeamList(ctx, dept.ID, 20, 0)[0].Color)
	})

	t.Run("a project", func(t *testing.T) {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('owner') RETURNING id`)

		colored := &thunderdome.Project{ProjectKey: "COL", Name: "Colored", Color: "violet", TeamID: &teamID}
		require.NoError(t, projects.CreateProject(ctx, colored))
		assert.Equal(t, "violet", colored.Color)

		plain := &thunderdome.Project{ProjectKey: "PLN", Name: "Plain", TeamID: &teamID}
		require.NoError(t, projects.CreateProject(ctx, plain))
		assert.Equal(t, "gray", plain.Color)

		got, err := projects.GetProjectByID(ctx, colored.ID)
		require.NoError(t, err)
		assert.Equal(t, "violet", got.Color)

		kept := &thunderdome.Project{ID: colored.ID, Name: "Renamed", TeamID: &teamID}
		require.NoError(t, projects.UpdateTeamProject(ctx, kept))
		assert.Equal(t, "violet", kept.Color, "leaving the color out keeps it")

		changed := &thunderdome.Project{ID: colored.ID, Name: "Renamed", Color: "emerald", TeamID: &teamID}
		require.NoError(t, projects.UpdateTeamProject(ctx, changed))
		assert.Equal(t, "emerald", changed.Color)

		adminChanged := &thunderdome.Project{ID: colored.ID, Name: "Renamed", Color: "red", TeamID: &teamID}
		require.NoError(t, projects.UpdateProject(ctx, adminChanged))
		assert.Equal(t, "red", adminChanged.Color)

		viewContext, err := projects.GetProjectContext(ctx, colored.ID, userID)
		require.NoError(t, err)
		assert.Equal(t, "gray", viewContext.Team.Color, "the owner's own color")

		_, err = d.DB.Exec(`UPDATE thunderdome.team SET color = 'orange' WHERE id = $1`, teamID)
		require.NoError(t, err)
		viewContext, err = projects.GetProjectContext(ctx, colored.ID, userID)
		require.NoError(t, err)
		assert.Equal(t, "orange", viewContext.Team.Color)
	})
}

func listedOrgs(t *testing.T, orgs *team.OrganizationService) []*thunderdome.Organization {
	t.Helper()

	listed, _, err := orgs.OrganizationList(context.Background(), "", 20, 0)
	require.NoError(t, err)

	return listed
}
