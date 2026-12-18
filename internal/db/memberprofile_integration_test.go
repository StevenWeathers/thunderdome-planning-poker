package db_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMemberProfiles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	otherOrgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
	newMember := func(name, userType, role string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, $2) RETURNING id`, name, userType)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`, orgID, id, role)
		return id
	}
	person := newMember("Person", "REGISTERED", "MEMBER")
	peer := newMember("Peer", "REGISTERED", "MEMBER")
	admin := newMember("Admin", "REGISTERED", "ADMIN")
	guest := newMember("Guest", "GUEST", "MEMBER")
	outsider := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('Outsider', 'REGISTERED') RETURNING id`)

	require.NoError(t, teams.DirectoryProfileSave(ctx, person, &thunderdome.DirectoryProfile{
		AskMeAbout: "From my account", ShowAskMeAbout: false,
	}))

	get := func(t *testing.T, viewer string) *thunderdome.MemberProfile {
		p, err := teams.MemberProfileGet(ctx, orgID, person, viewer, false)
		require.NoError(t, err)
		return p
	}

	t.Run("a new membership starts empty and can copy from the account as it was shared", func(t *testing.T) {
		p := get(t, person)
		assert.Empty(t, p.AskMeAbout)
		assert.True(t, p.ShowBio)
		assert.Nil(t, p.UpdatedAt)
		assert.Equal(t, "From my account", p.AccountAskMeAbout)
		assert.Empty(t, get(t, peer).AccountAskMeAbout)

		settings, err := teams.OrganizationProfileSettings(ctx, orgID, person)
		require.NoError(t, err)
		assert.Equal(t, &thunderdome.OrganizationProfileSettings{Enabled: true, Prompt: true}, settings)

		require.NoError(t, teams.MemberProfileCopyAccount(ctx, orgID, person))
		p = get(t, person)
		assert.Equal(t, "From my account", p.AskMeAbout)
		assert.False(t, p.ShowAskMeAbout)
		assert.Empty(t, get(t, admin).AskMeAbout)

		settings, err = teams.OrganizationProfileSettings(ctx, orgID, person)
		require.NoError(t, err)
		assert.False(t, settings.Prompt)
	})

	t.Run("hidden sections are hidden from everyone else, admins included", func(t *testing.T) {
		require.NoError(t, teams.MemberProfileSave(ctx, orgID, person, thunderdome.MemberProfileUpdate{
			Bio: "My bio", AskMeAbout: "Migrations", ShowBio: false, ShowAskMeAbout: true,
		}))
		assert.Equal(t, "My bio", get(t, person).Bio)
		for _, viewer := range []string{peer, admin} {
			p := get(t, viewer)
			assert.Empty(t, p.Bio)
			assert.Equal(t, "Migrations", p.AskMeAbout)
		}
	})

	t.Run("only members who are not guests may look", func(t *testing.T) {
		for _, viewer := range []string{guest, outsider} {
			_, err := teams.MemberProfileGet(ctx, orgID, person, viewer, false)
			assert.ErrorIs(t, err, thunderdome.ErrOrganizationMemberNotFound)
		}
		_, err := teams.MemberProfileGet(ctx, orgID, outsider, person, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationMemberNotFound)
		assert.ErrorIs(t, teams.MemberProfileSave(ctx, otherOrgID, person, thunderdome.MemberProfileUpdate{}),
			thunderdome.ErrOrganizationMemberNotFound)
	})

	t.Run("the directory shows the organization's ask me about, not the account's", func(t *testing.T) {
		list := func() *thunderdome.DirectoryEntry {
			entries, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: orgID},
				thunderdome.DirectoryFilter{IDs: []string{person}})
			require.NoError(t, err)
			require.Len(t, entries, 1)
			return entries[0]
		}
		assert.Equal(t, "Migrations", list().AskMeAbout)

		require.NoError(t, teams.OrganizationProfileSettingsSave(ctx, orgID, false, 0))
		assert.Empty(t, list().AskMeAbout)
		require.NoError(t, teams.OrganizationProfileSettingsSave(ctx, orgID, true, 0))
		assert.Equal(t, "Migrations", list().AskMeAbout, "switching off keeps what was written")
	})

	t.Run("someone on an organization team without belonging to it shows only who they are", func(t *testing.T) {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('alpha', $1) RETURNING id`, orgID)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, title) VALUES ($1, $2, 'Contractor')`, teamID, outsider)
		require.NoError(t, teams.DirectoryProfileSave(ctx, outsider, &thunderdome.DirectoryProfile{
			Skills: []string{"Go"}, AskMeAbout: "Anything", Timezone: "Europe/Berlin",
			ShowTitle: true, ShowSkills: true, ShowTimezone: true, ShowAskMeAbout: true,
		}))
		entries, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{TeamID: teamID}, thunderdome.DirectoryFilter{})
		require.NoError(t, err)
		require.Len(t, entries, 1)
		assert.Equal(t, "Outsider", entries[0].Name)
		assert.Empty(t, entries[0].Title)
		assert.Empty(t, entries[0].Skills)
		assert.Empty(t, entries[0].Timezone)
		assert.Empty(t, entries[0].AskMeAbout)
	})

	t.Run("the account profile knows where it is still used", func(t *testing.T) {
		used, err := teams.DirectoryProfileContext(ctx, person)
		require.NoError(t, err)
		assert.False(t, used.HasOutsideOrgTeam)
		assert.Equal(t, []thunderdome.DirectoryTeam{{ID: orgID, Name: "integration"}}, used.Organizations)

		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('solo') RETURNING id`)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2)`, teamID, person)
		used, err = teams.DirectoryProfileContext(ctx, person)
		require.NoError(t, err)
		assert.True(t, used.HasOutsideOrgTeam)
	})

	t.Run("the start date is kept apart from what the member wrote", func(t *testing.T) {
		require.NoError(t, teams.MemberProfileStartDateSet(ctx, orgID, peer, "2024-02-29"))
		p, err := teams.MemberProfileGet(ctx, orgID, peer, person, false)
		require.NoError(t, err)
		assert.Equal(t, "2024-02-29", p.StartDate)
		assert.Nil(t, p.UpdatedAt)
		require.NoError(t, teams.MemberProfileStartDateSet(ctx, orgID, peer, ""))
		p, err = teams.MemberProfileGet(ctx, orgID, peer, person, false)
		require.NoError(t, err)
		assert.Empty(t, p.StartDate)
		assert.ErrorIs(t, teams.MemberProfileStartDateSet(ctx, orgID, outsider, "2024-01-01"),
			thunderdome.ErrOrganizationMemberNotFound)
	})

	notices := func(t *testing.T, userID, noticeType string) int {
		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT count(*) FROM thunderdome.notification WHERE user_id = $1 AND type = $2`, userID, noticeType,
		).Scan(&count))
		return count
	}

	t.Run("completion counts name no one", func(t *testing.T) {
		c, err := teams.OrganizationProfileCompletion(ctx, orgID)
		require.NoError(t, err)
		assert.Equal(t, &thunderdome.OrganizationProfileCompletion{
			Members: 3, FilledIn: 1, WithBio: 1, WithAskMeAbout: 1,
		}, c)
	})

	t.Run("removing a section tells the member once there was something to remove", func(t *testing.T) {
		require.NoError(t, teams.MemberProfileSectionRemove(ctx, orgID, admin, peer, thunderdome.MemberProfileSectionBio))
		assert.Zero(t, notices(t, peer, thunderdome.NotificationTypeOrgProfileRemoved))

		require.NoError(t, teams.MemberProfileSectionRemove(ctx, orgID, admin, person, thunderdome.MemberProfileSectionBio))
		p := get(t, person)
		assert.Empty(t, p.Bio)
		assert.Equal(t, "Migrations", p.AskMeAbout)
		assert.Equal(t, 1, notices(t, person, thunderdome.NotificationTypeOrgProfileRemoved))
	})

	t.Run("a profile left unchanged is reminded once for each stretch", func(t *testing.T) {
		exec(`UPDATE thunderdome.organization_member_profile SET updated_at = NOW() - INTERVAL '7 months'
			WHERE user_id = $1`, person)
		told, err := teams.MemberProfileNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "reminders are off unless an admin turns them on")

		require.NoError(t, teams.OrganizationProfileSettingsSave(ctx, orgID, true, 6))
		told, err = teams.MemberProfileNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
		told, err = teams.MemberProfileNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told)

		exec(`UPDATE thunderdome.organization_member_profile SET reminded_at = NOW() - INTERVAL '7 months'
			WHERE user_id = $1`, person)
		told, err = teams.MemberProfileNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
	})

	t.Run("upgrading copies ask me about into each membership as it was shared", func(t *testing.T) {
		migration, err := os.ReadFile("migrations/20261218024522_add_organization_member_profiles.sql")
		require.NoError(t, err)
		_, copySQL, found := strings.Cut(string(migration), "INSERT INTO thunderdome.organization_member_profile")
		require.True(t, found)
		copySQL, _, found = strings.Cut(copySQL, "-- +goose Down")
		require.True(t, found)

		require.NoError(t, teams.DirectoryProfileSave(ctx, peer, &thunderdome.DirectoryProfile{
			AskMeAbout: "Testing", ShowAskMeAbout: true,
		}))
		exec(`DELETE FROM thunderdome.organization_member_profile WHERE user_id = $1`, peer)
		exec("INSERT INTO thunderdome.organization_member_profile" + copySQL)

		p, err := teams.MemberProfileGet(ctx, orgID, peer, person, false)
		require.NoError(t, err)
		assert.Equal(t, "Testing", p.AskMeAbout)
	})

	t.Run("leaving the organization or deleting the account removes the profile", func(t *testing.T) {
		count := func() int {
			var n int
			require.NoError(t, d.DB.QueryRow(`SELECT count(*) FROM thunderdome.organization_member_profile`).Scan(&n))
			return n
		}
		require.Equal(t, 2, count())
		require.NoError(t, orgs.OrganizationRemoveUser(ctx, orgID, person))
		assert.Equal(t, 1, count())
		exec(`DELETE FROM thunderdome.users WHERE id = $1`, peer)
		assert.Equal(t, 0, count())
	})
}
