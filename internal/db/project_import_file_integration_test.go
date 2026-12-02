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

// Issues read from a file are written as work items by the same code as those read from a tool, with no connection
func TestWritingAnImportFromAFile(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('file writing') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLW', 'File writing', $1) RETURNING id`, teamID)

	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	atLevel := func(level int) string {
		for _, entry := range lookups.Types {
			if entry.HierarchyLevel == level && !entry.Hidden {
				return entry.ID
			}
		}
		t.Fatalf("no type at level %d", level)
		return ""
	}
	// everything the files use is matched to something, and nobody is matched to a user
	mapping := func(types ...string) thunderdome.ImportMapping {
		m := thunderdome.ImportMapping{
			Types: map[string]string{}, Statuses: map[string]string{}, Priorities: map[string]string{}, People: map[string]string{},
		}
		for _, name := range types {
			m.Types[name] = atLevel(1)
		}
		m.Types["Sub-task"] = atLevel(2)
		for _, name := range []string{"Open", "In Progress", "Done"} {
			m.Statuses[name] = lookups.Statuses[0].ID
		}
		for _, name := range []string{"High", "Medium"} {
			m.Priorities[name] = lookups.Priorities[0].ID
		}

		return m
	}
	start := func(provider string, parsed []thunderdome.ImportItem, m thunderdome.ImportMapping) thunderdome.ProjectImport {
		imp, err := imports.CreateStagedImport(ctx, thunderdome.ProjectImport{
			ProjectID: projectID, UserID: importer, Provider: provider,
		}, parsed, integrationsvc.Summarize(parsed, false))
		require.NoError(t, err)
		require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, m))
		runImport(t, imports, items, imp)

		return imp
	}
	count := func() (n int) {
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1`, projectID).Scan(&n))
		return n
	}

	xmlData, err := os.ReadFile("../integration/importfile/testdata/jira.xml")
	require.NoError(t, err)
	parsed, err := importfile.ParseJiraXML(xmlData)
	require.NoError(t, err)

	imp := start(thunderdome.ImportProviderJiraXML, parsed, mapping("Story", "Task"))

	done, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportStateDone, done.State)
	assert.Equal(t, thunderdome.ImportProgress{Created: 3}, *done.Progress)
	assert.Equal(t, 3, count())

	var title, description, reporter, assignee, reference, link string
	var comments int
	require.NoError(t, d.DB.QueryRow(
		`SELECT title, description, imported_reporter, imported_assignee, external_reference_id, external_reference_link
		FROM thunderdome.project_item WHERE project_id = $1 AND external_reference_id = 'PRJ-12'`, projectID,
	).Scan(&title, &description, &reporter, &assignee, &reference, &link))
	assert.Equal(t, "Sign in with a magic link", title)
	assert.Contains(t, description, "Let people")
	assert.Equal(t, "Grace Hopper", reporter)
	assert.Equal(t, "Ada Lovelace", assignee)
	assert.Equal(t, "https://jira.example.com/browse/PRJ-12", link)
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.project_item_comment c JOIN thunderdome.project_item i ON i.id = c.item_id
		WHERE i.project_id = $1 AND i.external_reference_id = 'PRJ-12'`, projectID).Scan(&comments))
	assert.Equal(t, 2, comments)
	var parent string
	require.NoError(t, d.DB.QueryRow(
		`SELECT p.external_reference_id FROM thunderdome.project_item i JOIN thunderdome.project_item p ON p.id = i.parent_id
		WHERE i.project_id = $1 AND i.external_reference_id = 'PRJ-13'`, projectID).Scan(&parent))
	assert.Equal(t, "PRJ-12", parent)

	// the same export again adds nothing, as with an import from a tool
	start(thunderdome.ImportProviderJiraXML, parsed, mapping("Story", "Task"))
	assert.Equal(t, 3, count())

	// rows of a CSV file without keys are all new, however often it is imported
	csv, err := importfile.ParseCSV([]byte("title,type,status\nOne,Story,Open\nTwo,Story,Open\n"))
	require.NoError(t, err)
	start(thunderdome.ImportProviderCSV, csv, mapping("Story"))
	assert.Equal(t, 5, count())
	csv, err = importfile.ParseCSV([]byte("title,type,status\nOne,Story,Open\nTwo,Story,Open\n"))
	require.NoError(t, err)
	start(thunderdome.ImportProviderCSV, csv, mapping("Story"))
	assert.Equal(t, 7, count())
}
