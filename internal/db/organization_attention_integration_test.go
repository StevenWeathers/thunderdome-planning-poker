package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationAttention(t *testing.T) {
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
	admin, onTeam, loose, gone := newUser("admin"), newUser("onTeam"), newUser("loose"), newUser("gone")

	org, err := orgs.OrganizationCreate(ctx, admin, "attention", "")
	require.NoError(t, err)
	for _, id := range []string{onTeam, loose, gone} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	other, err := orgs.OrganizationCreate(ctx, admin, "elsewhere", "")
	require.NoError(t, err)
	exec(`UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE organization_id = $1 AND user_id = $2`,
		org.ID, gone)

	attention := func() *thunderdome.OrganizationAttention {
		t.Helper()
		found, err := orgs.OrganizationAttention(ctx, org.ID)
		require.NoError(t, err)

		return found
	}
	none := []thunderdome.OrganizationAttentionPlace{}
	assert.Equal(t, &thunderdome.OrganizationAttention{
		PendingInvites: none, ExpiredInvites: none, TeamsWithoutAdmin: none, Onboardings: none,
		MembersWithoutTeam: []thunderdome.OrganizationAttentionMember{
			{ID: admin, Name: "admin"}, {ID: loose, Name: "loose"}, {ID: onTeam, Name: "onTeam"},
		},
	}, attention(), "the disabled one isn't counted")

	department := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Eng') RETURNING id`, org.ID)
	newTeam := func(name string, orgID string, departmentID string) string {
		return insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id, department_id)
			VALUES ($1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid) RETURNING id`, name, orgID, departmentID)
	}
	led := newTeam("led", org.ID, "")
	unled := newTeam("unled", "", department)
	newTeam("foreign", other.ID, "")
	join := func(teamID string, userID string, role string) {
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, teamID, userID, role)
	}
	join(led, admin, "ADMIN")
	join(led, onTeam, "MEMBER")
	// an admin who is disabled leaves the team without one
	join(unled, gone, "ADMIN")

	found := attention()
	assert.Equal(t, []thunderdome.OrganizationAttentionMember{{ID: loose, Name: "loose"}}, found.MembersWithoutTeam)
	assert.Equal(t, []thunderdome.OrganizationAttentionPlace{
		{DepartmentID: department, TeamID: unled, Name: "unled", Count: 1},
	}, found.TeamsWithoutAdmin)

	invite := func(table string, column string, id string, email string, expires string) {
		exec(`INSERT INTO thunderdome.`+table+` (`+column+`, email, role, expire_date)
			VALUES ($1, $2, 'MEMBER', NOW() + $3::interval)`, id, email, expires)
	}
	invite("organization_user_invite", "organization_id", org.ID, "a@x.com", "1 day")
	invite("organization_user_invite", "organization_id", org.ID, "b@x.com", "1 day")
	invite("organization_user_invite", "organization_id", org.ID, "c@x.com", "-1 day")
	invite("department_user_invite", "department_id", department, "d@x.com", "1 day")
	invite("team_user_invite", "team_id", unled, "e@x.com", "-1 day")
	invite("organization_user_invite", "organization_id", other.ID, "f@x.com", "1 day")

	found = attention()
	assert.Equal(t, []thunderdome.OrganizationAttentionPlace{
		{Name: "attention", Count: 2},
		{DepartmentID: department, Name: "Eng", Count: 1},
	}, found.PendingInvites)
	assert.Equal(t, []thunderdome.OrganizationAttentionPlace{
		{Name: "attention", Count: 1},
		{DepartmentID: department, TeamID: unled, Name: "unled", Count: 1},
	}, found.ExpiredInvites)

	credential := func(userID string, expires int) {
		exec(`INSERT INTO thunderdome.organization_member_credential
			(organization_id, user_id, kind, name, expiry_date)
			VALUES ($1, $2, 'certification', 'cert ' || gen_random_uuid()::text, CURRENT_DATE + $3::int)`, org.ID, userID, expires)
	}
	credential(onTeam, -1)
	credential(onTeam, thunderdome.CredentialExpiringDays)
	credential(onTeam, thunderdome.CredentialExpiringDays+1)
	credential(gone, -1)
	exec(`UPDATE thunderdome.organization SET profiles_enabled = FALSE WHERE id = $1`, org.ID)
	assert.Zero(t, attention().ExpiringCredentials, "profiles are off")
	exec(`UPDATE thunderdome.organization SET profiles_enabled = TRUE WHERE id = $1`, org.ID)
	assert.Equal(t, 2, attention().ExpiringCredentials, "expired and expiring")

	onboard := func(teamID string, userID string, completed bool) {
		exec(`INSERT INTO thunderdome.onboarding (team_id, user_id, started_by, title, completed_at)
			VALUES ($1, $2, $3, 'start', CASE WHEN $4::boolean THEN NOW() END)`, teamID, userID, admin, completed)
	}
	onboard(led, onTeam, false)
	onboard(led, admin, true)
	onboard(unled, gone, false)
	assert.Equal(t, []thunderdome.OrganizationAttentionPlace{
		{TeamID: led, Name: "led", Count: 1},
	}, attention().Onboardings, "in progress, of those still members")
}
