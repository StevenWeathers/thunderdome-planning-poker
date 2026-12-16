package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiRunbooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	pages := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	outsider := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, author)
	require.NoError(t, err)
	asOutsider := thunderdome.WithWikiViewer(ctx, thunderdome.WikiViewer{UserID: outsider})

	teamWiki, err := pages.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: f.team})
	require.NoError(t, err)
	projectWiki, err := pages.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)

	page := func(wikiID string, title string) string {
		id, err := pages.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>steps</p>"})
		require.NoError(t, err)
		return id
	}
	service := func(name string, teamID string) string {
		return insert(`INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ($1, $2) RETURNING id`, name, teamID)
	}
	set := func(wikiID string, id string, input thunderdome.WikiRunbookInput) error {
		return pages.SetRunbook(ctx, wikiID, id, author, input)
	}
	today := time.Now().UTC().Format(time.DateOnly)
	ago := func(days int) string { return time.Now().UTC().AddDate(0, 0, -days).Format(time.DateOnly) }

	checkout := service("Checkout", f.team)
	payments := service("Payments", f.team)
	elsewhere := service("Elsewhere", insert(`INSERT INTO thunderdome.team (name) VALUES ('other') RETURNING id`))

	t.Run("a plain page isn't a runbook until it is made one", func(t *testing.T) {
		id := page(teamWiki, "Restart checkout")
		got, err := pages.GetRunbook(ctx, teamWiki, id)
		require.NoError(t, err)
		assert.Nil(t, got)

		require.NoError(t, set(teamWiki, id, thunderdome.WikiRunbookInput{Severity: "sev2", LastTestedOn: ago(3)}))
		got, err = pages.GetRunbook(ctx, teamWiki, id)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "sev2", got.Severity)
		assert.Equal(t, ago(3), got.LastTestedOn)
		assert.Empty(t, got.Services)

		read, err := pages.GetPage(ctx, teamWiki, id)
		require.NoError(t, err)
		require.NotNil(t, read.Runbook)

		require.NoError(t, pages.RemoveRunbook(ctx, teamWiki, id))
		got, err = pages.GetRunbook(ctx, teamWiki, id)
		require.NoError(t, err)
		assert.Nil(t, got)

		assert.ErrorIs(t, set(teamWiki, "00000000-0000-0000-0000-000000000000", thunderdome.WikiRunbookInput{}),
			thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, set(teamWiki, id, thunderdome.WikiRunbookInput{Severity: "sev9"}), thunderdome.ErrWikiRunbookInvalid)
		assert.ErrorIs(t, set(teamWiki, id, thunderdome.WikiRunbookInput{LastTestedOn: "next week"}),
			thunderdome.ErrWikiRunbookInvalid)
	})

	t.Run("is for the services of the wiki's owner, shown on both sides and only to those who can see them", func(t *testing.T) {
		id := page(teamWiki, "Payments queue is stuck")
		offered, err := pages.RunbookServices(ctx, teamWiki)
		require.NoError(t, err)
		require.Len(t, offered, 2)
		assert.Equal(t, "Checkout", offered[0].Name)
		assert.Equal(t, "/team/"+f.team+"/services/"+checkout, offered[0].Path)

		require.NoError(t, set(teamWiki, id, thunderdome.WikiRunbookInput{ServiceIDs: &[]string{payments, checkout}}))
		got, err := pages.GetRunbook(ctx, teamWiki, id)
		require.NoError(t, err)
		require.Len(t, got.Services, 2)
		assert.Equal(t, "Checkout", got.Services[0].Name)

		var linked bool
		require.NoError(t, d.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page
			WHERE service_id = $1 AND page_id = $2)`, checkout, id).Scan(&linked))
		assert.True(t, linked, "the service lists the page too")

		hidden, err := pages.GetRunbook(asOutsider, teamWiki, id)
		require.NoError(t, err)
		assert.Empty(t, hidden.Services, "services are only named to those in their owner")
		none, err := pages.RunbookServices(asOutsider, teamWiki)
		require.NoError(t, err)
		assert.Empty(t, none)

		// leaving the services out leaves them be, and what the editor can't see stays when they change the rest
		require.NoError(t, set(teamWiki, id, thunderdome.WikiRunbookInput{Severity: "sev1"}))
		got, err = pages.GetRunbook(ctx, teamWiki, id)
		require.NoError(t, err)
		assert.Len(t, got.Services, 2)
		require.NoError(t, set(teamWiki, id, thunderdome.WikiRunbookInput{ServiceIDs: &[]string{checkout}}))
		got, err = pages.GetRunbook(ctx, teamWiki, id)
		require.NoError(t, err)
		require.Len(t, got.Services, 1)
		assert.Equal(t, "Checkout", got.Services[0].Name)

		assert.ErrorIs(t, set(teamWiki, id, thunderdome.WikiRunbookInput{ServiceIDs: &[]string{elsewhere}}),
			thunderdome.ErrWikiRunbookInvalid, "a service of another owner")
	})

	t.Run("the service lists its runbooks with when they were tested", func(t *testing.T) {
		catalogSvc := &catalog.Service{DB: d.DB, Logger: d.Logger}
		id := page(teamWiki, "Checkout cache is cold")
		require.NoError(t, set(teamWiki, id, thunderdome.WikiRunbookInput{Severity: "sev3", LastTestedOn: ago(10),
			ServiceIDs: &[]string{checkout}}))
		plain := page(teamWiki, "Checkout notes")
		_, err := d.DB.Exec(`INSERT INTO thunderdome.catalog_service_wiki_page (service_id, page_id) VALUES ($1, $2)`,
			checkout, plain)
		require.NoError(t, err)

		detail, err := catalogSvc.GetService(ctx, thunderdome.CatalogScope{TeamID: f.team}, checkout,
			thunderdome.ItemViewer{UserID: author})
		require.NoError(t, err)
		require.Len(t, detail.Runbooks, 2, "the page that isn't a runbook is only one of its pages")
		assert.Len(t, detail.WikiPages, 3)
		var cold thunderdome.CatalogRunbook
		for _, runbook := range detail.Runbooks {
			if runbook.ID == id {
				cold = runbook
			}
		}
		assert.Equal(t, "sev3", cold.Severity)
		assert.Equal(t, ago(10), cold.LastTestedOn)
		assert.Equal(t, "/team/"+f.team, cold.WikiOwner)
	})

	t.Run("a project's wiki offers the services the project is linked to", func(t *testing.T) {
		before, err := pages.RunbookServices(ctx, projectWiki)
		require.NoError(t, err)
		assert.Empty(t, before)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.catalog_service_project (service_id, project_id) VALUES ($1, $2)`,
			checkout, f.teamProject)
		require.NoError(t, err)
		after, err := pages.RunbookServices(ctx, projectWiki)
		require.NoError(t, err)
		require.Len(t, after, 1)
		assert.Equal(t, "Checkout", after[0].Name)
	})

	t.Run("lists runbooks by service, label, severity and how long since they were tested", func(t *testing.T) {
		wikiID, err := pages.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: insert(`INSERT INTO thunderdome.team (name) VALUES ('list') RETURNING id`)})
		require.NoError(t, err)
		team := insert(`SELECT team_id FROM thunderdome.wiki WHERE id = $1`, wikiID)
		svc := service("Search", team)
		fresh, stale, never, plain := page(wikiID, "Fresh"), page(wikiID, "Stale"), page(wikiID, "Never"), page(wikiID, "Plain")
		require.NoError(t, set(wikiID, fresh, thunderdome.WikiRunbookInput{Severity: "sev1", LastTestedOn: today,
			ServiceIDs: &[]string{svc}}))
		require.NoError(t, set(wikiID, stale, thunderdome.WikiRunbookInput{Severity: "sev3", LastTestedOn: ago(200)}))
		require.NoError(t, set(wikiID, never, thunderdome.WikiRunbookInput{}))
		_ = plain

		titles := func(query thunderdome.WikiRunbookQuery) []string {
			rows, err := pages.RunbookList(ctx, wikiID, query)
			require.NoError(t, err)
			out := make([]string, 0, len(rows))
			for _, row := range rows {
				out = append(out, row.Title)
			}
			return out
		}
		assert.Equal(t, []string{"Never", "Stale", "Fresh"}, titles(thunderdome.WikiRunbookQuery{}),
			"the ones not tested the longest first, never tested being the longest")
		assert.Equal(t, []string{"Fresh"}, titles(thunderdome.WikiRunbookQuery{ServiceID: svc}))
		assert.Equal(t, []string{"Never", "Stale"}, titles(thunderdome.WikiRunbookQuery{ServiceID: "none"}))
		assert.Equal(t, []string{"Stale"}, titles(thunderdome.WikiRunbookQuery{Severity: "sev3"}))
		assert.Equal(t, []string{"Never", "Stale"}, titles(thunderdome.WikiRunbookQuery{UntestedDays: 90}),
			"the report of untested runbooks includes those never tested")
		assert.Equal(t, []string{"Never"}, titles(thunderdome.WikiRunbookQuery{UntestedDays: 365}))

		_, err = pages.RunbookList(ctx, wikiID, thunderdome.WikiRunbookQuery{Severity: "high"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiRunbookInvalid)

		rows, err := pages.RunbookList(ctx, wikiID, thunderdome.WikiRunbookQuery{ServiceID: svc})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, 0, rows[0].TestedDays)
		assert.Equal(t, "unverified", rows[0].Verification)
		require.Len(t, rows[0].Services, 1)
		assert.Equal(t, "Search", rows[0].Services[0].Name)
		never0, err := pages.RunbookList(ctx, wikiID, thunderdome.WikiRunbookQuery{UntestedDays: 365})
		require.NoError(t, err)
		assert.Equal(t, -1, never0[0].TestedDays)

		require.NoError(t, pages.SetPageVerification(ctx, wikiID, fresh, author, 30))
		rows, err = pages.RunbookList(ctx, wikiID, thunderdome.WikiRunbookQuery{ServiceID: svc})
		require.NoError(t, err)
		assert.Equal(t, "verified", rows[0].Verification, "staleness is the page's verification")
	})

	t.Run("an incident links the runbooks used, which the runbook lists in turn", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		in := thunderdome.ItemInput{Title: "Checkout is down", TypeID: findLookup(lookups.Types, "incident").ID}
		require.NoError(t, in.Normalize())
		incident, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)
		viewer := thunderdome.ItemViewer{UserID: author}
		update := func(input thunderdome.IncidentInput) (*thunderdome.Incident, error) {
			require.NoError(t, input.Normalize())
			return items.UpdateItemIncident(ctx, f.teamProject, incident.ID, author, viewer, input)
		}

		mine := page(projectWiki, "Roll back the release")
		require.NoError(t, pages.SetRunbook(ctx, projectWiki, mine, author, thunderdome.WikiRunbookInput{Severity: "sev2"}))
		forService := page(teamWiki, "Checkout is slow")
		require.NoError(t, set(teamWiki, forService, thunderdome.WikiRunbookInput{ServiceIDs: &[]string{checkout}}))
		unrelated := page(teamWiki, "Unrelated")
		require.NoError(t, set(teamWiki, unrelated, thunderdome.WikiRunbookInput{}))
		plain := page(projectWiki, "Just a page")

		options, err := items.ListIncidentRunbooks(ctx, f.teamProject, incident.ID, viewer)
		require.NoError(t, err)
		titles := make([]string, 0)
		for _, option := range options {
			titles = append(titles, option.Title)
		}
		assert.ElementsMatch(t, []string{"Roll back the release", "Checkout is slow", "Payments queue is stuck", "Checkout cache is cold"}, titles,
			"the project's wiki, and runbooks for the services the project is linked to")

		_, err = update(thunderdome.IncidentInput{ServiceIDs: &[]string{checkout}})
		require.NoError(t, err)
		options, err = items.ListIncidentRunbooks(ctx, f.teamProject, incident.ID, viewer)
		require.NoError(t, err)
		require.Len(t, options, 4)
		assert.True(t, options[0].ForServices, "those for the services it affects first")
		assert.Equal(t, "Checkout cache is cold", options[0].Title)
		assert.False(t, options[3].ForServices)
		assert.Equal(t, "Roll back the release", options[3].Title)

		updated, err := update(thunderdome.IncidentInput{RunbookIDs: &[]string{forService, mine}})
		require.NoError(t, err)
		require.Len(t, updated.Runbooks, 2)
		assert.Equal(t, "Checkout is slow", updated.Runbooks[0].Title, "by title")
		assert.Equal(t, "/team/"+f.team, updated.Runbooks[0].WikiOwner)
		assert.Equal(t, "/projects/"+f.teamProject, updated.Runbooks[1].WikiOwner)
		assert.Equal(t, "sev2", updated.Runbooks[1].Severity)

		_, err = update(thunderdome.IncidentInput{RunbookIDs: &[]string{plain}})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentRunbookInvalid, "a page that isn't a runbook")
		_, err = update(thunderdome.IncidentInput{RunbookIDs: &[]string{unrelated}})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentRunbookInvalid, "a runbook for nothing the project works on")

		got, err := pages.GetRunbook(ctx, projectWiki, mine)
		require.NoError(t, err)
		require.Len(t, got.Incidents, 1)
		assert.Equal(t, incident.ID, got.Incidents[0].ItemID)
		assert.Equal(t, incident.ItemKey, got.Incidents[0].Key)
		hidden, err := pages.GetRunbook(asOutsider, projectWiki, mine)
		require.NoError(t, err)
		assert.Empty(t, hidden.Incidents, "incidents are only named to those who can open the project")

		// taking a page's runbook away takes it off the incident, and the link comes back with it
		require.NoError(t, pages.RemoveRunbook(ctx, projectWiki, mine))
		read, err := items.GetItemIncident(ctx, f.teamProject, incident.ID, viewer)
		require.NoError(t, err)
		require.Len(t, read.Runbooks, 1)

		cleared, err := update(thunderdome.IncidentInput{RunbookIDs: &[]string{}})
		require.NoError(t, err)
		assert.Empty(t, cleared.Runbooks)
	})
}
