package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestServiceCatalog(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	wikis := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	catalogs := &catalog.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	teamMember := insertUser(t, d)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, teamMember)
	deptAdmin := insertUser(t, d)
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, f.dept, deptAdmin)

	teamScope := thunderdome.CatalogScope{TeamID: f.team}
	deptScope := thunderdome.CatalogScope{DepartmentID: f.dept}
	orgScope := thunderdome.CatalogScope{OrganizationID: f.org}
	member := thunderdome.ItemViewer{UserID: teamMember}
	stranger := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	admin := thunderdome.ItemViewer{UserID: author, IsAdmin: true}

	create := func(scope thunderdome.CatalogScope, input thunderdome.CatalogServiceInput) *thunderdome.CatalogService {
		t.Helper()
		require.NoError(t, input.Normalize())
		service, err := catalogs.CreateService(ctx, scope, author, input)
		require.NoError(t, err)
		return service
	}
	newItem := func(projectID string, title string) string {
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)
		item, err := items.CreateItem(ctx, projectID, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item.ID
	}

	t.Run("a service belongs to one owner, with unique names ignoring case", func(t *testing.T) {
		service := create(teamScope, thunderdome.CatalogServiceInput{Name: "Billing", Tier: 1,
			Lifecycle: thunderdome.CatalogLifecycleProduction, OwnerTeamID: f.team, Labels: []string{"Payments", "go"},
			Links: []thunderdome.CatalogLink{{Kind: thunderdome.CatalogLinkRepository, Name: "Code", URL: "https://example.com/billing"}}})
		assert.Equal(t, f.team, service.TeamID)
		assert.Equal(t, f.team, service.OwnerTeamID)
		assert.Equal(t, "integration", service.OwnerTeamName)
		assert.Equal(t, []string{"payments", "go"}, service.Labels)

		input := thunderdome.CatalogServiceInput{Name: "billing"}
		require.NoError(t, input.Normalize())
		_, err := catalogs.CreateService(ctx, teamScope, author, input)
		assert.ErrorIs(t, err, thunderdome.ErrCatalogServiceExists)
		// another owner may reuse the name
		assert.Equal(t, f.org, create(orgScope, thunderdome.CatalogServiceInput{Name: "Billing"}).OrganizationID)
	})

	t.Run("the owning team is one of the owner's", func(t *testing.T) {
		input := thunderdome.CatalogServiceInput{Name: "Outside", OwnerTeamID: f.soloTeam}
		require.NoError(t, input.Normalize())
		_, err := catalogs.CreateService(ctx, teamScope, author, input)
		assert.ErrorIs(t, err, thunderdome.ErrCatalogServiceInvalid)
		_, err = catalogs.CreateService(ctx, orgScope, author, input)
		assert.ErrorIs(t, err, thunderdome.ErrCatalogServiceInvalid, "a team that is not in the organization")

		// a department's or organization's catalog has services run by the teams in it
		input.OwnerTeamID = f.team
		_, err = catalogs.CreateService(ctx, deptScope, author, input)
		assert.NoError(t, err)
		input.Name = "Outside org"
		_, err = catalogs.CreateService(ctx, orgScope, author, input)
		assert.NoError(t, err)
	})

	t.Run("services are filtered and the ones nobody runs are found", func(t *testing.T) {
		scope := thunderdome.CatalogScope{OrganizationID: insert(`INSERT INTO thunderdome.organization (name) VALUES ('filters') RETURNING id`)}
		runner := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('runner', $1) RETURNING id`, scope.OrganizationID)
		create(scope, thunderdome.CatalogServiceInput{Name: "Api", Description: "public api", Tier: 1,
			Lifecycle: thunderdome.CatalogLifecycleProduction, OwnerTeamID: runner, Labels: []string{"edge"}})
		create(scope, thunderdome.CatalogServiceInput{Name: "Batch", Tier: 3, Labels: []string{"data", "edge"}})
		create(scope, thunderdome.CatalogServiceInput{Name: "Legacy_100%", Lifecycle: thunderdome.CatalogLifecycleDeprecated})

		names := func(filter thunderdome.CatalogFilter) []string {
			t.Helper()
			listed, err := catalogs.ListServices(ctx, scope, filter)
			require.NoError(t, err)
			found := make([]string, 0, len(listed))
			for _, service := range listed {
				found = append(found, service.Name)
			}
			return found
		}
		assert.Equal(t, []string{"Api", "Batch", "Legacy_100%"}, names(thunderdome.CatalogFilter{}))
		assert.Equal(t, []string{"Api"}, names(thunderdome.CatalogFilter{OwnerTeamID: runner}))
		assert.Equal(t, []string{"Batch", "Legacy_100%"}, names(thunderdome.CatalogFilter{Unowned: true}))
		assert.Equal(t, []string{"Batch"}, names(thunderdome.CatalogFilter{Tier: 3}))
		assert.Equal(t, []string{"Legacy_100%"}, names(thunderdome.CatalogFilter{Lifecycle: thunderdome.CatalogLifecycleDeprecated}))
		assert.Equal(t, []string{"Api", "Batch"}, names(thunderdome.CatalogFilter{Label: "EDGE"}))
		assert.Equal(t, []string{"Api"}, names(thunderdome.CatalogFilter{Text: "PUBLIC"}))
		assert.Equal(t, []string{"Legacy_100%"}, names(thunderdome.CatalogFilter{Text: "_100%"}), "text is not a pattern")
		assert.Empty(t, names(thunderdome.CatalogFilter{Tier: 1, Unowned: true}))
	})

	t.Run("what a service depends on is of its owner, and is told from both sides", func(t *testing.T) {
		api := create(teamScope, thunderdome.CatalogServiceInput{Name: "Api"})
		db := create(teamScope, thunderdome.CatalogServiceInput{Name: "Database"})
		cache := create(teamScope, thunderdome.CatalogServiceInput{Name: "Cache", DependsOn: []string{db.ID}})
		other := create(orgScope, thunderdome.CatalogServiceInput{Name: "Another owner's"})

		input := thunderdome.CatalogServiceInput{Name: "Api", DependsOn: []string{db.ID, cache.ID}}
		require.NoError(t, input.Normalize())
		updated, err := catalogs.UpdateService(ctx, teamScope, api.ID, input)
		require.NoError(t, err)
		assert.Equal(t, 2, updated.DependsOnCount)

		detail, err := catalogs.GetService(ctx, teamScope, api.ID, member)
		require.NoError(t, err)
		require.Len(t, detail.DependsOn, 2)
		assert.Equal(t, "Cache", detail.DependsOn[0].Name)
		assert.Empty(t, detail.UsedBy)
		dbDetail, err := catalogs.GetService(ctx, teamScope, db.ID, member)
		require.NoError(t, err)
		require.Len(t, dbDetail.UsedBy, 2)
		assert.Equal(t, 2, dbDetail.UsedByCount)

		for _, bad := range [][]string{{api.ID}, {other.ID}, {"0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11"}} {
			input.DependsOn = bad
			_, err = catalogs.UpdateService(ctx, teamScope, api.ID, input)
			assert.ErrorIs(t, err, thunderdome.ErrCatalogServiceInvalid, "%v", bad)
		}

		// a change replaces them, and removing the service takes its ties with it
		input.DependsOn = nil
		_, err = catalogs.UpdateService(ctx, teamScope, api.ID, input)
		require.NoError(t, err)
		dbDetail, err = catalogs.GetService(ctx, teamScope, db.ID, member)
		require.NoError(t, err)
		assert.Len(t, dbDetail.UsedBy, 1)
		require.NoError(t, catalogs.DeleteService(ctx, teamScope, cache.ID))
		dbDetail, err = catalogs.GetService(ctx, teamScope, db.ID, member)
		require.NoError(t, err)
		assert.Empty(t, dbDetail.UsedBy)
		assert.ErrorIs(t, catalogs.DeleteService(ctx, teamScope, cache.ID), thunderdome.ErrCatalogServiceNotFound)
		_, err = catalogs.GetService(ctx, orgScope, api.ID, member)
		assert.ErrorIs(t, err, thunderdome.ErrCatalogServiceNotFound, "a service is only found in its owner")
	})

	t.Run("a service is linked to what its owner has and the person can open", func(t *testing.T) {
		service := create(teamScope, thunderdome.CatalogServiceInput{Name: "Linked"})
		teamItem := newItem(f.teamProject, "team work")
		deptItem := newItem(f.deptProject, "department work")
		soloItem := newItem(f.soloProject, "solo work")
		release, err := items.CreateRelease(ctx, f.teamProject, author,
			thunderdome.ReleaseInput{Name: "v1", StartDate: "2027-01-01", TargetDate: "2027-03-31"})
		require.NoError(t, err)

		add := func(viewer thunderdome.ItemViewer, kind string, id string) error {
			return catalogs.AddRelated(ctx, teamScope, service.ID, author, viewer, kind, id)
		}
		// the team's own project and what is in it
		require.NoError(t, add(member, thunderdome.CatalogRelatedProjects, f.teamProject))
		require.NoError(t, add(member, thunderdome.CatalogRelatedItems, teamItem))
		require.NoError(t, add(member, thunderdome.CatalogRelatedReleases, release.ID))
		require.NoError(t, add(member, thunderdome.CatalogRelatedItems, teamItem), "again is no change")

		// not another owner's, or one the person can't open
		assert.ErrorIs(t, add(member, thunderdome.CatalogRelatedProjects, f.soloProject), thunderdome.ErrCatalogRelatedInvalid)
		assert.ErrorIs(t, add(member, thunderdome.CatalogRelatedItems, soloItem), thunderdome.ErrCatalogRelatedInvalid)
		assert.ErrorIs(t, add(member, thunderdome.CatalogRelatedItems, deptItem), thunderdome.ErrCatalogRelatedInvalid,
			"a project of the department the team can't open")
		assert.ErrorIs(t, add(stranger, thunderdome.CatalogRelatedProjects, f.teamProject), thunderdome.ErrCatalogRelatedInvalid)
		assert.ErrorIs(t, add(member, "bogus", f.teamProject), thunderdome.ErrCatalogRelatedInvalid)
		assert.ErrorIs(t, catalogs.AddRelated(ctx, orgScope, service.ID, author, admin, thunderdome.CatalogRelatedProjects,
			f.teamProject), thunderdome.ErrCatalogServiceNotFound)

		detail, err := catalogs.GetService(ctx, teamScope, service.ID, member)
		require.NoError(t, err)
		require.Len(t, detail.Projects, 1)
		assert.Equal(t, f.teamProject, detail.Projects[0].ID)
		require.Len(t, detail.Items, 1)
		assert.Equal(t, "team work", detail.Items[0].Title)
		assert.NotEmpty(t, detail.Items[0].Key)
		require.Len(t, detail.Releases, 1)
		assert.Equal(t, "v1", detail.Releases[0].Title)

		// what a person can't open isn't told of
		detail, err = catalogs.GetService(ctx, teamScope, service.ID, stranger)
		require.NoError(t, err)
		assert.Empty(t, detail.Projects)
		assert.Empty(t, detail.Items)
		assert.Empty(t, detail.Releases)

		// what is linked is not offered again
		candidates, err := catalogs.ListCandidates(ctx, teamScope, service.ID, member, thunderdome.CatalogRelatedItems, "")
		require.NoError(t, err)
		assert.Empty(t, candidates)
		candidates, err = catalogs.ListCandidates(ctx, teamScope, service.ID, member, thunderdome.CatalogRelatedProjects, "")
		require.NoError(t, err)
		assert.Empty(t, candidates)
		deptService := create(deptScope, thunderdome.CatalogServiceInput{Name: "For candidates"})
		candidates, err = catalogs.ListCandidates(ctx, deptScope, deptService.ID, admin,
			thunderdome.CatalogRelatedProjects, "dept")
		require.NoError(t, err)
		require.Len(t, candidates, 1)
		assert.Equal(t, f.deptProject, candidates[0].ID)

		require.NoError(t, catalogs.RemoveRelated(ctx, teamScope, service.ID, thunderdome.CatalogRelatedItems, teamItem))
		assert.ErrorIs(t, catalogs.RemoveRelated(ctx, teamScope, service.ID, thunderdome.CatalogRelatedItems, teamItem),
			thunderdome.ErrCatalogServiceNotFound)
		candidates, err = catalogs.ListCandidates(ctx, teamScope, service.ID, member, thunderdome.CatalogRelatedItems, "TEAM")
		require.NoError(t, err)
		require.Len(t, candidates, 1)
		assert.Equal(t, teamItem, candidates[0].ID)
	})

	t.Run("a wiki page is linked only to those who can read it", func(t *testing.T) {
		service := create(teamScope, thunderdome.CatalogServiceInput{Name: "Documented"})
		wikiID, err := wikis.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: f.team})
		require.NoError(t, err)
		author := teamMember
		runbook, err := wikis.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Runbook", BodyHTML: "<p>run</p>"})
		require.NoError(t, err)
		secret, err := wikis.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Secret", BodyHTML: "<p>s</p>"})
		require.NoError(t, err)
		other := insert(`INSERT INTO thunderdome.wiki (team_id) VALUES ($1) RETURNING id`, f.soloTeam)
		foreign, err := wikis.CreatePage(ctx, other, author, nil, thunderdome.WikiPageInput{Title: "Foreign", BodyHTML: "<p>f</p>"})
		require.NoError(t, err)
		reader := thunderdome.ItemViewer{UserID: insertUser(t, d)}
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, reader.UserID)

		require.NoError(t, catalogs.AddRelated(ctx, teamScope, service.ID, author, member, thunderdome.CatalogRelatedWikiPages, runbook))
		require.NoError(t, catalogs.AddRelated(ctx, teamScope, service.ID, author, member, thunderdome.CatalogRelatedWikiPages, secret))
		assert.ErrorIs(t, catalogs.AddRelated(ctx, teamScope, service.ID, author, member, thunderdome.CatalogRelatedWikiPages,
			foreign), thunderdome.ErrCatalogRelatedInvalid, "a page of another owner's wiki")

		detail, err := catalogs.GetService(ctx, teamScope, service.ID, reader)
		require.NoError(t, err)
		require.Len(t, detail.WikiPages, 2)
		assert.Equal(t, "/team/"+f.team, detail.WikiPages[0].WikiOwner)

		// the page is restricted to its author
		require.NoError(t, wikis.SetPageRestriction(
			thunderdome.WithWikiViewer(ctx, thunderdome.WikiViewer{UserID: author}), wikiID, secret, author, false,
			thunderdome.WikiRestrictionInput{ReadRestricted: true}))
		detail, err = catalogs.GetService(ctx, teamScope, service.ID, reader)
		require.NoError(t, err)
		require.Len(t, detail.WikiPages, 1)
		assert.Equal(t, runbook, detail.WikiPages[0].ID)
		detail, err = catalogs.GetService(ctx, teamScope, service.ID, member)
		require.NoError(t, err)
		assert.Len(t, detail.WikiPages, 2, "its author still reads it")
		assert.ErrorIs(t, catalogs.AddRelated(ctx, teamScope, service.ID, author, reader, thunderdome.CatalogRelatedWikiPages,
			secret), thunderdome.ErrCatalogRelatedInvalid)

		// a page in the trash is not shown
		require.NoError(t, wikis.DeletePage(ctx, wikiID, runbook, author, true))
		detail, err = catalogs.GetService(ctx, teamScope, service.ID, member)
		require.NoError(t, err)
		assert.Len(t, detail.WikiPages, 1)
	})

	t.Run("a project lists the services it is linked to for those in their owner", func(t *testing.T) {
		service := create(teamScope, thunderdome.CatalogServiceInput{Name: "Project service"})
		require.NoError(t, catalogs.AddRelated(ctx, teamScope, service.ID, author, member, thunderdome.CatalogRelatedProjects, f.teamProject))

		listed, err := catalogs.ListProjectServices(ctx, f.teamProject, member)
		require.NoError(t, err)
		// the service made above that the project is linked to is listed with it
		require.Len(t, listed, 2)
		assert.Equal(t, service.ID, listed[1].ID)

		listed, err = catalogs.ListProjectServices(ctx, f.teamProject, thunderdome.ItemViewer{UserID: deptAdmin})
		require.NoError(t, err)
		assert.Len(t, listed, 2, "an admin of the department the team is in")
		listed, err = catalogs.ListProjectServices(ctx, f.teamProject, admin)
		require.NoError(t, err)
		assert.Len(t, listed, 2)
		listed, err = catalogs.ListProjectServices(ctx, f.teamProject, stranger)
		require.NoError(t, err)
		assert.Empty(t, listed, "someone outside the owner, as an outside collaborator on the project is")
		listed, err = catalogs.ListProjectServices(ctx, f.soloProject, admin)
		require.NoError(t, err)
		assert.Empty(t, listed)
	})
}
