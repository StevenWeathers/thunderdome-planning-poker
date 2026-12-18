package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
)

// the version before the membership foreign keys were restored
const beforeMembershipKeys = 20261218034539

type membershipFixture struct {
	org, dept, orgTeam, deptTeam, soloTeam, leaver, stayer string
}

// newMembershipFixture has two users who belong to an organization, its department and three teams
func newMembershipFixture(t *testing.T, d *db.Service) membershipFixture {
	t.Helper()
	f := membershipFixture{leaver: insertUser(t, d), stayer: insertUser(t, d)}
	f.org = insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	f.dept = insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'integration') RETURNING id`, f.org)
	f.orgTeam = insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('org', $1) RETURNING id`, f.org)
	f.deptTeam = insertID(t, d, `INSERT INTO thunderdome.team (name, department_id) VALUES ('dept', $1) RETURNING id`, f.dept)
	f.soloTeam = insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('solo') RETURNING id`)

	for _, userID := range []string{f.leaver, f.stayer} {
		execSQL(t, d, `INSERT INTO thunderdome.organization_user (organization_id, user_id) VALUES ($1, $2)`, f.org, userID)
		execSQL(t, d, `INSERT INTO thunderdome.department_user (department_id, user_id) VALUES ($1, $2)`, f.dept, userID)
		for _, teamID := range []string{f.orgTeam, f.deptTeam, f.soloTeam} {
			execSQL(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2)`, teamID, userID)
		}
	}

	return f
}

func execSQL(t *testing.T, d *db.Service, query string, args ...any) {
	t.Helper()
	_, err := d.DB.Exec(query, args...)
	require.NoError(t, err)
}

func countRows(t *testing.T, d *db.Service, query string, args ...any) int {
	t.Helper()
	var count int
	require.NoError(t, d.DB.QueryRow(query, args...).Scan(&count))
	return count
}

// memberships counts the organization, department and team memberships there are
func memberships(t *testing.T, d *db.Service) [3]int {
	t.Helper()
	return [3]int{
		countRows(t, d, `SELECT COUNT(*) FROM thunderdome.organization_user`),
		countRows(t, d, `SELECT COUNT(*) FROM thunderdome.department_user`),
		countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team_user`),
	}
}

func TestDeletingRemovesMemberships(t *testing.T) {
	tests := []struct {
		name   string
		delete func(ctx context.Context, d *db.Service, f membershipFixture) error
		// organization, department and team memberships left of the 2, 2 and 6
		left [3]int
	}{
		{"account", func(ctx context.Context, d *db.Service, f membershipFixture) error {
			return (&user.Service{DB: d.DB, Logger: d.Logger}).DeleteUser(ctx, f.leaver)
		}, [3]int{1, 1, 3}},
		{"team", func(ctx context.Context, d *db.Service, f membershipFixture) error {
			return (&team.Service{DB: d.DB, Logger: d.Logger}).TeamDelete(ctx, f.soloTeam)
		}, [3]int{2, 2, 4}},
		{"department", func(ctx context.Context, d *db.Service, f membershipFixture) error {
			return (&team.OrganizationService{DB: d.DB, Logger: d.Logger}).DepartmentDelete(ctx, f.dept)
		}, [3]int{2, 0, 4}},
		{"organization", func(ctx context.Context, d *db.Service, f membershipFixture) error {
			return (&team.OrganizationService{DB: d.DB, Logger: d.Logger}).OrganizationDelete(ctx, f.org)
		}, [3]int{0, 0, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := testDB(t)
			f := newMembershipFixture(t, d)
			// details that hang off a membership
			execSQL(t, d, `INSERT INTO thunderdome.team_agreement (team_id) VALUES ($1)`, f.soloTeam)
			execSQL(t, d, `INSERT INTO thunderdome.team_agreement_member (team_id, user_id) VALUES ($1, $2)`, f.soloTeam, f.leaver)
			require.Equal(t, [3]int{2, 2, 6}, memberships(t, d))

			require.NoError(t, tt.delete(context.Background(), d, f))

			assert.Equal(t, tt.left, memberships(t, d))
			assert.Equal(t, 0, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team_agreement_member m
				WHERE NOT EXISTS (SELECT 1 FROM thunderdome.team_user tu WHERE tu.team_id = m.team_id AND tu.user_id = m.user_id)`))
		})
	}
}

func TestMembershipKeysMigrationRemovesOrphans(t *testing.T) {
	d := testDB(t)
	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeMembershipKeys))

	// an account, a team, a department and an organization deleted without the keys
	f := newMembershipFixture(t, d)
	gone := newMembershipFixture(t, d)
	execSQL(t, d, `DELETE FROM thunderdome.users WHERE id = $1`, f.leaver)
	execSQL(t, d, `DELETE FROM thunderdome.team WHERE id = $1`, f.soloTeam)
	execSQL(t, d, `DELETE FROM thunderdome.organization WHERE id = $1`, gone.org)
	emptyDept := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'deleted') RETURNING id`, f.org)
	execSQL(t, d, `INSERT INTO thunderdome.department_user (department_id, user_id) VALUES ($1, $2)`, emptyDept, f.stayer)
	execSQL(t, d, `DELETE FROM thunderdome.organization_department WHERE id = $1`, emptyDept)
	require.Equal(t, 1, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.organization_department WHERE id = $1`, gone.dept),
		"the department outlived its organization")

	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	// only the stayer's and the second fixture's surviving memberships are left
	assert.Equal(t, 1, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.organization_user`))
	assert.Equal(t, 1, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.department_user`))
	assert.Equal(t, 2, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team_user WHERE user_id = $1 AND team_id IN ($2, $3)`,
		f.stayer, f.orgTeam, f.deptTeam))
	assert.Equal(t, 0, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team_user WHERE user_id = $1`, f.leaver))
	assert.Equal(t, 0, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.organization_department WHERE id = $1`, gone.dept))

	// the department's team stays with its members, no longer in a department
	assert.Equal(t, 1, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team WHERE id = $1 AND department_id IS NULL`, gone.deptTeam))
	assert.Equal(t, 2, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team_user WHERE team_id = $1`, gone.deptTeam))
	assert.Equal(t, 1, countRows(t, d, `SELECT COUNT(*) FROM thunderdome.team WHERE id = $1 AND department_id = $2`, f.deptTeam, f.dept))

	assert.Equal(t, 7, countRows(t, d, `SELECT COUNT(*) FROM pg_constraint WHERE contype = 'f' AND confdeltype = 'c' AND conname IN (
		'organization_department_organization_id_fkey', 'organization_user_organization_id_fkey', 'organization_user_user_id_fkey',
		'department_user_department_id_fkey', 'department_user_user_id_fkey', 'team_user_team_id_fkey', 'team_user_user_id_fkey')`))
}
