package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationSetup(t *testing.T) {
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
	admin, member := newUser("admin"), newUser("member")
	org, err := orgs.OrganizationCreate(ctx, admin, "setup", "")
	require.NoError(t, err)

	setup := func() thunderdome.OrganizationSetup {
		t.Helper()
		found, err := orgs.OrganizationSetup(ctx, org.ID)
		require.NoError(t, err)

		return *found
	}
	// the roles every organization starts with aren't ones it added
	want := thunderdome.OrganizationSetup{StructureEnabled: true}
	assert.Equal(t, want, setup())

	department := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Eng') RETURNING id`, org.ID)
	want.Departments = true
	assert.Equal(t, want, setup())

	exec(`INSERT INTO thunderdome.team (name, department_id) VALUES ('web', $1)`, department)
	want.Teams = true
	assert.Equal(t, want, setup())

	exec(`INSERT INTO thunderdome.organization_user_invite (organization_id, email, role)
		VALUES ($1, 'x@example.com', 'MEMBER')`, org.ID)
	want.Invites = true
	assert.Equal(t, want, setup())
	exec(`DELETE FROM thunderdome.organization_user_invite WHERE organization_id = $1`, org.ID)
	want.Invites = false
	assert.Equal(t, want, setup())
	for _, invite := range []struct{ table, column, id string }{
		{"department_user_invite", "department_id", department},
		{"team_user_invite", "team_id", insertID(t, d, `SELECT id FROM thunderdome.team WHERE department_id = $1`, department)},
	} {
		exec(`INSERT INTO thunderdome.`+invite.table+` (`+invite.column+`, email, role) VALUES ($1, 'y@example.com', 'MEMBER')`,
			invite.id)
		want.Invites = true
		assert.Equal(t, want, setup(), invite.table)
		exec(`DELETE FROM thunderdome.` + invite.table)
		want.Invites = false
	}
	_, err = orgs.OrganizationAddUser(ctx, org.ID, member, "MEMBER")
	require.NoError(t, err)
	want.Invites = true
	assert.Equal(t, want, setup(), "someone has joined")

	sso := func(enabled bool) {
		exec(`INSERT INTO thunderdome.org_sso_config (organization_id, issuer_url, client_id, client_secret,
				secret_version, version, tested_version, enabled)
			VALUES ($1, 'https://idp.example.test', 'c', 'x', 1, 1, 1, $2)
			ON CONFLICT (organization_id) DO UPDATE SET enabled = $2`, org.ID, enabled)
	}
	sso(false)
	assert.Equal(t, want, setup(), "set up but not switched on")
	sso(true)
	want.SSO = true
	assert.Equal(t, want, setup())

	exec(`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id)
		SELECT organization_id, $2, id FROM thunderdome.organization_role WHERE organization_id = $1 LIMIT 1`,
		org.ID, member)
	want.Roles = true
	assert.Equal(t, want, setup(), "a member has a role")
	exec(`DELETE FROM thunderdome.organization_user_role WHERE organization_id = $1`, org.ID)
	exec(`INSERT INTO thunderdome.organization_role (organization_id, name) VALUES ($1, 'Gardener')`, org.ID)
	assert.Equal(t, want, setup(), "a role of their own")

	require.NoError(t, orgs.OrganizationSetupDismiss(ctx, org.ID))
	want.Dismissed = true
	assert.Equal(t, want, setup())

	exec(`UPDATE thunderdome.organization SET structure_enabled = FALSE WHERE id = $1`, org.ID)
	assert.False(t, setup().StructureEnabled)
}
