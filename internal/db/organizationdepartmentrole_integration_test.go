package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDepartmentRoles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type) VALUES ($1, $2, 'REGISTERED') RETURNING id`, name, name+"@x.io")
	}
	admin, lee, ann, out := newUser("admin"), newUser("lee"), newUser("ann"), newUser("out")

	org, err := orgs.OrganizationCreate(ctx, admin, "departments", "")
	require.NoError(t, err)
	for _, id := range []string{lee, ann, out} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	newDepartment := func(name string, members ...string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, $2) RETURNING id`, org.ID, name)
		for _, member := range members {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, id, member)
			require.NoError(t, err)
		}
		return id
	}
	eng, ops := newDepartment("eng", lee, ann), newDepartment("ops", out)

	newRole := func(departmentID, name string) (*thunderdome.OrganizationRole, error) {
		role := &thunderdome.OrganizationRole{
			OrganizationID: org.ID, DepartmentID: departmentID, Name: name, Kind: "reporting",
			CanRequestFeedback: true, CanWriteReviews: true, ReviewAccess: "direct", KeepReviewSettings: departmentID != "",
		}
		return role, orgs.OrganizationRoleCreate(ctx, admin, role)
	}
	chief, err := newRole(eng, "Chapter Lead")
	require.NoError(t, err)
	roleNames := func(filter thunderdome.OrganizationRoleFilter) []string {
		roles, err := orgs.OrganizationRoleList(ctx, org.ID, filter)
		require.NoError(t, err)
		names := []string{}
		for _, r := range roles {
			if r.DepartmentID != "" {
				names = append(names, r.DepartmentName+": "+r.Name)
			}
		}
		return names
	}
	held := func(userID string) map[string]bool {
		roles, err := orgs.OrganizationUserRoleList(ctx, org.ID)
		require.NoError(t, err)
		out := map[string]bool{}
		for _, r := range roles {
			if r.UserID == userID {
				out[r.Name] = r.IsPrimary
			}
		}
		return out
	}
	links := func() int {
		list, err := orgs.OrganizationReportingList(ctx, org.ID, admin, false)
		require.NoError(t, err)
		return len(list)
	}
	orgRole := func(name string) string {
		roles, err := orgs.OrganizationRoleList(ctx, org.ID)
		require.NoError(t, err)
		for _, r := range roles {
			if r.DepartmentID == "" && r.Name == name {
				return r.ID
			}
		}
		t.Fatalf("no role %s", name)
		return ""
	}

	t.Run("keeps names apart and review settings with organization admins", func(t *testing.T) {
		assert.False(t, chief.CanWriteReviews)
		assert.Equal(t, "none", chief.ReviewAccess)
		_, err := newRole(eng, "manager")
		assert.ErrorIs(t, err, thunderdome.ErrDuplicateOrganizationRole)
		_, err = newRole("", "chapter lead")
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationRoleUsedByDepartment)
		_, err = newRole(eng, "Chapter lead")
		assert.ErrorIs(t, err, thunderdome.ErrDuplicateOrganizationRole)
		assert.Equal(t, []string{"eng: Chapter Lead"}, roleNames(thunderdome.OrganizationRoleFilter{UserID: ann}))
		assert.Empty(t, roleNames(thunderdome.OrganizationRoleFilter{UserID: out}))
		assert.Empty(t, roleNames(thunderdome.OrganizationRoleFilter{DepartmentID: ops}))
	})

	t.Run("limits a department to its own roles and people", func(t *testing.T) {
		assert.ErrorIs(t, orgs.DepartmentUserRoleSet(ctx, admin, org.ID, eng, out, []string{chief.ID}),
			thunderdome.ErrOrganizationMemberNotFound)
		assert.ErrorIs(t, orgs.DepartmentUserRoleSet(ctx, admin, org.ID, eng, lee, []string{orgRole("Manager")}),
			thunderdome.ErrOrganizationRoleNotFound)
		assert.ErrorIs(t, orgs.OrganizationUserRoleSet(ctx, admin, org.ID, out, []string{chief.ID}, chief.ID, false),
			thunderdome.ErrOrganizationRoleNotFound)
		assert.ErrorIs(t, orgs.OrganizationRoleDelete(ctx, admin, org.ID, orgRole("CEO"), "", eng),
			thunderdome.ErrOrganizationRoleNotFound)
		assert.ErrorIs(t, orgs.OrganizationRoleDelete(ctx, admin, org.ID, chief.ID, orgRole("CEO"), eng),
			thunderdome.ErrOrganizationRoleNotFound)

		require.NoError(t, orgs.DepartmentUserRoleSet(ctx, admin, org.ID, eng, lee, []string{chief.ID}))
		assert.Equal(t, map[string]bool{"Chapter Lead": true}, held(lee))

		assert.ErrorIs(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{out}, lee, chief.ID, false),
			thunderdome.ErrOrganizationNotInDepartment)
		require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ann}, lee, chief.ID, false, eng))
	})

	t.Run("leaves the primary lead an organization admin set", func(t *testing.T) {
		manager := orgRole("Manager")
		require.NoError(t, orgs.OrganizationUserRoleSet(ctx, admin, org.ID, admin, []string{manager}, manager, false))
		require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ann}, admin, manager, true))
		assert.ErrorIs(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ann}, admin, manager, false, eng),
			thunderdome.ErrOrganizationRoleNotFound)

		list, err := orgs.OrganizationReportingList(ctx, org.ID, admin, false)
		require.NoError(t, err)
		for _, l := range list {
			if l.RoleID == chief.ID {
				assert.ErrorIs(t, orgs.OrganizationReportingSetPrimary(ctx, admin, org.ID, l.ID, eng),
					thunderdome.ErrOrganizationPrimaryOutsideDepartment)
			} else {
				assert.ErrorIs(t, orgs.OrganizationReportingEnd(ctx, admin, org.ID, l.ID, eng),
					thunderdome.ErrOrganizationReportingNotFound)
			}
		}
	})

	t.Run("reads department roles from a file", func(t *testing.T) {
		rows, err := orgcsv.Parse([]byte("Email,Roles,Lead email,Lead role\nout@x.io,Chapter Lead,,\nout@x.io,,lee@x.io,Chapter Lead\n"))
		require.NoError(t, err)
		result, err := orgs.OrganizationReportingImport(ctx, admin, org.ID, rows, true)
		require.NoError(t, err)
		require.Len(t, result.Errors, 2)
		assert.Equal(t, thunderdome.ImportNotInDepartment, result.Errors[0].Code)
		assert.Equal(t, thunderdome.ImportNotInDepartment, result.Errors[1].Code)
	})

	t.Run("ends department roles and links when someone leaves it", func(t *testing.T) {
		assert.Equal(t, 2, links())
		require.NoError(t, orgs.DepartmentRemoveUser(ctx, eng, ann))
		assert.Equal(t, 1, links(), "only the organization role's link stays")
		require.NoError(t, orgs.DepartmentRemoveUser(ctx, eng, lee))
		assert.Empty(t, held(lee))
	})

	t.Run("merges department roles into a new organization role", func(t *testing.T) {
		lead, err := newRole(ops, "Chapter Lead")
		require.NoError(t, err)
		require.NoError(t, orgs.DepartmentUserRoleSet(ctx, admin, org.ID, ops, out, []string{lead.ID}))
		merged := &thunderdome.OrganizationRole{
			OrganizationID: org.ID, Name: "Chapter Lead", Kind: "reporting", CanWriteReviews: true, ReviewAccess: "direct",
		}

		preview, err := orgs.OrganizationRoleMerge(ctx, admin, merged, true)
		require.NoError(t, err)
		assert.Equal(t, []string{"eng", "ops"}, preview.Departments)
		assert.Equal(t, []thunderdome.OrganizationRoleGain{
			{UserName: "out", DepartmentName: "ops", WriteReviews: true, ReviewAccess: "direct"},
		}, preview.Gains)
		assert.Len(t, roleNames(thunderdome.OrganizationRoleFilter{}), 2, "a preview changes nothing")

		_, err = orgs.OrganizationRoleMerge(ctx, admin, merged, false)
		require.NoError(t, err)
		assert.Empty(t, roleNames(thunderdome.OrganizationRoleFilter{}))
		assert.Equal(t, map[string]bool{"Chapter Lead": true}, held(out))
	})

	t.Run("ends links when a department is deleted", func(t *testing.T) {
		role, err := newRole(ops, "Shift Lead")
		require.NoError(t, err)
		require.NoError(t, orgs.DepartmentUserRoleSet(ctx, admin, org.ID, ops, out, []string{role.ID}))
		_, err = d.DB.Exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, ops, ann)
		require.NoError(t, err)
		require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ann}, out, role.ID, false))
		before := links()

		require.NoError(t, orgs.DepartmentDelete(ctx, ops))
		assert.Equal(t, before-1, links())
		assert.NotContains(t, held(out), "Shift Lead")
	})
}
