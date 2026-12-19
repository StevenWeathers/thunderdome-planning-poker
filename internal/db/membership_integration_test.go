package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var membershipTables = []string{"organization_user", "department_user", "team_user"}

// those with an active_ view
var viewedTables = append([]string{"project_user"}, membershipTables...)

func TestDisabledMembershipGrantsNothing(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}

	userID := insertUser(t, d)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	departmentID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'integration') RETURNING id`, orgID)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, department_id) VALUES ('integration', $1) RETURNING id`,
		departmentID)
	for _, statement := range []struct{ table, column, id string }{
		{"organization_user", "organization_id", orgID},
		{"department_user", "department_id", departmentID},
		{"team_user", "team_id", teamID},
	} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.`+statement.table+` (`+statement.column+`, user_id, role)
			VALUES ($1, $2, 'ADMIN')`, statement.id, userID)
		require.NoError(t, err)
	}

	setDisabled := func(t *testing.T, table string, disabled bool) {
		t.Helper()
		_, err := d.DB.Exec(`UPDATE thunderdome.`+table+`
			SET disabled_date = CASE WHEN $2 THEN NOW() END WHERE user_id = $1`, userID, disabled)
		require.NoError(t, err)
	}
	roles := func(t *testing.T) (string, string, string) {
		t.Helper()
		info, err := teams.TeamUserRolesByUserID(ctx, userID, teamID)
		require.NoError(t, err)
		value := func(role *string) string {
			if role == nil {
				return ""
			}
			return *role
		}
		return value(info.OrganizationRole), value(info.DepartmentRole), value(info.TeamRole)
	}
	teamAdmin := func(t *testing.T) bool {
		t.Helper()
		var admin bool
		require.NoError(t, d.DB.QueryRow(`SELECT `+db.TeamAdminCondition("$1", "$2"), teamID, userID).Scan(&admin))
		return admin
	}

	t.Run("organization", func(t *testing.T) {
		setDisabled(t, "organization_user", true)
		defer setDisabled(t, "organization_user", false)

		orgRole, departmentRole, teamRole := roles(t)
		assert.Equal(t, []string{"", "", ""}, []string{orgRole, departmentRole, teamRole}, "covers what is below")
		_, err := orgs.OrganizationUserRole(ctx, userID, orgID)
		assert.Error(t, err)
		assert.Empty(t, orgs.OrganizationListByUser(ctx, userID, 10, 0))
		assert.Len(t, orgs.OrganizationUserList(ctx, orgID, 10, 0), 1, "still listed to those who manage members")
	})

	t.Run("department", func(t *testing.T) {
		setDisabled(t, "department_user", true)
		defer setDisabled(t, "department_user", false)

		orgRole, departmentRole, err := orgs.DepartmentUserRole(ctx, userID, orgID, departmentID)
		require.NoError(t, err)
		assert.Equal(t, []string{"ADMIN", ""}, []string{orgRole, departmentRole})
		assert.Len(t, orgs.DepartmentUserList(ctx, departmentID, 10, 0), 1)
	})

	t.Run("team", func(t *testing.T) {
		setDisabled(t, "team_user", true)
		defer setDisabled(t, "team_user", false)

		_, err := teams.TeamUserRoleByUserID(ctx, userID, teamID)
		assert.Error(t, err)
		assert.Empty(t, teams.TeamListByUser(ctx, userID, 10, 0))
		invited, err := teams.TeamActiveUserList(ctx, teamID, 10)
		require.NoError(t, err)
		assert.Empty(t, invited, "no email for those disabled")
		members, count, err := teams.TeamUserList(ctx, teamID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, members, 1)
		assert.Equal(t, 1, count)
	})

	t.Run("a feature hidden where they are disabled stays hidden", func(t *testing.T) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, $2)`,
			teamID, thunderdome.ScopeFeatureGoals)
		require.NoError(t, err)
		setDisabled(t, "team_user", true)
		defer setDisabled(t, "team_user", false)

		var has bool
		require.NoError(t, d.DB.QueryRow(`SELECT `+db.MemberHasFeature(thunderdome.ScopeFeatureGoals, "$1::uuid", "$2::uuid"),
			userID, orgID).Scan(&has))
		assert.False(t, has)
	})

	t.Run("every level", func(t *testing.T) {
		assert.True(t, teamAdmin(t))
		for _, table := range membershipTables {
			setDisabled(t, table, true)
		}

		assert.False(t, teamAdmin(t))

		setDisabled(t, "team_user", false)
		assert.False(t, teamAdmin(t), "still disabled above")
		for _, table := range []string{"organization_user", "department_user"} {
			setDisabled(t, table, false)
		}
		assert.True(t, teamAdmin(t), "enabling restores what the membership gave")
	})
}

func TestActiveMembershipViews(t *testing.T) {
	d := testDB(t)

	// a column added to a membership table is added to its view too
	for _, table := range viewedTables {
		var missing string
		require.NoError(t, d.DB.QueryRow(`SELECT COALESCE(string_agg(t.column_name, ', '), '')
			FROM information_schema.columns t
			WHERE t.table_schema = 'thunderdome' AND t.table_name = $1 AND t.column_name <> 'disabled_date'
				AND NOT EXISTS (SELECT 1 FROM information_schema.columns v WHERE v.table_schema = t.table_schema
					AND v.table_name = 'active_' || t.table_name AND v.column_name = t.column_name)`, table).Scan(&missing))
		assert.Empty(t, missing, "columns of %s missing from active_%s", table, table)
	}
}

// database functions and views must use the active_ views too, as the queries in the Go source do
func TestDatabaseReadsMembershipThroughActiveViews(t *testing.T) {
	d := testDB(t)

	allowed := map[string]string{
		"active_organization_user": "the shared definition",
		"active_department_user":   "the shared definition",
		"active_team_user":         "the shared definition",
		"active_project_user":      "the shared definition",
		"reporting_link_state":     "says which end of a link is disabled",
		"organization_create":      "adds the first member",
		"team_create":              "adds the first member",
		"organization_user_remove": "removes memberships, disabled ones included",
		"department_user_remove":   "removes memberships, disabled ones included",
		"department_user_add":      "not called by the application",
	}

	rows, err := d.DB.Query(`WITH definitions AS (
			SELECT p.proname::text AS name,
				p.prosrc || COALESCE(pg_get_function_sqlbody(p.oid), '') AS source FROM pg_proc p
			JOIN pg_namespace n ON n.oid = p.pronamespace WHERE n.nspname IN ('thunderdome', 'public')
			UNION ALL SELECT viewname::text, definition FROM pg_views WHERE schemaname IN ('thunderdome', 'public')
			UNION ALL SELECT matviewname::text, definition FROM pg_matviews
		)
		SELECT name FROM definitions WHERE source ~* '\y(organization|department|team|project)_user\y'`)
	require.NoError(t, err)
	defer rows.Close()

	found := make([]string, 0)
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		found = append(found, name)
	}
	require.NoError(t, rows.Err())

	for _, name := range found {
		assert.Contains(t, allowed, name,
			"%s reads a membership table directly: use the active_ view, or list the reason", name)
	}
	for name := range allowed {
		assert.Contains(t, found, name, "%s no longer reads a membership table, remove it from the list", name)
	}
}
