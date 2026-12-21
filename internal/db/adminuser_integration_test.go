package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAdminUserMemberships(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	userID := insertUser(t, d)

	_, err := svc.ListUserMemberships(ctx, uuid.NewString())
	assert.ErrorIs(t, err, thunderdome.ErrUserNotFound)

	none, err := svc.ListUserMemberships(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.AdminUserMemberships{
		Organizations: []*thunderdome.AdminUserMembership{},
		Departments:   []*thunderdome.AdminUserMembership{},
		Teams:         []*thunderdome.AdminUserMembership{},
		Projects:      []*thunderdome.AdminUserMembership{},
	}, none)

	exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, f.org, userID)
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id) VALUES ($1, $2)`, f.dept, userID)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2)`, f.team, userID)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, f.soloTeam, userID)
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id) VALUES ($1, $2)`, f.teamProject, userID)
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id) VALUES ($1, $2)`, f.soloProject, userID)

	got, err := svc.ListUserMemberships(ctx, userID)
	require.NoError(t, err)

	inOrg := thunderdome.AdminUserMembership{OrganizationID: f.org, OrganizationName: "integration"}
	inDept := inOrg
	inDept.DepartmentID, inDept.DepartmentName = f.dept, "integration"
	member := func(parents thunderdome.AdminUserMembership, id, name, role string) *thunderdome.AdminUserMembership {
		parents.ID, parents.Name, parents.Role = id, name, role
		return &parents
	}
	assert.Equal(t, []*thunderdome.AdminUserMembership{
		member(thunderdome.AdminUserMembership{}, f.org, "integration", "ADMIN"),
	}, got.Organizations)
	assert.Equal(t, []*thunderdome.AdminUserMembership{member(inOrg, f.dept, "integration", "MEMBER")}, got.Departments)
	assert.Equal(t, []*thunderdome.AdminUserMembership{
		member(inDept, f.team, "integration", "MEMBER"),
		member(thunderdome.AdminUserMembership{}, f.soloTeam, "solo", "ADMIN"),
	}, got.Teams)
	inTeam := inDept
	inTeam.TeamID, inTeam.TeamName = f.team, "integration"
	assert.Equal(t, []*thunderdome.AdminUserMembership{
		member(thunderdome.AdminUserMembership{TeamID: f.soloTeam, TeamName: "solo"}, f.soloProject, "solo", "MEMBER"),
		member(inTeam, f.teamProject, "team", "MEMBER"),
	}, got.Projects)

	// disabled memberships are listed, and a disable higher up covers what is below it
	exec(`UPDATE thunderdome.department_user SET disabled_date = NOW() WHERE user_id = $1`, userID)
	got, err = svc.ListUserMemberships(ctx, userID)
	require.NoError(t, err)
	disabled := func(list []*thunderdome.AdminUserMembership) []bool {
		flags := make([]bool, 0, len(list))
		for _, m := range list {
			flags = append(flags, m.Disabled)
		}
		return flags
	}
	assert.Equal(t, []bool{false}, disabled(got.Organizations))
	assert.Equal(t, []bool{true}, disabled(got.Departments))
	assert.Equal(t, []bool{true, false}, disabled(got.Teams))
	assert.Equal(t, []bool{false, true}, disabled(got.Projects))
}

func TestAdminUserSupportTickets(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	owner := insertUser(t, d)
	other := insertUser(t, d)

	_, _, err := svc.ListUserSupportTickets(ctx, uuid.NewString(), 10, 0)
	assert.ErrorIs(t, err, thunderdome.ErrUserNotFound)

	tickets, count, err := svc.ListUserSupportTickets(ctx, owner, 10, 0)
	require.NoError(t, err)
	assert.NotNil(t, tickets)
	assert.Empty(t, tickets)
	assert.Zero(t, count)

	first, err := users.CreateSupportTicket(ctx, owner, "Ada", "ada@example.com", "First problem")
	require.NoError(t, err)
	second, err := users.CreateSupportTicket(ctx, owner, "Ada", "ada@example.com", "Second problem")
	require.NoError(t, err)
	_, err = users.CreateSupportTicket(ctx, other, "Eve", "eve@example.com", "Not theirs")
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.support_ticket SET assigned_to = $2, resolved_at = NOW() WHERE id = $1`,
		first.ID, other)
	require.NoError(t, err)

	tickets, count, err = svc.ListUserSupportTickets(ctx, owner, 1, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	require.Len(t, tickets, 1)
	assert.Equal(t, second.ID, tickets[0].ID)
	assert.Nil(t, tickets[0].AssignedTo)
	assert.Nil(t, tickets[0].ResolvedAt)

	tickets, _, err = svc.ListUserSupportTickets(ctx, owner, 1, 1)
	require.NoError(t, err)
	require.Len(t, tickets, 1)
	assert.Equal(t, first.ID, tickets[0].ID)
	require.NotNil(t, tickets[0].AssignedTo)
	assert.Equal(t, other, *tickets[0].AssignedTo)
	assert.NotEmpty(t, tickets[0].AssignedToName)
	assert.NotNil(t, tickets[0].ResolvedAt)
}

func TestGetUserByIDTellsWhetherMFAIsOn(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	userID := insertUser(t, d)

	got, err := users.GetUserByID(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, got.MFAEnabled)
	assert.False(t, *got.MFAEnabled)

	_, err = d.DB.Exec(`INSERT INTO thunderdome.auth_credential (user_id, email, mfa_enabled)
		VALUES ($1, $2, TRUE)`, userID, userID+"@example.com")
	require.NoError(t, err)

	got, err = users.GetUserByID(ctx, userID)
	require.NoError(t, err)
	assert.True(t, *got.MFAEnabled)
}
