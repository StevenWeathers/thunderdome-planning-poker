package db_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWritingTheFieldsOfAnImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('fields') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLD', 'Fields', $1) RETURNING id`, teamID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, importer)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	var typeID string
	for _, entry := range lookups.Types {
		if entry.HierarchyLevel == thunderdome.ItemLevelStandard && !entry.Hidden {
			typeID = entry.ID
		}
	}
	require.NotEmpty(t, typeID)
	risk, err := items.CreateProjectCustomField(ctx, projectID, thunderdome.CustomFieldInput{
		Name: "Risk", Type: thunderdome.CustomFieldSelect, Options: []string{"Low", "High"},
	})
	require.NoError(t, err)
	cost, err := items.CreateProjectCustomField(ctx, projectID, thunderdome.CustomFieldInput{
		Name: "Cost", Type: thunderdome.CustomFieldNumber,
	})
	require.NoError(t, err)

	issue := func(key string, fields ...thunderdome.ImportField) thunderdome.ImportItem {
		return thunderdome.ImportItem{
			ID: "id-" + key, Key: key, Title: key, Type: "Story", Status: "Open", Labels: []string{}, Fields: fields,
		}
	}
	staged := []thunderdome.ImportItem{
		issue("FLD-1", thunderdome.ImportField{Name: "risk", Value: "high"}, thunderdome.ImportField{Name: "Cost", Value: "1,250.5"},
			thunderdome.ImportField{Name: "Skipped", Value: "left out"}),
		issue("FLD-2", thunderdome.ImportField{Name: "risk", Value: "Severe"}, thunderdome.ImportField{Name: "Cost", Value: "lots"}),
	}
	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "FLD",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, imp.ID, staged, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: len(staged)}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, thunderdome.ImportMapping{
		Types:    map[string]string{"Story": typeID},
		Statuses: map[string]string{"Open": lookups.Statuses[0].ID},
		Fields:   map[string]string{"risk": risk.ID, "Cost": cost.ID},
	}))

	runImport(t, imports, items, imp)

	valuesOf := func(source string) map[string]any {
		var raw []byte
		require.NoError(t, d.DB.QueryRow(
			`SELECT i.custom_fields FROM thunderdome.project_import_item ii
			JOIN thunderdome.project_item i ON i.id = ii.item_id WHERE ii.import_id = $1 AND ii.source_key = $2`,
			imp.ID, source).Scan(&raw))
		var values map[string]any
		require.NoError(t, json.Unmarshal(raw, &values))
		return values
	}

	t.Run("values are read as their field holds them", func(t *testing.T) {
		assert.Equal(t, map[string]any{risk.ID: "High", cost.ID: 1250.5}, valuesOf("FLD-1"))
	})
	t.Run("a value that doesn't suit is left out, and so is a field that was not mapped", func(t *testing.T) {
		assert.Empty(t, valuesOf("FLD-2"))
	})
}
