package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationTree(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	directory := &team.Service{DB: d.DB, Logger: d.Logger}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}
	// boss leads ann and bob, ann leads cat, bob is also cat's second lead, dee has no link
	admin, boss, ann, bob, cat, dee := newUser("admin"), newUser("boss"), newUser("ann"), newUser("bob"), newUser("cat"), newUser("dee")

	org, err := orgs.OrganizationCreate(ctx, admin, "tree", "")
	require.NoError(t, err)
	for _, id := range []string{boss, ann, bob, cat, dee} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	roles, err := orgs.OrganizationRoleList(ctx, org.ID)
	require.NoError(t, err)
	manager := ""
	for _, r := range roles {
		if r.Name == "Manager" {
			manager = r.ID
		}
	}
	for _, id := range []string{boss, ann, bob} {
		require.NoError(t, orgs.OrganizationUserRoleSet(ctx, "", org.ID, id, []string{manager}, manager, false))
	}
	add := func(leadID string, userIDs ...string) {
		require.NoError(t, orgs.OrganizationReportingAdd(ctx, "", org.ID, userIDs, leadID, manager, false))
	}
	add(boss, ann, bob)
	add(ann, cat)
	add(bob, cat)

	everyone := thunderdome.DirectoryScope{OrganizationID: org.ID}
	names := func(scope thunderdome.DirectoryScope, viewer string, parent string) []string {
		branch, err := directory.OrganizationTreeBranch(ctx, scope, viewer, false, parent, 0)
		require.NoError(t, err)
		out := []string{}
		for _, n := range branch.Nodes {
			name := n.Name
			if n.Secondary {
				name += " (secondary)"
			}
			out = append(out, name)
		}
		return out
	}

	t.Run("loads one branch at a time", func(t *testing.T) {
		assert.Equal(t, []string{"boss"}, names(everyone, dee, ""))
		assert.Equal(t, []string{"ann", "bob"}, names(everyone, dee, boss))
		assert.Equal(t, []string{"cat"}, names(everyone, dee, ann))
		assert.Equal(t, []string{"cat (secondary)"}, names(everyone, dee, bob))
		assert.Equal(t, []string{"admin", "dee"}, names(everyone, dee, thunderdome.OrganizationTreeUnassigned))

		branch, err := directory.OrganizationTreeBranch(ctx, everyone, dee, false, ann, 0)
		require.NoError(t, err)
		assert.Equal(t, []string{}, branch.Nodes[0].Roles)
		assert.Len(t, branch.Nodes[0].Leads, 2)
		past, err := directory.OrganizationTreeBranch(ctx, everyone, dee, false, boss, 5)
		require.NoError(t, err)
		assert.Empty(t, past.Nodes)
		assert.Equal(t, 2, past.Total)
	})

	t.Run("finds the way to a person", func(t *testing.T) {
		path, err := directory.OrganizationTreePath(ctx, everyone, dee, false, cat)
		require.NoError(t, err)
		assert.Equal(t, []string{boss, ann, cat}, path)
	})

	dept := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'd') RETURNING id`, org.ID)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, dept, cat)
	require.NoError(t, err)
	crew := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('crew', $1) RETURNING id`, org.ID)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, crew, bob)
	require.NoError(t, err)

	t.Run("shows a department or team its people and the line above", func(t *testing.T) {
		department := thunderdome.DirectoryScope{OrganizationID: org.ID, DepartmentID: dept}
		assert.Equal(t, []string{"boss"}, names(department, admin, ""))
		assert.Equal(t, []string{"ann"}, names(department, admin, boss))
		assert.Empty(t, names(department, admin, thunderdome.OrganizationTreeUnassigned))

		crewScope := thunderdome.DirectoryScope{OrganizationID: org.ID, TeamID: crew}
		assert.Equal(t, []string{"bob"}, names(crewScope, admin, boss))
	})

	t.Run("limits members to their own leads and reports when set", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationStructureSet(ctx, admin, org.ID,
			thunderdome.OrganizationStructureSettings{Enabled: true, TreeAdminsOnly: true}))

		assert.Equal(t, []string{"ann"}, names(everyone, ann, boss))
		assert.Equal(t, []string{"cat"}, names(everyone, ann, ann))
		assert.Empty(t, names(everyone, dee, ""))
		assert.Equal(t, []string{"ann", "bob"}, names(everyone, admin, boss))

		links, err := orgs.OrganizationReportingList(ctx, org.ID, dee, false)
		require.NoError(t, err)
		assert.Empty(t, links)
		links, err = orgs.OrganizationReportingList(ctx, org.ID, ann, false)
		require.NoError(t, err)
		assert.Len(t, links, 2, "only the lines between ann and their lead and report")

		// dee looks after cat's department without being in cat's line
		_, err = d.DB.Exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, dept, dee)
		require.NoError(t, err)
		assert.Equal(t, []string{"ann"}, names(everyone, dee, boss), "their department's line above")
		assert.Equal(t, []string{"cat"}, names(everyone, dee, ann))
	})
}
