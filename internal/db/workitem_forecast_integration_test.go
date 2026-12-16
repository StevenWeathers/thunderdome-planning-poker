package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemForecast(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	create := func(title string, labels ...string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, "story").ID, Labels: labels, ActorID: author,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, project, author, in)
		require.NoError(t, err)

		return item
	}
	period := thunderdome.ReportFilter{Days: 30}
	forecast := func(input thunderdome.ForecastInput) *thunderdome.Forecast {
		result, err := items.GetForecast(ctx, project, input)
		require.NoError(t, err)

		return result
	}

	empty := forecast(thunderdome.ForecastInput{ReportFilter: period})
	assert.Equal(t, 0, empty.SampleDays)
	assert.Empty(t, empty.Levels)

	// two are finished on every one of the six days before today, one of them labeled
	for range 6 {
		for _, item := range []*thunderdome.Item{create("plain"), create("labeled", "api")} {
			require.NoError(t, items.MoveItem(ctx, project, item.ID, author,
				findLookup(lookups.Statuses, "done").ID, "", ""))
		}
		for _, query := range []string{
			`UPDATE thunderdome.project_item_history SET created_at = created_at - interval '1 day'`,
			`UPDATE thunderdome.project_item SET created_at = created_at - interval '1 day'`,
		} {
			_, err := d.DB.Exec(query)
			require.NoError(t, err)
		}
	}
	release, err := items.CreateRelease(ctx, project, author, thunderdome.ReleaseInput{Name: "1.0"})
	require.NoError(t, err)
	var open []*thunderdome.Item
	for range 4 {
		open = append(open, create("open", "api"))
	}
	create("open too")
	require.NoError(t, items.SetItemsRelease(ctx, project, author, []string{open[0].ID, open[1].ID}, release.ID, false, true))
	var today time.Time
	require.NoError(t, d.DB.QueryRow(`SELECT NOW()`).Scan(&today))
	date := func(ahead int) string { return today.UTC().AddDate(0, 0, ahead).Format(time.DateOnly) }

	tests := []struct {
		name     string
		input    thunderdome.ForecastInput
		finished int
		items    int
		level    thunderdome.ForecastLevel
	}{
		{"the open items", thunderdome.ForecastInput{ReportFilter: period}, 12, 5,
			thunderdome.ForecastLevel{Confidence: 85, Date: date(3), Items: 5}},
		{"a number of items", thunderdome.ForecastInput{ReportFilter: period, Items: 20}, 12, 20,
			thunderdome.ForecastLevel{Confidence: 85, Date: date(10), Items: 20}},
		{"the items of a release", thunderdome.ForecastInput{ReportFilter: period, ReleaseID: release.ID}, 12, 2,
			thunderdome.ForecastLevel{Confidence: 85, Date: date(1), Items: 2}},
		{"by a date", thunderdome.ForecastInput{ReportFilter: period, Date: date(7)}, 12, 0,
			thunderdome.ForecastLevel{Confidence: 85, Date: date(7), Items: 14}},
		{"a label, ignoring case", thunderdome.ForecastInput{
			ReportFilter: thunderdome.ReportFilter{Days: 30, Label: "API"},
		}, 6, 4, thunderdome.ForecastLevel{Confidence: 85, Date: date(4), Items: 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := forecast(tt.input)
			assert.Equal(t, 6, result.SampleDays, "only the days since the project has history")
			assert.Equal(t, tt.finished, result.Finished)
			assert.Equal(t, tt.items, result.Items)
			require.Len(t, result.Levels, 4)
			assert.Equal(t, tt.level, *result.Levels[2])
		})
	}

	t.Run("too little was finished to say", func(t *testing.T) {
		bugs := forecast(thunderdome.ForecastInput{ReportFilter: thunderdome.ReportFilter{
			Days: 30, TypeID: findLookup(lookups.Types, "bug").ID,
		}, Items: 5})
		assert.Equal(t, 0, bugs.Finished)
		assert.Empty(t, bugs.Levels)
	})

	t.Run("refuses a day that isn't ahead, and a release of another project", func(t *testing.T) {
		for _, day := range []string{date(0), date(thunderdome.ForecastMaxDays + 1)} {
			_, err := items.GetForecast(ctx, project, thunderdome.ForecastInput{ReportFilter: period, Date: day})
			assert.ErrorIs(t, err, thunderdome.ErrForecastInvalid)
		}
		_, err := items.GetForecast(ctx, f.soloProject, thunderdome.ForecastInput{ReportFilter: period, ReleaseID: release.ID})
		assert.ErrorIs(t, err, thunderdome.ErrReleaseNotFound)
	})

	t.Run("the other reports take a label too", func(t *testing.T) {
		labeled := thunderdome.ReportFilter{Days: 30, Label: "API"}
		times, err := items.ListCycleTimes(ctx, project, labeled)
		require.NoError(t, err)
		assert.Len(t, times, 6)
		flow, err := items.GetCumulativeFlow(ctx, project, labeled, 0)
		require.NoError(t, err)
		last := flow.Days[len(flow.Days)-1]
		assert.Equal(t, thunderdome.FlowDay{Date: date(0), ToDo: 4, Done: 6}, *last)
		created, err := items.GetCreatedResolved(ctx, project, labeled, 0)
		require.NoError(t, err)
		assert.Equal(t, 4, created.Days[len(created.Days)-1].Created)
		assert.Equal(t, 1, created.Days[len(created.Days)-2].Resolved)
	})
}
