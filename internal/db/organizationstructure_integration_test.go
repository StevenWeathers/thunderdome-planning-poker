package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationReportingLines(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}
	admin, ann, bob, cat := newUser("admin"), newUser("ann"), newUser("bob"), newUser("cat")
	stranger := newUser("stranger")

	org, err := orgs.OrganizationCreate(ctx, admin, "lines", "")
	require.NoError(t, err)
	for _, id := range []string{ann, bob, cat} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	roles, err := orgs.OrganizationRoleList(ctx, org.ID)
	require.NoError(t, err)
	role := map[string]*thunderdome.OrganizationRole{}
	for _, r := range roles {
		role[r.Name] = r
	}
	manager, mentor, director := role["Manager"].ID, role["Mentor"].ID, role["Director"].ID
	give := func(userID string, roleIDs ...string) {
		require.NoError(t, orgs.OrganizationUserRoleSet(ctx, admin, org.ID, userID, roleIDs, roleIDs[0], false))
	}
	for _, id := range []string{admin, ann, bob, cat} {
		give(id, manager, mentor)
	}

	add := func(leadID string, roleID string, primary bool, userIDs ...string) error {
		return orgs.OrganizationReportingAdd(ctx, admin, org.ID, userIDs, leadID, roleID, primary)
	}
	// the links in place as "user>lead", a primary one marked with a star
	links := func() []string {
		list, err := orgs.OrganizationReportingList(ctx, org.ID, admin, false)
		require.NoError(t, err)
		out := []string{}
		for _, l := range list {
			line := l.UserName + ">" + l.LeadName
			if l.IsPrimary {
				line += "*"
			}
			out = append(out, line)
		}
		return out
	}
	linkID := func(userID, leadID string) string {
		list, err := orgs.OrganizationReportingList(ctx, org.ID, admin, false)
		require.NoError(t, err)
		for _, l := range list {
			if l.UserID == userID && l.LeadID == leadID {
				return l.ID
			}
		}
		t.Fatal("no link")
		return ""
	}
	notified := func(userID, notificationType string) bool {
		var found bool
		require.NoError(t, d.DB.QueryRow(
			`SELECT EXISTS (SELECT 1 FROM thunderdome.notification WHERE user_id = $1 AND type = $2)`,
			userID, notificationType,
		).Scan(&found))
		return found
	}

	t.Run("links several members at once, the first link being primary", func(t *testing.T) {
		require.NoError(t, add(ann, manager, false, bob, cat))

		assert.Equal(t, []string{"bob>ann*", "cat>ann*"}, links())
		assert.True(t, notified(bob, thunderdome.NotificationTypeOrgReportingChanged))
		assert.False(t, notified(admin, thunderdome.NotificationTypeOrgReportingChanged), "not told of their own change")
	})

	t.Run("refuses self links, loops, repeats and leads without the role", func(t *testing.T) {
		assert.ErrorIs(t, add(ann, manager, false, ann), thunderdome.ErrOrganizationReportingSelf)
		require.NoError(t, add(bob, manager, false, admin))
		assert.ErrorIs(t, add(admin, manager, false, ann), thunderdome.ErrOrganizationReportingLoop)
		assert.ErrorIs(t, add(ann, manager, false, bob), thunderdome.ErrOrganizationReportingExists)
		assert.ErrorIs(t, add(ann, director, false, bob), thunderdome.ErrOrganizationLeadWithoutRole)
		assert.ErrorIs(t, add(ann, manager, false, stranger), thunderdome.ErrOrganizationMemberNotFound)
		assert.Equal(t, []string{"admin>bob*", "bob>ann*", "cat>ann*"}, links(), "a refused change adds nothing")
	})

	t.Run("lets support links loop", func(t *testing.T) {
		require.NoError(t, add(bob, mentor, true, ann))

		assert.Equal(t, []string{"admin>bob*", "ann>bob", "bob>ann*", "cat>ann*"}, links())
	})

	t.Run("keeps one primary link and moves it on", func(t *testing.T) {
		require.NoError(t, add(bob, manager, false, cat))
		assert.Equal(t, []string{"admin>bob*", "ann>bob", "bob>ann*", "cat>ann*", "cat>bob"}, links())

		require.NoError(t, orgs.OrganizationReportingSetPrimary(ctx, admin, org.ID, linkID(cat, bob)))
		assert.Equal(t, []string{"admin>bob*", "ann>bob", "bob>ann*", "cat>bob*", "cat>ann"}, links())

		require.NoError(t, orgs.OrganizationReportingEnd(ctx, admin, org.ID, linkID(cat, bob)))
		assert.Equal(t, []string{"admin>bob*", "ann>bob", "bob>ann*", "cat>ann*"}, links())
	})

	t.Run("keeps the kind of a role in use", func(t *testing.T) {
		changed := *role["Manager"]
		changed.Kind = thunderdome.OrganizationRoleKindSupport
		assert.ErrorIs(t, orgs.OrganizationRoleUpdate(ctx, admin, &changed), thunderdome.ErrOrganizationRoleInUse)
	})

	t.Run("ends links under a role the lead no longer holds", func(t *testing.T) {
		give(bob, manager)

		assert.Equal(t, []string{"admin>bob*", "bob>ann*", "cat>ann*"}, links())
	})

	t.Run("moves links to the replacement of a removed role", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationRoleDelete(ctx, admin, org.ID, manager, director))

		assert.Equal(t, []string{"admin>bob*", "bob>ann*", "cat>ann*"}, links())
		list, err := orgs.OrganizationReportingList(ctx, org.ID, admin, false)
		require.NoError(t, err)
		assert.Equal(t, "Director", list[0].RoleName)
	})

	t.Run("logs changes, showing department admins their own people", func(t *testing.T) {
		all, err := orgs.OrganizationStructureLog(ctx, org.ID, admin, true)
		require.NoError(t, err)
		assert.NotEmpty(t, all)
		none, err := orgs.OrganizationStructureLog(ctx, org.ID, bob, false)
		require.NoError(t, err)
		assert.Empty(t, none)

		dept := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'd') RETURNING id`, org.ID)
		for userID, access := range map[string]string{bob: "ADMIN", cat: "MEMBER"} {
			_, err = d.DB.Exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, $3)`, dept, userID, access)
			require.NoError(t, err)
		}
		mine, err := orgs.OrganizationStructureLog(ctx, org.ID, bob, false)
		require.NoError(t, err)
		assert.NotEmpty(t, mine)
		assert.Less(t, len(mine), len(all))
		for _, e := range mine {
			assert.True(t, e.UserName == "bob" || e.UserName == "cat" || e.LeadName == "bob" || e.LeadName == "cat", e)
		}
	})

	t.Run("ends the links of someone who leaves and tells the admins", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationRemoveUser(ctx, org.ID, ann))

		assert.Equal(t, []string{"admin>bob*"}, links())
		assert.True(t, notified(admin, thunderdome.NotificationTypeOrgReportsUnassigned))
	})

	t.Run("is switched off keeping the data", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationStructureSet(ctx, admin, org.ID, thunderdome.OrganizationStructureSettings{}))

		settings, err := orgs.OrganizationStructureSettings(ctx, org.ID)
		require.NoError(t, err)
		assert.False(t, settings.Enabled)
		assert.Equal(t, []string{"admin>bob*"}, links())
	})
}
