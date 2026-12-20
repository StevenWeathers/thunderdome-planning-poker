package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationPlace(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}

	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type, email)
			VALUES ($1::varchar, 'REGISTERED', $1 || '@example.com') RETURNING id`, name)
	}
	admin, me, boss, mentor, report, gone := newUser("admin"), newUser("me"), newUser("boss"),
		newUser("mentor"), newUser("report"), newUser("gone")

	org, err := orgs.OrganizationCreate(ctx, admin, "place", "")
	require.NoError(t, err)
	for _, id := range []string{me, boss, mentor, report, gone} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	otherOrg, err := orgs.OrganizationCreate(ctx, admin, "other", "")
	require.NoError(t, err)

	empty := &thunderdome.OrganizationPlace{
		Departments: []thunderdome.OrganizationPlaceGroup{}, Teams: []thunderdome.OrganizationPlaceGroup{},
		Managers: []thunderdome.OrganizationTreeLead{}, Reports: []thunderdome.MemberProfileReport{},
	}
	place, err := orgs.OrganizationPlace(ctx, org.ID, me)
	require.NoError(t, err)
	assert.Equal(t, empty, place)

	department := func(orgID string, name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
			VALUES ($1, $2) RETURNING id`, orgID, name)
	}
	mine, notMine, left := department(org.ID, "mine"), department(org.ID, "not mine"), department(org.ID, "left")
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, mine, me)
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role, disabled_date)
		VALUES ($1, $2, 'MEMBER', NOW())`, left, me)

	newTeam := func(name string, orgID string, departmentID string) string {
		return insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id, department_id)
			VALUES ($1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid) RETURNING id`, name, orgID, departmentID)
	}
	join := func(teamID string) {
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, me)
	}
	orgTeam, deptTeam := newTeam("beta", org.ID, ""), newTeam("alpha", "", mine)
	join(orgTeam)
	join(deptTeam)
	join(newTeam("elsewhere", otherOrg.ID, ""))
	join(newTeam("own", "", ""))
	newTeam("not on", org.ID, "")
	newTeam("also not on", "", notMine)

	roles, err := orgs.OrganizationRoleList(ctx, org.ID)
	require.NoError(t, err)
	role := map[string]string{}
	for _, r := range roles {
		role[r.Name] = r.ID
	}
	for _, id := range []string{me, boss, mentor} {
		require.NoError(t, orgs.OrganizationUserRoleSet(ctx, admin, org.ID, id,
			[]string{role["Manager"], role["Mentor"]}, role["Manager"], false))
	}
	link := func(userID string, leadID string, roleID string) {
		require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{userID}, leadID, roleID, false))
	}
	link(me, boss, role["Manager"])
	// a mentor is neither a manager nor the mentored a direct report
	link(me, mentor, role["Mentor"])
	link(mentor, me, role["Mentor"])
	link(report, me, role["Manager"])
	link(gone, me, role["Manager"])
	exec(`UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE organization_id = $1 AND user_id = $2`,
		org.ID, gone)

	groups := []thunderdome.OrganizationPlaceGroup{
		{ID: deptTeam, Name: "alpha", DepartmentID: mine},
		{ID: orgTeam, Name: "beta"},
	}
	place, err = orgs.OrganizationPlace(ctx, org.ID, me)
	require.NoError(t, err)
	require.Len(t, place.Departments, 1)
	assert.Equal(t, mine, place.Departments[0].ID)
	require.Len(t, place.Teams, 2)
	for i := range place.Teams {
		assert.NotEmpty(t, place.Teams[i].Color)
		place.Teams[i].Color = ""
	}
	assert.Equal(t, groups, place.Teams)
	assert.Equal(t, []thunderdome.OrganizationTreeLead{
		{ID: boss, Name: "boss", RoleName: "Manager", RoleKind: "reporting", IsPrimary: true},
	}, place.Managers)
	assert.Equal(t, []thunderdome.MemberProfileReport{
		{ID: report, Name: "report", RoleName: "Manager", RoleKind: "reporting"},
	}, place.Reports)

	require.NoError(t, orgs.OrganizationStructureSet(ctx, admin, org.ID, thunderdome.OrganizationStructureSettings{}))
	place, err = orgs.OrganizationPlace(ctx, org.ID, me)
	require.NoError(t, err)
	assert.Empty(t, place.Managers)
	assert.Empty(t, place.Reports)
	assert.Len(t, place.Teams, 2)
}
