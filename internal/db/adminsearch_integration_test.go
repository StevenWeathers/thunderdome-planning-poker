package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAdminUserFilters(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	// only the users added here are listed
	_, err := d.DB.Exec(`DELETE FROM thunderdome.users`)
	require.NoError(t, err)

	add := func(name, email, userType string, verified, disabled bool, idleDays int) {
		insertID(t, d, `INSERT INTO thunderdome.users
			(name, email, type, verified, disabled, last_active, created_date)
			VALUES ($1, NULLIF($2, ''), $3, $4, $5, NOW() - make_interval(days => $6), clock_timestamp())
			RETURNING id`, name, email, userType, verified, disabled, idleDays)
	}
	add("Ada Lovelace", "ada@example.com", "ADMIN", true, false, 0)
	add("Grace Hopper", "grace@navy.test", "REGISTERED", false, false, 45)
	add("Alan Turing", "alan@example.com", "REGISTERED", true, true, 100)
	add("Edsger 100%_sure", "edsger@example.com", "REGISTERED", false, true, 200)
	add("Old Timer", "old@example.com", "REGISTERED", true, false, 400)
	add("Guest Ada", "", "GUEST", false, false, 400)

	yes, no := true, false
	tests := []struct {
		name   string
		filter thunderdome.AdminUserFilter
		want   []string
	}{
		{"no filter leaves out guests", thunderdome.AdminUserFilter{},
			[]string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Edsger 100%_sure", "Old Timer"}},
		{"name without regard to case", thunderdome.AdminUserFilter{Search: "LOVE"}, []string{"Ada Lovelace"}},
		{"email", thunderdome.AdminUserFilter{Search: "navy.test"}, []string{"Grace Hopper"}},
		{"percent is literal", thunderdome.AdminUserFilter{Search: "0%_"}, []string{"Edsger 100%_sure"}},
		{"wildcards match nothing by themselves", thunderdome.AdminUserFilter{Search: "%%%"}, []string{}},
		{"underscore is literal", thunderdome.AdminUserFilter{Search: "a_a"}, []string{}},
		{"disabled", thunderdome.AdminUserFilter{Disabled: &yes}, []string{"Alan Turing", "Edsger 100%_sure"}},
		{"enabled", thunderdome.AdminUserFilter{Disabled: &no},
			[]string{"Ada Lovelace", "Grace Hopper", "Old Timer"}},
		{"unverified", thunderdome.AdminUserFilter{Unverified: &yes}, []string{"Grace Hopper", "Edsger 100%_sure"}},
		{"verified", thunderdome.AdminUserFilter{Unverified: &no},
			[]string{"Ada Lovelace", "Alan Turing", "Old Timer"}},
		{"inactive 30 days", thunderdome.AdminUserFilter{InactiveDays: 30},
			[]string{"Grace Hopper", "Alan Turing", "Edsger 100%_sure", "Old Timer"}},
		{"inactive 90 days", thunderdome.AdminUserFilter{InactiveDays: 90},
			[]string{"Alan Turing", "Edsger 100%_sure", "Old Timer"}},
		{"inactive 180 days", thunderdome.AdminUserFilter{InactiveDays: 180},
			[]string{"Edsger 100%_sure", "Old Timer"}},
		{"inactive 365 days", thunderdome.AdminUserFilter{InactiveDays: 365}, []string{"Old Timer"}},
		{"every filter together", thunderdome.AdminUserFilter{
			Search: "example.com", Disabled: &yes, Unverified: &yes, InactiveDays: 180},
			[]string{"Edsger 100%_sure"}},
		{"search and disabled", thunderdome.AdminUserFilter{Search: "ada", Disabled: &yes}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, count, err := users.GetRegisteredUsers(ctx, tt.filter, 20, 0)
			require.NoError(t, err)
			names := make([]string, 0)
			for _, u := range got {
				names = append(names, u.Name)
			}
			assert.Equal(t, tt.want, names)
			assert.Equal(t, len(tt.want), count)
		})
	}

	t.Run("the count is of everything that matches, on any page", func(t *testing.T) {
		got, count, err := users.GetRegisteredUsers(ctx, thunderdome.AdminUserFilter{Search: "example.com"}, 2, 2)
		require.NoError(t, err)
		assert.Len(t, got, 2)
		assert.Equal(t, 4, count)

		got, count, err = users.GetRegisteredUsers(ctx, thunderdome.AdminUserFilter{Search: "example.com"}, 2, 10)
		require.NoError(t, err)
		assert.Empty(t, got)
		assert.Equal(t, 4, count)
	})
}

func TestAdminOrganizationSearch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	for _, name := range []string{"Acme", "acme labs", "Globex", "100% Cotton"} {
		insertID(t, d, `INSERT INTO thunderdome.organization (name, created_date) VALUES ($1, clock_timestamp())
			RETURNING id`, name)
	}

	tests := []struct {
		name, search  string
		limit, offset int
		want          []string
		count         int
	}{
		{"all", "", 20, 0, []string{"Acme", "acme labs", "Globex", "100% Cotton"}, 4},
		{"without regard to case", "ACME", 20, 0, []string{"Acme", "acme labs"}, 2},
		{"second page", "acme", 1, 1, []string{"acme labs"}, 2},
		{"percent is literal", "0% ", 20, 0, []string{"100% Cotton"}, 1},
		{"underscore is literal", "A_me", 20, 0, []string{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, count, err := orgs.OrganizationList(ctx, tt.search, tt.limit, tt.offset)
			require.NoError(t, err)
			names := make([]string, 0)
			for _, o := range got {
				names = append(names, o.Name)
			}
			assert.Equal(t, tt.want, names)
			assert.Equal(t, tt.count, count)
		})
	}
}

func TestAdminTeamSearch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Acme') RETURNING id`)
	deptID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Research') RETURNING id`, orgID)
	insertID(t, d, `INSERT INTO thunderdome.team (name, created_date) VALUES ('Rockets', clock_timestamp())
		RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id, created_date)
		VALUES ('Rocket Fuel', $1, clock_timestamp()) RETURNING id`, orgID)
	insertID(t, d, `INSERT INTO thunderdome.team (name, department_id, created_date)
		VALUES ('rocket science', $1, clock_timestamp()) RETURNING id`, deptID)
	insertID(t, d, `INSERT INTO thunderdome.team (name, department_id, created_date)
		VALUES ('Anvils_2', $1, clock_timestamp()) RETURNING id`, deptID)

	type row struct{ name, org, dept, orgID, deptID string }
	rockets := row{name: "Rockets"}
	fuel := row{name: "Rocket Fuel", org: "Acme", orgID: orgID}
	science := row{"rocket science", "Acme", "Research", orgID, deptID}
	anvils := row{"Anvils_2", "Acme", "Research", orgID, deptID}

	tests := []struct {
		name          string
		search        string
		allScopes     bool
		limit, offset int
		want          []row
		count         int
	}{
		{"only teams outside organizations by default", "", false, 20, 0, []row{rockets}, 1},
		{"search keeps to them by default", "rocket", false, 20, 0, []row{rockets}, 1},
		{"every scope, with parent names", "", true, 20, 0, []row{rockets, fuel, science, anvils}, 4},
		{"search of every scope without regard to case", "ROCKET", true, 20, 0, []row{rockets, fuel, science}, 3},
		{"second page", "rocket", true, 1, 1, []row{fuel}, 3},
		{"underscore is literal", "s_2", true, 20, 0, []row{anvils}, 1},
		{"wildcards match nothing by themselves", "%%%", true, 20, 0, []row{}, 0},
		{"parent names aren't searched", "Acme", true, 20, 0, []row{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, count, err := teams.TeamList(ctx, tt.search, tt.allScopes, tt.limit, tt.offset)
			require.NoError(t, err)
			rows := make([]row, 0)
			for _, g := range got {
				rows = append(rows, row{g.Name, g.OrganizationName, g.DepartmentName, g.OrganizationID, g.DepartmentID})
			}
			assert.Equal(t, tt.want, rows)
			assert.Equal(t, tt.count, count)
		})
	}
}
