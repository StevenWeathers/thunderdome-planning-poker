package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectImportStaging(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('imports') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('IMP', 'Imports', $1) RETURNING id`, teamID)
	otherProject := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('OTH', 'Other', $1) RETURNING id`, teamID)
	connection, err := imports.CreateConnection(ctx, thunderdome.Connection{
		UserID: userID, Provider: thunderdome.ProviderJiraCloud, AuthType: thunderdome.ConnectionAuthToken, Name: "Work",
		BaseURL: "https://a.atlassian.net", APIURL: "https://a.atlassian.net",
	}, thunderdome.ConnectionSecret{Token: "t"})
	require.NoError(t, err)

	start := func(project string) (thunderdome.ProjectImport, error) {
		return imports.CreateImport(ctx, thunderdome.ProjectImport{
			ProjectID: project, UserID: userID, ConnectionID: connection.ID, Provider: connection.Provider,
			BaseURL: connection.BaseURL, ContainerKey: "ABC",
		})
	}
	item := func(key string) thunderdome.ImportItem {
		return thunderdome.ImportItem{Key: key, Title: "Title " + key, DescriptionHTML: "<p>" + key + "</p>", Labels: []string{}}
	}

	imp, err := start(projectID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportStateScanning, imp.State)

	// a project has one import at a time, another project is free to have its own
	_, err = start(projectID)
	assert.ErrorIs(t, err, thunderdome.ErrImportActive)
	_, err = start(otherProject)
	require.NoError(t, err)

	// it is only found through its own project
	_, err = imports.GetImport(ctx, otherProject, imp.ID)
	assert.ErrorIs(t, err, thunderdome.ErrImportNotFound)

	// claimed once, and not again until the claim has run out
	claimed, ok, err := imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, 1, claimed.Attempts)
	assert.Equal(t, "ABC", claimed.ContainerKey)
	claimedAgain, ok, err := imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok, "the other project's import")
	assert.NotEqual(t, claimed.ID, claimedAgain.ID)
	_, ok, err = imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	assert.False(t, ok)

	// a page read twice is stored once, and a page starts the attempts afresh
	total, err := imports.AddScanned(ctx, claimed.ID, []thunderdome.ImportItem{item("ABC-1"), item("ABC-2")}, "next")
	require.NoError(t, err)
	assert.Equal(t, 2, total)
	total, err = imports.AddScanned(ctx, claimed.ID, []thunderdome.ImportItem{item("ABC-2"), item("ABC-3")}, "last")
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	reread, err := imports.GetImport(ctx, projectID, claimed.ID)
	require.NoError(t, err)
	assert.Equal(t, "last", reread.Cursor)
	assert.Equal(t, 3, reread.Scanned)
	assert.Zero(t, reread.Attempts)

	// the summary reads the issues in the order found, without their descriptions
	scanned, err := imports.ScannedForSummary(ctx, claimed.ID)
	require.NoError(t, err)
	require.Len(t, scanned, 3)
	assert.Equal(t, "ABC-1", scanned[0].Key)
	assert.Equal(t, "ABC-3", scanned[2].Key)
	assert.Empty(t, scanned[0].DescriptionHTML)
	var description string
	require.NoError(t, d.DB.QueryRow(
		`SELECT data->>'descriptionHtml' FROM thunderdome.project_import_item WHERE import_id = $1 AND source_key = 'ABC-1'`,
		claimed.ID).Scan(&description))
	assert.Equal(t, "<p>ABC-1</p>", description)

	require.NoError(t, imports.FinishScan(ctx, claimed.ID, thunderdome.ImportSummary{Total: 3}))
	ready, err := imports.GetImport(ctx, projectID, claimed.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportStateReady, ready.State)
	require.NotNil(t, ready.Summary)
	assert.Equal(t, 3, ready.Summary.Total)

	// a ready import still holds the project, until it is cancelled, which drops what was staged
	_, err = start(projectID)
	assert.ErrorIs(t, err, thunderdome.ErrImportActive)
	require.NoError(t, imports.CancelImport(ctx, projectID, claimed.ID))
	assert.ErrorIs(t, imports.CancelImport(ctx, projectID, claimed.ID), thunderdome.ErrImportState)
	assert.ErrorIs(t, imports.CancelImport(ctx, otherProject, claimed.ID), thunderdome.ErrImportNotFound)
	var staged int
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.project_import_item WHERE import_id = $1`, claimed.ID).Scan(&staged))
	assert.Zero(t, staged)
	_, err = start(projectID)
	require.NoError(t, err)

	// a page that arrives after the import was cancelled is not kept
	_, err = imports.AddScanned(ctx, claimed.ID, []thunderdome.ImportItem{item("ABC-9")}, "")
	assert.ErrorIs(t, err, thunderdome.ErrImportState)

	// deleting the project takes its imports with it
	_, err = d.DB.Exec(`DELETE FROM thunderdome.project WHERE id = $1`, projectID)
	require.NoError(t, err)
	_, err = imports.GetImport(ctx, projectID, claimed.ID)
	assert.ErrorIs(t, err, thunderdome.ErrImportNotFound)
}

func TestProjectImportFailureAndRelease(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('imports') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('IMP', 'Imports', $1) RETURNING id`, teamID)
	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: userID, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)

	_, ok, err := imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	// released to wait, it isn't claimed until then
	require.NoError(t, imports.ReleaseImport(ctx, imp.ID, time.Hour))
	_, ok, err = imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	assert.False(t, ok)
	require.NoError(t, imports.ReleaseImport(ctx, imp.ID, 0))
	_, ok, err = imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	assert.True(t, ok)

	require.NoError(t, imports.FailImport(ctx, imp.ID, thunderdome.ImportReasonUnauthorized))
	failed, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportStateFailed, failed.State)
	assert.Equal(t, thunderdome.ImportReasonUnauthorized, failed.Reason)
	// a failed import frees the project for another try
	_, err = imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: userID, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
}

func TestCurrentProjectImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('current') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CUR', 'Current', $1) RETURNING id`, teamID)
	start := func() thunderdome.ProjectImport {
		imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
			ProjectID: projectID, UserID: userID, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
			ContainerKey: "ABC",
		})
		require.NoError(t, err)
		return imp
	}

	_, err := imports.CurrentImport(ctx, projectID)
	assert.ErrorIs(t, err, thunderdome.ErrImportNotFound)

	first := start()
	require.NoError(t, imports.CancelImport(ctx, projectID, first.ID))
	cancelled, err := imports.CurrentImport(ctx, projectID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, cancelled.ID, "the latest that ended, when nothing is going")
	assert.Equal(t, thunderdome.ImportStateCancelled, cancelled.State)

	second := start()
	require.NoError(t, imports.FailImport(ctx, second.ID, thunderdome.ImportReasonFailed))
	third := start()
	current, err := imports.CurrentImport(ctx, projectID)
	require.NoError(t, err)
	assert.Equal(t, third.ID, current.ID, "the one going comes before those that ended")
}

func TestProjectImportFromFile(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('file imports') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FIL', 'Files', $1) RETURNING id`, teamID)
	items := []thunderdome.ImportItem{
		{ID: "1", Key: "FIL-1", Title: "One", Labels: []string{}},
		{ID: "2", Key: "FIL-2", Title: "Two", Labels: []string{}},
	}
	staged := func() (thunderdome.ProjectImport, error) {
		return imports.CreateStagedImport(ctx, thunderdome.ProjectImport{
			ProjectID: projectID, UserID: userID, Provider: thunderdome.ImportProviderCSV,
		}, items, thunderdome.ImportSummary{Total: 2})
	}

	imp, err := staged()
	require.NoError(t, err)
	// it is ready to be looked at, without a connection, and nothing is left for a worker to read
	assert.Equal(t, thunderdome.ImportStateReady, imp.State)
	assert.Empty(t, imp.ConnectionID)
	assert.Equal(t, 2, imp.Scanned)
	require.NotNil(t, imp.Summary)
	assert.Equal(t, 2, imp.Summary.Total)
	_, claimed, err := imports.ClaimImport(ctx, time.Minute)
	require.NoError(t, err)
	assert.False(t, claimed)

	read, err := imports.ScannedForSummary(ctx, imp.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"FIL-1", "FIL-2"}, []string{read[0].Key, read[1].Key})

	// a project has one import at a time, and a refused one leaves nothing behind
	_, err = staged()
	assert.ErrorIs(t, err, thunderdome.ErrImportActive)
	var count int
	require.NoError(t, d.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM thunderdome.project_import WHERE project_id = $1`,
		projectID).Scan(&count))
	assert.Equal(t, 1, count)

	require.NoError(t, imports.CancelImport(ctx, projectID, imp.ID))
	_, err = staged()
	assert.NoError(t, err)
}
