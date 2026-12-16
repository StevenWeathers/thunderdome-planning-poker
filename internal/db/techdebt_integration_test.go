package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	integrationsvc "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTechDebt(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	userID := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	standard := findLookup(lookups.Types, "task")
	require.NotNil(t, standard)
	done := findLookup(lookups.Statuses, "done")
	require.NotNil(t, done)

	create := func(title string, debt bool, impact string, effort string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: standard.ID, TechDebt: debt, DebtImpact: impact, DebtEffort: effort,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, userID, in)
		require.NoError(t, err)

		return item
	}

	t.Run("an item is created flagged and rated", func(t *testing.T) {
		item := create("Replace the legacy parser", true, "high", "medium")
		assert.True(t, item.TechDebt)
		assert.Equal(t, "high", item.DebtImpact)
		assert.Equal(t, "medium", item.DebtEffort)
		assert.NotNil(t, item.TechDebtAt)
	})

	t.Run("ratings of work that isn't debt are dropped", func(t *testing.T) {
		item := create("A plain task", false, "high", "low")
		assert.False(t, item.TechDebt)
		assert.Empty(t, item.DebtImpact)
		assert.Empty(t, item.DebtEffort)
		assert.Nil(t, item.TechDebtAt)
	})

	t.Run("patching flags and unflags, keeping when it was flagged", func(t *testing.T) {
		item := create("Patched", false, "", "")
		yes, no, rating := true, false, "low"

		flagged, err := items.PatchItem(ctx, f.teamProject, item.ID, thunderdome.ItemPatch{
			TechDebt: &yes, DebtImpact: &rating, ActorID: userID,
		})
		require.NoError(t, err)
		assert.True(t, flagged.TechDebt)
		assert.Equal(t, "low", flagged.DebtImpact)
		require.NotNil(t, flagged.TechDebtAt)

		renamed := "Patched again"
		again, err := items.PatchItem(ctx, f.teamProject, item.ID, thunderdome.ItemPatch{Title: &renamed, ActorID: userID})
		require.NoError(t, err)
		assert.True(t, again.TechDebt)
		assert.True(t, flagged.TechDebtAt.Equal(*again.TechDebtAt), "saving something else keeps the flagged date")

		cleared, err := items.PatchItem(ctx, f.teamProject, item.ID, thunderdome.ItemPatch{TechDebt: &no, ActorID: userID})
		require.NoError(t, err)
		assert.False(t, cleared.TechDebt)
		assert.Empty(t, cleared.DebtImpact)
		assert.Nil(t, cleared.TechDebtAt)

		history, _, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 50, 0)
		require.NoError(t, err)
		fields := make([]string, 0)
		for _, entry := range history {
			fields = append(fields, entry.Field)
		}
		assert.Contains(t, fields, thunderdome.ItemHistoryTechDebt)
		assert.Contains(t, fields, thunderdome.ItemHistoryDebtImpact)
	})

	t.Run("a bad rating is refused", func(t *testing.T) {
		in := thunderdome.ItemInput{Title: "Bad", TypeID: standard.ID, TechDebt: true, DebtImpact: "huge"}
		assert.ErrorIs(t, in.Normalize(), thunderdome.ErrItemInvalid)
	})

	t.Run("bulk change flags several items", func(t *testing.T) {
		first, second := create("Bulk one", false, "", ""), create("Bulk two", false, "", "")
		yes, rating := true, "medium"
		require.NoError(t, items.ChangeItems(ctx, f.teamProject, []string{first.ID, second.ID}, thunderdome.ItemBulkChange{
			TechDebt: &yes, DebtEffort: &rating, ActorID: userID,
		}))
		for _, id := range []string{first.ID, second.ID} {
			item, err := items.GetItem(ctx, f.teamProject, id)
			require.NoError(t, err)
			assert.True(t, item.TechDebt)
			assert.Equal(t, "medium", item.DebtEffort)
		}
	})

	t.Run("the list filters by tech debt", func(t *testing.T) {
		listed, total, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{TechDebt: true}, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, len(listed), total)
		assert.NotEmpty(t, listed)
		for _, item := range listed {
			assert.True(t, item.TechDebt, item.Title)
		}
	})

	t.Run("the report counts delivered work and the open backlog", func(t *testing.T) {
		g := newProjectFixture(insert)
		debt := create2(t, items, g.teamProject, userID, standard.ID, "Old debt", true)
		plain := create2(t, items, g.teamProject, userID, standard.ID, "Open plain", false)
		shipped := create2(t, items, g.teamProject, userID, standard.ID, "Shipped debt", true)
		shippedPlain := create2(t, items, g.teamProject, userID, standard.ID, "Shipped plain", false)
		require.NoError(t, items.MoveItem(ctx, g.teamProject, shipped.ID, userID, done.ID, "", ""))
		require.NoError(t, items.MoveItem(ctx, g.teamProject, shippedPlain.ID, userID, done.ID, "", ""))
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET tech_debt_at = NOW() - INTERVAL '45 days' WHERE id = $1`,
			debt.ID)
		require.NoError(t, err)

		report, err := items.GetTechDebtReport(ctx, g.teamProject, thunderdome.TechDebtReportFilter{Months: 6})
		require.NoError(t, err)

		assert.Equal(t, thunderdome.TechDebtShare{Total: 2, Debt: 1}, report.Completed)
		assert.Equal(t, thunderdome.TechDebtShare{Total: 2, Debt: 1}, report.Backlog)
		require.Len(t, report.Months, 6)
		last := report.Months[5]
		assert.Equal(t, thunderdome.TechDebtShare{Total: 2, Debt: 1}, last.Completed)
		assert.Equal(t, report.Backlog, last.Backlog)
		assert.Equal(t, thunderdome.TechDebtShare{}, report.Months[0].Completed)
		assert.Equal(t, 45, report.OldestAgeDays)
		var aged int
		for _, bucket := range report.Ages {
			aged += bucket.Items
			if bucket.FromDays == 30 {
				assert.Equal(t, 1, bucket.Items)
			}
		}
		assert.Equal(t, 1, aged)
		require.Len(t, report.Open, 1)
		assert.Equal(t, debt.ItemKey, report.Open[0].ItemKey)
		assert.Equal(t, 45, report.Open[0].AgeDays)
		assert.NotNil(t, plain)
		assert.NotNil(t, report.Sprints)
	})

	t.Run("an intake form can ask whether the item is tech debt", func(t *testing.T) {
		in := thunderdome.ItemTemplateInput{
			Name: "Debt", TypeID: standard.ID, IsForm: true,
			FormFields: []string{thunderdome.ItemFormFieldTechDebt},
		}
		require.NoError(t, in.Normalize())
		template, err := items.CreateItemTemplate(ctx, f.teamProject, in)
		require.NoError(t, err)

		made, err := items.SubmitItemForm(ctx, f.teamProject, template.ID, userID,
			thunderdome.ItemFormSubmission{Title: "From a form"})
		require.NoError(t, err)
		assert.False(t, made.TechDebt, "a form that asks has the person answer, and they didn't")

		made, err = items.SubmitItemForm(ctx, f.teamProject, template.ID, userID,
			thunderdome.ItemFormSubmission{Title: "From a form", TechDebt: true})
		require.NoError(t, err)
		assert.True(t, made.TechDebt)
	})
}

func create2(t *testing.T, items *workitem.Service, projectID string, userID string, typeID string, title string,
	debt bool,
) *thunderdome.Item {
	t.Helper()
	in := thunderdome.ItemInput{Title: title, TypeID: typeID, TechDebt: debt}
	require.NoError(t, in.Normalize())
	item, err := items.CreateItem(context.Background(), projectID, userID, in)
	require.NoError(t, err)

	return item
}

// A CSV column flags an imported issue as tech debt, with its ratings
func TestImportingTechDebt(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('debt import') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('DBT', 'Debt import', $1) RETURNING id`, teamID)
	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)

	parsed, err := importfile.ParseCSV([]byte("Title,Type,Status,Tech Debt,Debt Impact,Debt Effort\n" +
		"Replace the parser,Task,Open,yes,high,medium\nPlain work,Task,Open,,,\n"))
	require.NoError(t, err)
	mapping := thunderdome.ImportMapping{
		Types:      map[string]string{"Task": findLookup(lookups.Types, "task").ID},
		Statuses:   map[string]string{"Open": lookups.Statuses[0].ID},
		Priorities: map[string]string{},
		People:     map[string]string{},
	}
	imp, err := imports.CreateStagedImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ImportProviderCSV,
	}, parsed, integrationsvc.Summarize(parsed, false))
	require.NoError(t, err)
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))
	runImport(t, imports, items, imp)

	var debt bool
	var impact, effort string
	var flagged bool
	require.NoError(t, d.DB.QueryRow(
		`SELECT tech_debt, debt_impact, debt_effort, tech_debt_at IS NOT NULL FROM thunderdome.project_item
		WHERE project_id = $1 AND title = 'Replace the parser'`, projectID,
	).Scan(&debt, &impact, &effort, &flagged))
	assert.True(t, debt)
	assert.Equal(t, "high", impact)
	assert.Equal(t, "medium", effort)
	assert.True(t, flagged)

	require.NoError(t, d.DB.QueryRow(
		`SELECT tech_debt FROM thunderdome.project_item WHERE project_id = $1 AND title = 'Plain work'`, projectID,
	).Scan(&debt))
	assert.False(t, debt)
}
