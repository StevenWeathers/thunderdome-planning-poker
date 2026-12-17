package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationReportingImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	newUser := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type) VALUES ($1, $2, 'REGISTERED') RETURNING id`, name, name+"@x.io")
	}
	admin, boss, ann, cat := newUser("admin"), newUser("boss"), newUser("ann"), newUser("cat")
	newUser("outsider")

	org, err := orgs.OrganizationCreate(ctx, admin, "import", "")
	require.NoError(t, err)
	for _, id := range []string{boss, ann, cat} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}

	load := func(file string, preview bool) *thunderdome.OrganizationImportResult {
		rows, err := orgcsv.Parse([]byte("Email,Roles,Lead email,Lead role,Primary\n" + file))
		require.NoError(t, err)
		result, err := orgs.OrganizationReportingImport(ctx, admin, org.ID, rows, preview)
		require.NoError(t, err)
		return result
	}
	links := func() []*thunderdome.OrganizationReportingLink {
		list, err := orgs.OrganizationReportingList(ctx, org.ID, admin, false)
		require.NoError(t, err)
		return list
	}
	notices := func(userID string) int {
		var n int
		require.NoError(t, d.DB.QueryRow(`SELECT count(*) FROM thunderdome.notification WHERE user_id = $1`, userID).Scan(&n))
		return n
	}

	// ann's lead gets the role on a later row
	file := "ann@x.io,,boss@x.io,manager,\ncat@x.io,Tech Lead,ann@x.io,Manager,yes\nboss@x.io,Manager,,,\nann@x.io,Manager,,,\n"

	t.Run("previews without saving", func(t *testing.T) {
		result := load(file, true)
		assert.Empty(t, result.Errors)
		assert.False(t, result.Applied)
		assert.Equal(t, 3, result.RoleChanges)
		assert.Equal(t, 2, result.LinksAdded)
		assert.Empty(t, links())
		assert.Zero(t, notices(ann))
	})

	t.Run("saves nothing when a row is wrong", func(t *testing.T) {
		result := load(file+
			"outsider@x.io,Manager,,,\n"+
			"cat@x.io,Wizard,,,\n"+
			"boss@x.io,,cat@x.io,Manager,\n"+
			"boss@x.io,,ann@x.io,Manager,\n"+
			"ann@x.io,,ann@x.io,Manager,\n"+
			"ann@x.io,,boss@x.io,,\n", false)
		codes := []string{}
		for _, e := range result.Errors {
			codes = append(codes, e.Code)
		}
		assert.Equal(t, []string{
			thunderdome.ImportUnknownPerson, thunderdome.ImportUnknownRole, thunderdome.ImportLeadWithoutRole,
			thunderdome.ImportLoop, thunderdome.ImportSelf, thunderdome.ImportMissingLeadRole,
		}, codes)
		assert.False(t, result.Applied)
		assert.Empty(t, links())
	})

	t.Run("saves the roles and links, telling each person once", func(t *testing.T) {
		result := load(file, false)
		assert.True(t, result.Applied)
		assert.Len(t, links(), 2)
		assert.Equal(t, 1, notices(ann))
		assert.Equal(t, 1, notices(cat))
	})

	t.Run("changes nothing when its own export is imported", func(t *testing.T) {
		_, rows, err := orgs.OrganizationReportingExport(ctx, org.ID)
		require.NoError(t, err)
		require.Len(t, rows, 4)
		for i := range rows {
			rows[i].Row = i + 2
		}
		result, err := orgs.OrganizationReportingImport(ctx, admin, org.ID, rows, false)
		require.NoError(t, err)
		assert.Empty(t, result.Errors)
		assert.Zero(t, result.RoleChanges+result.LinksAdded+result.PrimaryChanged)
	})

	t.Run("changes the primary lead and refuses two", func(t *testing.T) {
		assert.Equal(t, 1, load("cat@x.io,,boss@x.io,Manager,yes\n", false).LinksAdded)
		assert.Equal(t, 1, load("cat@x.io,,ann@x.io,Manager,yes\n", false).PrimaryChanged)
		result := load("cat@x.io,,ann@x.io,Manager,yes\ncat@x.io,,boss@x.io,Manager,yes\n", false)
		require.Len(t, result.Errors, 1)
		assert.Equal(t, thunderdome.ImportSecondPrimary, result.Errors[0].Code)
	})

	t.Run("suggests members without a lead to their team admins", func(t *testing.T) {
		crew := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('crew', $1) RETURNING id`, org.ID)
		// boss has no lead but leads ann, so ann's team can't suggest boss to ann
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role)
			VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER'), ($1, $4, 'MEMBER'), ($1, $5, 'MEMBER')`, crew, ann, boss, admin, cat)
		require.NoError(t, err)

		suggestions, err := orgs.OrganizationReportingSuggestions(ctx, org.ID)
		require.NoError(t, err)
		require.Len(t, suggestions, 1)
		assert.Equal(t, admin, suggestions[0].UserID)
		assert.Equal(t, ann, suggestions[0].LeadID)
		assert.Equal(t, "crew", suggestions[0].TeamName)
	})
}
