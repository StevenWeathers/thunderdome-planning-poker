package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationRoles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('owner', 'REGISTERED') RETURNING id`)

	org, err := orgs.OrganizationCreate(ctx, userID, "roles", "")
	require.NoError(t, err)
	other, err := orgs.OrganizationCreate(ctx, userID, "other", "")
	require.NoError(t, err)

	list := func(orgID string) []*thunderdome.OrganizationRole {
		roles, err := orgs.OrganizationRoleList(ctx, orgID)
		require.NoError(t, err)
		return roles
	}
	byName := func(orgID string) map[string]*thunderdome.OrganizationRole {
		m := map[string]*thunderdome.OrganizationRole{}
		for _, r := range list(orgID) {
			m[r.Name] = r
		}
		return m
	}

	t.Run("a new organization starts with the default roles", func(t *testing.T) {
		roles := byName(org.ID)
		require.Len(t, roles, 28)
		assert.Equal(t, "CEO", list(org.ID)[0].Name)
		assert.Equal(t, thunderdome.OrganizationRoleReviewAccessDirect, roles["Engineering Manager"].ReviewAccess)
		assert.Equal(t, thunderdome.OrganizationRoleKindSupport, roles["Mentor"].Kind)
		assert.False(t, roles["Mentor"].CanWriteReviews)
		assert.True(t, roles["Mentor"].CanRequestFeedback)
		for name, r := range roles {
			assert.NotEqual(t, thunderdome.OrganizationRoleReviewAccessAll, r.ReviewAccess, name)
			assert.NoError(t, r.Validate(), name)
		}
	})

	role := &thunderdome.OrganizationRole{
		OrganizationID: org.ID, Name: "Coach", Group: "Support",
		Kind: thunderdome.OrganizationRoleKindSupport, ReviewAccess: thunderdome.OrganizationRoleReviewAccessNone,
	}

	t.Run("adds a role at the end, once per name", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationRoleCreate(ctx, "", role))
		roles := list(org.ID)
		assert.Equal(t, "Coach", roles[len(roles)-1].Name)

		duplicate := *role
		duplicate.Name = "coACH"
		assert.ErrorIs(t, orgs.OrganizationRoleCreate(ctx, "", &duplicate), thunderdome.ErrDuplicateOrganizationRole)
		assert.Len(t, list(other.ID), 28)
	})

	t.Run("changes and removes only the organization's own roles", func(t *testing.T) {
		foreign := *role
		foreign.OrganizationID = other.ID
		assert.ErrorIs(t, orgs.OrganizationRoleUpdate(ctx, "", &foreign), thunderdome.ErrOrganizationRoleNotFound)
		assert.ErrorIs(t, orgs.OrganizationRoleDelete(ctx, "", other.ID, role.ID, ""), thunderdome.ErrOrganizationRoleNotFound)

		role.Name = "Career Coach"
		require.NoError(t, orgs.OrganizationRoleUpdate(ctx, "", role))
		assert.Contains(t, byName(org.ID), "Career Coach")

		taken := *role
		taken.Name = "CTO"
		assert.ErrorIs(t, orgs.OrganizationRoleUpdate(ctx, "", &taken), thunderdome.ErrDuplicateOrganizationRole)
	})

	t.Run("reorders, ignoring roles of other organizations", func(t *testing.T) {
		theirs := list(other.ID)
		ids := []string{role.ID, theirs[5].ID}
		for _, r := range list(org.ID) {
			if r.ID != role.ID {
				ids = append(ids, r.ID)
			}
		}
		require.NoError(t, orgs.OrganizationRoleReorder(ctx, "", org.ID, ids))

		assert.Equal(t, "Career Coach", list(org.ID)[0].Name)
		assert.Equal(t, theirs[5].Position, list(other.ID)[5].Position)
	})

	t.Run("removes a role", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationRoleDelete(ctx, "", org.ID, role.ID, ""))
		assert.Len(t, list(org.ID), 28)
	})

	t.Run("goes with its organization", func(t *testing.T) {
		_, err := d.DB.Exec(`DELETE FROM thunderdome.organization WHERE id = $1`, other.ID)
		require.NoError(t, err)
		assert.Empty(t, list(other.ID))
	})
}
