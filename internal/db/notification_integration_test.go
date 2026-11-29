package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestInviteNotifications(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &notification.Service{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	newUser := func(email string, userType string) string {
		return insert(`INSERT INTO thunderdome.users (name, email, type) VALUES ('invitee', $1, $2) RETURNING id`,
			email, userType)
	}
	userID := newUser("invitee@example.com", "REGISTERED")
	otherID := newUser("other@example.com", "REGISTERED")

	list := func(id string, includeInvites bool, includeProjects bool) []*thunderdome.Notification {
		result, err := svc.GetUserNotifications(ctx, id, includeInvites, includeProjects)
		require.NoError(t, err)

		return result
	}
	byType := func() map[string]*thunderdome.Notification {
		types := make(map[string]*thunderdome.Notification)
		for _, n := range list(userID, true, true) {
			types[n.Type] = n
		}

		return types
	}

	var teamInvite, projectInvite string

	t.Run("inviting a registered user notifies them", func(t *testing.T) {
		var err error
		// invites are matched regardless of the case of the address
		_, err = orgs.OrganizationInviteUser(ctx, f.org, "Invitee@Example.com", "MEMBER")
		require.NoError(t, err)
		_, err = orgs.DepartmentInviteUser(ctx, f.dept, "invitee@example.com", "MEMBER")
		require.NoError(t, err)
		teamInvite, err = teams.TeamInviteUser(ctx, f.team, "invitee@example.com", "ADMIN")
		require.NoError(t, err)
		projectInvite, err = projects.ProjectInviteUser(ctx, f.orgProject, "invitee@example.com", "MEMBER")
		require.NoError(t, err)

		require.Len(t, list(userID, true, true), 4)
		invited := byType()[thunderdome.NotificationTypeTeamInvite]
		require.NotNil(t, invited)
		require.NotNil(t, invited.ReferenceID)
		assert.Equal(t, teamInvite, *invited.ReferenceID)
		assert.Equal(t, map[string]string{"name": "integration", "role": "ADMIN"}, invited.Data)
		assert.False(t, invited.Read)
		assert.WithinDuration(t, invited.CreatedDate.Add(24*time.Hour), invited.ExpireDate, time.Minute,
			"expires with the invite")

		assert.Empty(t, list(otherID, true, true))
	})

	t.Run("people without an account are not notified", func(t *testing.T) {
		_, err := teams.TeamInviteUser(ctx, f.team, "later@example.com", "MEMBER")
		require.NoError(t, err)
		guestID := newUser("guest@example.com", "GUEST")
		_, err = teams.TeamInviteUser(ctx, f.team, "guest@example.com", "MEMBER")
		require.NoError(t, err)

		assert.Empty(t, list(newUser("later@example.com", "REGISTERED"), true, true))
		assert.Empty(t, list(guestID, true, true))
	})

	t.Run("projects and invites can be left out", func(t *testing.T) {
		assert.Len(t, list(userID, true, false), 3)
		assert.Empty(t, list(userID, false, true))
	})

	var dismissedID string

	t.Run("only the owner can mark read or unread, or dismiss", func(t *testing.T) {
		id := byType()[thunderdome.NotificationTypeProjectInvite].ID

		require.NoError(t, svc.MarkNotificationsRead(ctx, otherID, []string{id}))
		require.NoError(t, svc.DismissNotifications(ctx, otherID, []string{id}))
		require.NotNil(t, byType()[thunderdome.NotificationTypeProjectInvite])
		assert.False(t, byType()[thunderdome.NotificationTypeProjectInvite].Read)

		require.NoError(t, svc.MarkNotificationsRead(ctx, userID, []string{id}))
		assert.True(t, byType()[thunderdome.NotificationTypeProjectInvite].Read)

		require.NoError(t, svc.MarkNotificationsUnread(ctx, otherID, []string{id}))
		assert.True(t, byType()[thunderdome.NotificationTypeProjectInvite].Read)
		require.NoError(t, svc.MarkNotificationsUnread(ctx, userID, []string{id}))
		assert.False(t, byType()[thunderdome.NotificationTypeProjectInvite].Read)

		require.NoError(t, svc.DismissNotifications(ctx, userID, []string{id}))
		dismissedID = id
		assert.Nil(t, byType()[thunderdome.NotificationTypeProjectInvite])
	})

	t.Run("resending replaces a dismissed notification with a new unread one", func(t *testing.T) {
		renewed, err := projects.ProjectRenewUserInvite(ctx, f.orgProject, projectInvite)
		require.NoError(t, err)
		assert.Equal(t, "org", renewed.ProjectName)

		again := byType()[thunderdome.NotificationTypeProjectInvite]
		require.NotNil(t, again)
		assert.False(t, again.Read)
		assert.NotEqual(t, dismissedID, again.ID)
		assert.WithinDuration(t, renewed.ExpireDate, again.ExpireDate, time.Second)
	})

	t.Run("invites that are gone or expired are not listed", func(t *testing.T) {
		require.NoError(t, teams.TeamDeleteUserInvite(ctx, f.team, teamInvite))
		assert.Nil(t, byType()[thunderdome.NotificationTypeTeamInvite])

		// deleting what an invite is for takes the invite with it
		exec(`DELETE FROM thunderdome.project WHERE id = $1`, f.orgProject)
		assert.Nil(t, byType()[thunderdome.NotificationTypeProjectInvite])

		assert.Len(t, list(userID, true, true), 2)
	})

	t.Run("expired notifications are not listed and are deleted on the next insert", func(t *testing.T) {
		exec(`UPDATE thunderdome.notification SET expire_date = NOW() - INTERVAL '1 hour' WHERE type = $1`,
			thunderdome.NotificationTypeOrganizationInvite)
		assert.Len(t, list(userID, true, true), 1)

		insert(`INSERT INTO thunderdome.notification (user_id, type) VALUES ($1, 'SOMETHING_ELSE') RETURNING id`,
			otherID)
		var expired int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.notification WHERE expire_date < NOW()`).Scan(&expired))
		assert.Zero(t, expired)
		exec(`DELETE FROM thunderdome.notification WHERE type = 'SOMETHING_ELSE'`)
	})

	t.Run("other types last 30 days unless they say otherwise", func(t *testing.T) {
		var days float64
		require.NoError(t, d.DB.QueryRow(`INSERT INTO thunderdome.notification (user_id, type)
			VALUES ($1, 'SOMETHING_ELSE') RETURNING EXTRACT(DAY FROM expire_date - created_date)`, otherID).Scan(&days))
		assert.Equal(t, float64(30), days)
		exec(`DELETE FROM thunderdome.notification WHERE type = 'SOMETHING_ELSE'`)
	})

	t.Run("types without a reference are listed", func(t *testing.T) {
		thirdID := newUser("third@example.com", "REGISTERED")
		for range 2 {
			insert(`INSERT INTO thunderdome.notification (user_id, type) VALUES ($1, 'SOMETHING_ELSE') RETURNING id`,
				thirdID)
		}

		result := list(thirdID, false, false)
		require.Len(t, result, 2)
		assert.Nil(t, result[0].ReferenceID)
	})

	t.Run("being added to an organization or department team", func(t *testing.T) {
		memberID := newUser("member@example.com", "REGISTERED")
		join := func(teamID string) {
			_, err := teams.TeamAddUser(ctx, teamID, memberID, "MEMBER")
			require.NoError(t, err)
			require.NoError(t, svc.NotifyAddedToTeam(ctx, teamID, memberID))
		}
		orgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('org team', $1) RETURNING id`,
			f.org)

		join(f.soloTeam)
		assert.Empty(t, list(memberID, false, false), "only organization teams are notified")

		join(orgTeam)
		result := list(memberID, false, false)
		require.Len(t, result, 1)
		assert.Equal(t, thunderdome.NotificationTypeTeamAdded, result[0].Type)
		assert.Equal(t, orgTeam, *result[0].ReferenceID)
		assert.Equal(t, map[string]string{"name": "org team", "organizationId": f.org}, result[0].Data)
		assert.WithinDuration(t, result[0].CreatedDate.AddDate(0, 0, 30), result[0].ExpireDate, time.Hour)
		first := result[0].ID
		require.NoError(t, svc.DismissNotifications(ctx, memberID, []string{first}))

		exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, orgTeam, memberID)
		join(orgTeam)
		result = list(memberID, false, false)
		require.Len(t, result, 1, "added again")
		assert.NotEqual(t, first, result[0].ID)

		join(f.team)
		result = list(memberID, false, false)
		require.Len(t, result, 2)
		assert.Equal(t, map[string]string{"name": "integration", "organizationId": f.org, "departmentId": f.dept},
			result[0].Data)

		exec(`DELETE FROM thunderdome.team_user WHERE user_id = $1`, memberID)
		assert.Empty(t, list(memberID, false, false), "removed from the teams")
	})

	t.Run("the migration notifies about invites already pending", func(t *testing.T) {
		_, err := teams.TeamInviteUser(ctx, f.soloTeam, "other@example.com", "MEMBER")
		require.NoError(t, err)
		require.NoError(t, goose.DownTo(d.DB, "migrations", 20261129150000))
		require.NoError(t, goose.Up(d.DB, "migrations"))

		assert.NotNil(t, byType()[thunderdome.NotificationTypeOrganizationInvite])
		assert.Len(t, list(otherID, true, true), 1)
	})
}
