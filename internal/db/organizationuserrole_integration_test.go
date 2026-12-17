package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationUserRoles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}
	owner, member, stranger := newUser("owner"), newUser("member"), newUser("stranger")

	org, err := orgs.OrganizationCreate(ctx, owner, "roles", "")
	require.NoError(t, err)
	other, err := orgs.OrganizationCreate(ctx, stranger, "other", "")
	require.NoError(t, err)
	_, err = orgs.OrganizationAddUser(ctx, org.ID, member, "MEMBER")
	require.NoError(t, err)

	roleIDs := func(orgID string) map[string]string {
		roles, err := orgs.OrganizationRoleList(ctx, orgID)
		require.NoError(t, err)
		m := map[string]string{}
		for _, r := range roles {
			m[r.Name] = r.ID
		}
		return m
	}
	mine, theirs := roleIDs(org.ID), roleIDs(other.ID)

	// the names a member holds, primary first
	held := func(userID string) []string {
		roles, err := orgs.OrganizationUserRoleList(ctx, org.ID)
		require.NoError(t, err)
		names := []string{}
		for _, r := range roles {
			if r.UserID == userID {
				require.Equal(t, len(names) == 0, r.IsPrimary, r.Name)
				names = append(names, r.Name)
			}
		}
		return names
	}
	title := func(userID string) string {
		var title string
		require.NoError(t, d.DB.QueryRow(
			`SELECT title FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2`, org.ID, userID,
		).Scan(&title))
		return title
	}
	set := func(userID string, primary string, fillTitle bool, ids ...string) error {
		return orgs.OrganizationUserRoleSet(ctx, "", org.ID, userID, ids, primary, fillTitle)
	}

	t.Run("gives a member several roles, primary first", func(t *testing.T) {
		require.NoError(t, set(member, mine["Mentor"], false, mine["Tech Lead"], mine["Mentor"]))

		assert.Equal(t, []string{"Mentor", "Tech Lead"}, held(member))
		assert.Empty(t, title(member))
	})

	t.Run("fills only an empty title", func(t *testing.T) {
		require.NoError(t, set(member, mine["Tech Lead"], true, mine["Tech Lead"]))
		assert.Equal(t, "Tech Lead", title(member))

		require.NoError(t, set(member, mine["Architect"], true, mine["Architect"]))
		assert.Equal(t, "Tech Lead", title(member))
	})

	t.Run("refuses another organization's role and people who aren't members", func(t *testing.T) {
		assert.ErrorIs(t, set(member, mine["CTO"], false, mine["CTO"], theirs["CEO"]), thunderdome.ErrOrganizationRoleNotFound)
		assert.Equal(t, []string{"Architect"}, held(member), "a refused change keeps the roles as they were")
		assert.ErrorIs(t, set(stranger, mine["CTO"], false, mine["CTO"]), thunderdome.ErrOrganizationMemberNotFound)
	})

	t.Run("counts the members holding each role", func(t *testing.T) {
		require.NoError(t, set(owner, mine["CTO"], false, mine["CTO"], mine["Architect"]))
		roles, err := orgs.OrganizationRoleList(ctx, org.ID)
		require.NoError(t, err)
		for _, r := range roles {
			assert.Equal(t, map[string]int{"CTO": 1, "Architect": 2}[r.Name], r.MemberCount, r.Name)
		}
	})

	t.Run("replaces a removed role, keeping it primary", func(t *testing.T) {
		// the owner holds both, the member only the one being removed
		require.NoError(t, set(owner, mine["Architect"], false, mine["Architect"], mine["CTO"]))
		assert.ErrorIs(t, orgs.OrganizationRoleDelete(ctx, "", org.ID, mine["Architect"], theirs["CEO"]), thunderdome.ErrOrganizationRoleNotFound)
		assert.ErrorIs(t, orgs.OrganizationRoleDelete(ctx, "", org.ID, mine["Architect"], mine["Architect"]), thunderdome.ErrOrganizationRoleInvalid)

		require.NoError(t, orgs.OrganizationRoleDelete(ctx, "", org.ID, mine["Architect"], mine["CTO"]))

		assert.Equal(t, []string{"CTO"}, held(owner))
		assert.Equal(t, []string{"CTO"}, held(member))
	})

	t.Run("makes another role primary when the primary one is removed", func(t *testing.T) {
		require.NoError(t, set(member, mine["CTO"], false, mine["CTO"], mine["Mentor"], mine["Sponsor"]))

		require.NoError(t, orgs.OrganizationRoleDelete(ctx, "", org.ID, mine["CTO"], ""))

		assert.Equal(t, []string{"Sponsor", "Mentor"}, held(member))
		assert.Empty(t, held(owner))
	})

	t.Run("shows the primary role in the directory", func(t *testing.T) {
		directory := &team.Service{DB: d.DB, Logger: d.Logger}
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('crew', $1) RETURNING id`, org.ID)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, member)
		require.NoError(t, err)

		for _, scope := range []thunderdome.DirectoryScope{{OrganizationID: org.ID}, {TeamID: teamID}} {
			entries, err := directory.DirectoryList(ctx, scope, thunderdome.DirectoryFilter{Query: "sponsor"})
			require.NoError(t, err)
			require.Len(t, entries, 1)
			assert.Equal(t, "Sponsor", entries[0].OrgRole)
		}
	})

	t.Run("loses the roles of someone who leaves", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationRemoveUser(ctx, org.ID, member))

		assert.Empty(t, held(member))
	})
}
