package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// inviteScope reaches the invites of one kind, reporting the listed ones as whether each has expired
type inviteScope struct {
	name, table       string
	notificationType  string
	owner, otherOwner string
	invite            func(owner string, email string) (string, error)
	list              func(owner string) (map[string]bool, error)
	renew             func(owner string, inviteID string) error
	get               func(inviteID string) error
}

func TestTeamOrganizationDepartmentInvites(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	org := insert(`INSERT INTO thunderdome.organization (name) VALUES ('invites') RETURNING id`)
	otherOrg := insert(`INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
	dept := insert(`INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'invites') RETURNING id`, org)
	otherDept := insert(`INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'other') RETURNING id`, org)
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('invites') RETURNING id`)
	otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('other') RETURNING id`)

	scopes := []inviteScope{
		{
			name: "team", table: "team_user_invite",
			notificationType: thunderdome.NotificationTypeTeamInvite, owner: teamID, otherOwner: otherTeam,
			invite: func(owner string, email string) (string, error) {
				return teams.TeamInviteUser(ctx, owner, email, "MEMBER")
			},
			list: func(owner string) (map[string]bool, error) {
				invites, err := teams.TeamGetUserInvites(ctx, owner)
				expired := map[string]bool{}
				for _, invite := range invites {
					expired[invite.InviteID] = invite.Expired
				}
				return expired, err
			},
			renew: func(owner string, inviteID string) error {
				invite, err := teams.TeamRenewUserInvite(ctx, owner, inviteID)
				if err == nil {
					assert.Equal(t, "invites", invite.TeamName)
				}
				return err
			},
			get: func(inviteID string) error {
				_, err := teams.TeamUserGetInviteByID(ctx, inviteID)
				return err
			},
		},
		{
			name: "organization", table: "organization_user_invite",
			notificationType: thunderdome.NotificationTypeOrganizationInvite, owner: org, otherOwner: otherOrg,
			invite: func(owner string, email string) (string, error) {
				return orgs.OrganizationInviteUser(ctx, owner, email, "MEMBER")
			},
			list: func(owner string) (map[string]bool, error) {
				invites, err := orgs.OrganizationGetUserInvites(ctx, owner)
				expired := map[string]bool{}
				for _, invite := range invites {
					expired[invite.InviteID] = invite.Expired
				}
				return expired, err
			},
			renew: func(owner string, inviteID string) error {
				invite, err := orgs.OrganizationRenewUserInvite(ctx, owner, inviteID)
				if err == nil {
					assert.Equal(t, "invites", invite.OrganizationName)
				}
				return err
			},
			get: func(inviteID string) error {
				_, err := orgs.OrganizationUserGetInviteByID(ctx, inviteID)
				return err
			},
		},
		{
			name: "department", table: "department_user_invite",
			notificationType: thunderdome.NotificationTypeDepartmentInvite, owner: dept, otherOwner: otherDept,
			invite: func(owner string, email string) (string, error) {
				return orgs.DepartmentInviteUser(ctx, owner, email, "MEMBER")
			},
			list: func(owner string) (map[string]bool, error) {
				invites, err := orgs.DepartmentGetUserInvites(ctx, owner)
				expired := map[string]bool{}
				for _, invite := range invites {
					expired[invite.InviteID] = invite.Expired
				}
				return expired, err
			},
			renew: func(owner string, inviteID string) error {
				invite, err := orgs.DepartmentRenewUserInvite(ctx, owner, inviteID)
				if err == nil {
					assert.Equal(t, "invites", invite.DepartmentName)
				}
				return err
			},
			get: func(inviteID string) error {
				_, err := orgs.DepartmentUserGetInviteByID(ctx, inviteID)
				return err
			},
		},
	}

	for _, s := range scopes {
		t.Run(s.name, func(t *testing.T) {
			email := "late-" + s.name + "@thunderdome.dev"
			userID := insert(`INSERT INTO thunderdome.users (name, email, type) VALUES ('late', $1, 'REGISTERED')
				RETURNING id`, email)
			listed := func() map[string]bool {
				expired, err := s.list(s.owner)
				require.NoError(t, err)
				return expired
			}
			expire := func(interval string, inviteID string) {
				exec(`UPDATE thunderdome.`+s.table+` SET expire_date = NOW() - $1::interval WHERE invite_id = $2`,
					interval, inviteID)
			}

			first, err := s.invite(s.owner, email)
			require.NoError(t, err)
			inviteID, err := s.invite(s.owner, strings.ToUpper(email))
			require.NoError(t, err)
			assert.NotEqual(t, first, inviteID)
			assert.Equal(t, map[string]bool{inviteID: false}, listed(), "inviting an address again replaces its invite")

			expire("1 day", inviteID)
			other, err := s.invite(s.owner, "other-"+s.name+"@thunderdome.dev")
			require.NoError(t, err)
			assert.Equal(t, map[string]bool{inviteID: true, other: false}, listed(),
				"creating another invite must not prune an expired one")
			assert.Error(t, s.get(inviteID), "an expired invite can't be accepted")

			exec(`UPDATE thunderdome.notification SET dismissed_date = NOW() WHERE user_id = $1`, userID)
			assert.ErrorIs(t, s.renew(s.otherOwner, inviteID), thunderdome.ErrInviteNotFound)
			require.NoError(t, s.renew(s.owner, inviteID))
			assert.NoError(t, s.get(inviteID))
			assert.Equal(t, map[string]bool{inviteID: false, other: false}, listed())

			var notified int
			require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.notification
				WHERE user_id = $1 AND type = $2 AND reference_id = $3 AND dismissed_date IS NULL
					AND expire_date > NOW()`, userID, s.notificationType, inviteID).Scan(&notified))
			assert.Equal(t, 1, notified, "a resend brings back a dismissed notification")

			expire("31 days", inviteID)
			_, err = s.invite(s.owner, "another-"+s.name+"@thunderdome.dev")
			require.NoError(t, err)
			assert.NotContains(t, listed(), inviteID, "invites expired for over 30 days are pruned")
		})
	}
}
