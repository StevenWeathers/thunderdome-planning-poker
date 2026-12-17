package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestIncidents(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	pages := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	viewer := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	outsider := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, viewer.UserID)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	incidentType := findLookup(lookups.Types, "incident")
	require.NotNil(t, incidentType)
	assert.True(t, incidentType.IsIncident)
	for _, key := range []string{"investigating", "mitigated", "resolved"} {
		assert.NotNil(t, findLookup(lookups.Statuses, key), key)
	}

	create := func(typeKey string, title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, typeKey).ID}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, viewer.UserID, in)
		require.NoError(t, err)

		return item
	}
	move := func(item *thunderdome.Item, statusKey string) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, viewer.UserID,
			findLookup(lookups.Statuses, statusKey).ID, "", ""))
	}
	get := func(item *thunderdome.Item) *thunderdome.Incident {
		incident, err := items.GetItemIncident(ctx, f.teamProject, item.ID, viewer)
		require.NoError(t, err)

		return incident
	}
	// One fixed instant, so a second ticking over mid-test can't skew exact durations.
	base := time.Now().UTC().Truncate(time.Second)
	ago := func(hours int) time.Time {
		return base.Add(-time.Duration(hours) * time.Hour)
	}
	set := func(item *thunderdome.Item, input thunderdome.IncidentInput) (*thunderdome.Incident, error) {
		require.NoError(t, input.Normalize())

		return items.UpdateItemIncident(ctx, f.teamProject, item.ID, viewer.UserID, viewer, input)
	}

	incident := create("incident", "Checkout is down")
	task := create("task", "Not an incident")

	t.Run("incidents are numbered with their own prefix and start as being investigated", func(t *testing.T) {
		assert.Regexp(t, `^INC-\d+$`, incident.ItemKey)
		assert.Equal(t, findLookup(lookups.Statuses, "investigating").ID, incident.StatusID)

		read := get(incident)
		assert.Equal(t, thunderdome.IncidentDefaultSeverity, read.Severity)
		assert.Nil(t, read.ResolvedAt)
		assert.Nil(t, read.TimeToResolveSeconds)
		assert.Empty(t, read.Services)

		_, err := items.GetItemIncident(ctx, f.teamProject, task.ID, viewer)
		assert.ErrorIs(t, err, thunderdome.ErrIncidentNotFound)
		bad := thunderdome.IncidentInput{Severity: new(string)}
		assert.ErrorIs(t, bad.Normalize(), thunderdome.ErrIncidentInvalid, "sev1 to sev4 are the choices")
	})

	t.Run("keeps the severity, times and lead", func(t *testing.T) {
		severity := thunderdome.IncidentSeverity1
		started, detected := ago(5), ago(4)
		updated, err := set(incident, thunderdome.IncidentInput{
			Severity: &severity, StartedAt: &started, DetectedAt: &detected, LeadID: &viewer.UserID,
		})
		require.NoError(t, err)

		assert.Equal(t, severity, updated.Severity)
		assert.Equal(t, viewer.UserID, *updated.LeadID)
		assert.NotEmpty(t, updated.LeadName)
		assert.Equal(t, int64(3600), updated.TimeToDetectSeconds)

		after := ago(6)
		_, err = set(incident, thunderdome.IncidentInput{DetectedAt: &after})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentInvalid, "it is noticed after it began")
		_, err = set(incident, thunderdome.IncidentInput{LeadID: &outsider.UserID})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentInvalid, "the lead is in the project")
	})

	t.Run("is resolved when its status is done and open when it moves back", func(t *testing.T) {
		move(incident, "mitigated")
		assert.Nil(t, get(incident).ResolvedAt)

		move(incident, "resolved")
		resolved := get(incident)
		require.NotNil(t, resolved.ResolvedAt)
		require.NotNil(t, resolved.TimeToResolveSeconds)
		assert.InDelta(t, 4*3600, *resolved.TimeToResolveSeconds, 5, "it took four hours from the detection")

		move(incident, "investigating")
		reopened := get(incident)
		assert.Nil(t, reopened.ResolvedAt)
		assert.Nil(t, reopened.TimeToResolveSeconds)

		move(incident, "resolved")
		fixed := ago(1)
		by, err := set(incident, thunderdome.IncidentInput{ResolvedAt: &fixed})
		require.NoError(t, err)
		assert.Equal(t, int64(3*3600), *by.TimeToResolveSeconds)

		tooEarly := ago(9)
		_, err = set(incident, thunderdome.IncidentInput{ResolvedAt: &tooEarly})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentInvalid, "it is resolved after it was noticed")
	})

	t.Run("keeps the timeline in order of when things happened", func(t *testing.T) {
		later, err := items.AddIncidentEvent(ctx, f.teamProject, incident.ID, viewer.UserID,
			thunderdome.IncidentEventInput{OccurredAt: ago(2), Note: "Rolled back the release"})
		require.NoError(t, err)
		earlier, err := items.AddIncidentEvent(ctx, f.teamProject, incident.ID, viewer.UserID,
			thunderdome.IncidentEventInput{OccurredAt: ago(4), Note: "Paged the on call"})
		require.NoError(t, err)

		events, err := items.ListIncidentEvents(ctx, f.teamProject, incident.ID)
		require.NoError(t, err)
		require.Len(t, events, 2)
		assert.Equal(t, earlier.ID, events[0].ID)
		assert.Equal(t, later.ID, events[1].ID)
		assert.NotEmpty(t, events[0].CreatedByName)

		note := "Rolled back the 4.2 release"
		changed, err := items.UpdateIncidentEvent(ctx, f.teamProject, incident.ID, later.ID,
			thunderdome.IncidentEventPatch{Note: &note})
		require.NoError(t, err)
		assert.Equal(t, note, changed.Note)

		_, err = items.UpdateIncidentEvent(ctx, f.teamProject, incident.ID, "00000000-0000-0000-0000-000000000000",
			thunderdome.IncidentEventPatch{Note: &note})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentEventNotFound)

		_, err = items.AddIncidentEvent(ctx, f.teamProject, task.ID, viewer.UserID,
			thunderdome.IncidentEventInput{OccurredAt: ago(1), Note: "Not an incident"})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentNotFound)

		require.NoError(t, items.DeleteIncidentEvent(ctx, f.teamProject, incident.ID, earlier.ID))
		assert.ErrorIs(t, items.DeleteIncidentEvent(ctx, f.teamProject, incident.ID, earlier.ID),
			thunderdome.ErrIncidentEventNotFound)
	})

	t.Run("names the services it affects among those of the project", func(t *testing.T) {
		checkout := insert(`INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ('Checkout', $1) RETURNING id`, f.team)
		payments := insert(`INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ('Payments', $1) RETURNING id`, f.team)
		elsewhere := insert(`INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ('Elsewhere', $1) RETURNING id`, f.team)
		for _, id := range []string{checkout, payments} {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.catalog_service_project (service_id, project_id) VALUES ($1, $2)`,
				id, f.teamProject)
			require.NoError(t, err)
		}

		choices, err := items.ListIncidentServices(ctx, f.teamProject, viewer)
		require.NoError(t, err)
		require.Len(t, choices, 2)
		assert.Equal(t, "Checkout", choices[0].Name)
		none, err := items.ListIncidentServices(ctx, f.teamProject, outsider)
		require.NoError(t, err)
		assert.Empty(t, none, "services are only offered to those in their owner")

		updated, err := set(incident, thunderdome.IncidentInput{ServiceIDs: &[]string{checkout, payments}})
		require.NoError(t, err)
		require.Len(t, updated.Services, 2)

		_, err = set(incident, thunderdome.IncidentInput{ServiceIDs: &[]string{elsewhere}})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentInvalid, "the project is not linked to it")

		updated, err = set(incident, thunderdome.IncidentInput{ServiceIDs: &[]string{checkout}})
		require.NoError(t, err)
		require.Len(t, updated.Services, 1)
		assert.Equal(t, "Checkout", updated.Services[0].Name)

		hidden, err := items.GetItemIncident(ctx, f.teamProject, incident.ID, outsider)
		require.NoError(t, err)
		assert.Empty(t, hidden.Services, "services are only named to those in their owner")
	})

	t.Run("links the postmortem page of the project's wiki", func(t *testing.T) {
		wikiID, err := pages.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
		require.NoError(t, err)
		pageID, err := pages.CreatePage(ctx, wikiID, viewer.UserID, nil, thunderdome.WikiPageInput{
			Title: "Postmortem: Checkout is down", Format: thunderdome.WikiFormatMarkdown,
			Markdown: "# Postmortem\n\n" + incident.ItemKey,
		})
		require.NoError(t, err)
		otherWiki, err := pages.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.deptProject})
		require.NoError(t, err)
		otherPage, err := pages.CreatePage(ctx, otherWiki, viewer.UserID, nil, thunderdome.WikiPageInput{
			Title: "Another project", Format: thunderdome.WikiFormatMarkdown, Markdown: "x",
		})
		require.NoError(t, err)

		updated, err := set(incident, thunderdome.IncidentInput{PostmortemPageID: &pageID})
		require.NoError(t, err)
		require.NotNil(t, updated.Postmortem)
		assert.Equal(t, pageID, updated.Postmortem.ID)

		_, err = set(incident, thunderdome.IncidentInput{PostmortemPageID: &otherPage})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentPostmortemInvalid)

		named, err := pages.ItemPages(ctx, f.teamProject, incident.ID, viewer.UserID)
		require.NoError(t, err)
		require.Len(t, named, 1, "the page that names the incident is found from it")
		assert.Equal(t, pageID, named[0].ID)

		none := ""
		updated, err = set(incident, thunderdome.IncidentInput{PostmortemPageID: &none})
		require.NoError(t, err)
		assert.Nil(t, updated.Postmortem)
	})

	t.Run("makes work items from the postmortem", func(t *testing.T) {
		action, err := items.CreateIncidentAction(ctx, f.teamProject, incident.ID, viewer.UserID, viewer,
			thunderdome.IncidentActionInput{Title: "Add a canary to checkout deploys"})
		require.NoError(t, err)
		assert.Equal(t, "Add a canary to checkout deploys", action.Item.Title)
		assert.NotRegexp(t, `^INC-`, action.Item.ItemKey)

		listed, err := items.ListIncidentActions(ctx, f.teamProject, incident.ID, viewer)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, action.Item.ID, listed[0].Item.ID)

		_, err = items.CreateIncidentAction(ctx, f.teamProject, task.ID, viewer.UserID, viewer,
			thunderdome.IncidentActionInput{Title: "Nope"})
		assert.ErrorIs(t, err, thunderdome.ErrIncidentNotFound)
	})

	t.Run("reports by severity, month and repeat service", func(t *testing.T) {
		second := create("incident", "Search is slow")
		third := create("incident", "Checkout errors again")
		sev2 := thunderdome.IncidentSeverity2
		started, detected := ago(24*30), ago(24*30-1)
		_, err := set(second, thunderdome.IncidentInput{Severity: &sev2, StartedAt: &started, DetectedAt: &detected})
		require.NoError(t, err)
		move(second, "resolved")
		checkout := insert(`SELECT id FROM thunderdome.catalog_service WHERE name = 'Checkout' AND team_id = $1`, f.team)
		_, err = set(third, thunderdome.IncidentInput{ServiceIDs: &[]string{checkout}})
		require.NoError(t, err)
		_, err = set(incident, thunderdome.IncidentInput{ServiceIDs: &[]string{checkout}})
		require.NoError(t, err)

		report, err := items.GetIncidentReport(ctx, f.teamProject, 90, viewer)
		require.NoError(t, err)
		assert.Equal(t, 3, report.Total)
		assert.Equal(t, 2, report.Resolved)
		assert.Equal(t, 1, report.Open)
		require.Len(t, report.BySeverity, 4, "every severity is given")
		assert.Equal(t, thunderdome.IncidentSeverity1, report.BySeverity[0].Severity)
		assert.Equal(t, 1, report.BySeverity[0].Count)
		assert.Equal(t, 1, report.BySeverity[1].Count)
		assert.Equal(t, 1, report.BySeverity[2].Count)
		assert.Zero(t, report.BySeverity[3].Count)
		assert.Nil(t, report.BySeverity[3].MeanTimeToResolveSeconds)
		require.NotNil(t, report.MeanTimeToResolveSeconds)
		assert.NotEmpty(t, report.ByMonth)
		require.Len(t, report.RepeatServices, 1)
		assert.Equal(t, "Checkout", report.RepeatServices[0].Name)
		assert.Equal(t, 2, report.RepeatServices[0].Count)
		require.Len(t, report.Incidents, 3)
		assert.True(t, report.Incidents[0].DetectedAt.After(report.Incidents[2].DetectedAt) ||
			report.Incidents[0].DetectedAt.Equal(report.Incidents[2].DetectedAt))

		short, err := items.GetIncidentReport(ctx, f.teamProject, 7, viewer)
		require.NoError(t, err)
		assert.Equal(t, 2, short.Total, "the incident detected a month ago is out of the week")

		hidden, err := items.GetIncidentReport(ctx, f.teamProject, 90, outsider)
		require.NoError(t, err)
		assert.Empty(t, hidden.RepeatServices, "services are only named to those in their owner")

		_, err = items.GetIncidentReport(ctx, "00000000-0000-0000-0000-000000000000", 90, viewer)
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	})
}
