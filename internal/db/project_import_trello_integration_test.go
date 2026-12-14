package db_test

import (
	"context"
	"os"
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

func TestWritingATrelloImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('trello writing') RETURNING id`)

	data, err := os.ReadFile("../integration/importfile/testdata/trello.json")
	require.NoError(t, err)

	// a number goes to a number field, a choice to a list, and a field left out isn't imported
	fields := map[string]map[string]string{}
	project := func(key string) string {
		id := insertID(t, d,
			`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, 'Trello writing', $2) RETURNING id`,
			key, teamID)
		cost, err := items.CreateProjectCustomField(ctx, id, thunderdome.CustomFieldInput{
			Name: "Cost", Type: thunderdome.CustomFieldNumber,
		})
		require.NoError(t, err)
		risk, err := items.CreateProjectCustomField(ctx, id, thunderdome.CustomFieldInput{
			Name: "Risk", Type: thunderdome.CustomFieldSelect, Options: []string{"Low", "High"},
		})
		require.NoError(t, err)
		fields[id] = map[string]string{"Cost": cost.ID, "Risk": risk.ID}

		return id
	}

	importInto := func(projectID string, archived bool) thunderdome.ProjectImport {
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)
		board, parsed, err := importfile.ParseTrelloJSON(data)
		require.NoError(t, err)
		imp, err := imports.CreateStagedImport(ctx, thunderdome.ProjectImport{
			ProjectID: projectID, UserID: importer, Provider: thunderdome.ImportProviderTrello,
			BaseURL: thunderdome.ImportTrelloBaseURL, ContainerKey: board,
		}, parsed, integrationsvc.Summarize(parsed, false))
		require.NoError(t, err)
		mapping := thunderdome.ImportMapping{
			Types: map[string]string{}, Statuses: map[string]string{}, IncludeArchived: archived,
		}
		for _, entry := range lookups.Types {
			if entry.HierarchyLevel == thunderdome.ItemLevelStandard && !entry.Hidden {
				mapping.Types["Card"] = entry.ID
				break
			}
		}
		for _, name := range []string{"Ideas", "Doing", "Done", "Old"} {
			mapping.Statuses[name] = lookups.Statuses[0].ID
		}
		mapping.Fields = fields[projectID]
		require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))
		runImport(t, imports, items, imp)

		done, err := imports.GetImport(ctx, projectID, imp.ID)
		require.NoError(t, err)

		return done
	}
	count := func(query string, args ...any) (n int) {
		require.NoError(t, d.DB.QueryRow(query, args...).Scan(&n))
		return n
	}

	projectID := project("TRW")
	done := importInto(projectID, true)
	assert.Equal(t, thunderdome.ImportStateDone, done.State)
	assert.Equal(t, thunderdome.ImportProgress{Created: 4}, *done.Progress)

	var itemID, key, assignee, start, end string
	var total, checked int
	require.NoError(t, d.DB.QueryRow(
		`SELECT id, item_key, imported_assignee, to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD'),
			checklist_total, checklist_done
		FROM thunderdome.project_item WHERE project_id = $1 AND external_reference_id = '#12'`, projectID,
	).Scan(&itemID, &key, &assignee, &start, &end, &total, &checked))
	assert.Equal(t, "TRW-12", key)
	assert.Equal(t, 1, count(
		`SELECT COUNT(*) FROM thunderdome.project_item i WHERE i.id = $1
		AND (SELECT COUNT(*) FROM jsonb_each_text(i.custom_fields) WHERE value IN ('1250.5', 'High')) = 2
		AND (SELECT COUNT(*) FROM jsonb_object_keys(i.custom_fields)) = 2`, itemID))
	assert.Equal(t, "Ada Lovelace, Grace Hopper", assignee)
	assert.Equal(t, "2026-01-05", start)
	assert.Equal(t, "2026-01-09", end)
	assert.Equal(t, 3, total)
	assert.Equal(t, 1, checked)
	assert.Equal(t, 3, count(`SELECT COUNT(*) FROM thunderdome.project_item_checklist_entry WHERE item_id = $1`, itemID))
	assert.Equal(t, 2, count(`SELECT COUNT(*) FROM thunderdome.project_item_web_link WHERE item_id = $1`, itemID))
	assert.Equal(t, 2, count(`SELECT COUNT(*) FROM thunderdome.project_item_comment WHERE item_id = $1`, itemID))

	// a card's place in its list gives the rank, whatever its number is
	assert.Equal(t, 1, count(
		`SELECT COUNT(*) FROM thunderdome.project_item a JOIN thunderdome.project_item b ON b.project_id = a.project_id
		WHERE a.project_id = $1 AND a.external_reference_id = '#12' AND b.external_reference_id = '#7'
			AND a.rank < b.rank`, projectID))
	assert.Equal(t, 2, count(
		`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1 AND archived_at IS NOT NULL`, projectID))

	// the same board again adds only what is new
	again := importInto(projectID, true)
	assert.Equal(t, thunderdome.ImportProgress{Skipped: 4}, *again.Progress)

	// archived cards can be left out
	other := project("TRX")
	left := importInto(other, false)
	assert.Equal(t, thunderdome.ImportProgress{Created: 2}, *left.Progress)
	assert.Equal(t, 0, count(
		`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1 AND archived_at IS NOT NULL`, other))
}
