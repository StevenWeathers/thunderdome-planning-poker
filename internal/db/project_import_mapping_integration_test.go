package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSavingAnImportMapping(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('mapping') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('MAP', 'Mapping', $1) RETURNING id`, teamID)
	otherProject := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('OTH', 'Other', $1) RETURNING id`, teamID)
	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: userID, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
	mapping := thunderdome.ImportMapping{
		Types: map[string]string{"Task": "type-1"}, Statuses: map[string]string{}, Priorities: map[string]string{"High": ""},
		People: map[string]string{"a": userID},
	}

	// only once the issues are read
	assert.ErrorIs(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping), thunderdome.ErrImportState)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: 1}))

	assert.ErrorIs(t, imports.SaveImportMapping(ctx, otherProject, imp.ID, mapping), thunderdome.ErrImportNotFound)
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))

	saved, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	require.NotNil(t, saved.Mapping)
	assert.Equal(t, mapping, *saved.Mapping)

	// the latest choice replaces the one before
	mapping.Types["Task"] = "type-2"
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))
	saved, err = imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	assert.Equal(t, "type-2", saved.Mapping.Types["Task"])
}

func TestMatchingPeopleByVerifiedEmail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('people') RETURNING id`)
	otherTeam := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('elsewhere') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PPL', 'People', $1) RETURNING id`, teamID)

	person := func(email string, verified bool, team string) string {
		id := insertID(t, d,
			`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ($1, $2, 'REGISTERED', $3) RETURNING id`,
			email, email, verified)
		if team != "" {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, team, id)
			require.NoError(t, err)
		}
		return id
	}
	ada := person("ada@example.com", true, teamID)
	person("unverified@example.com", false, teamID)
	person("outsider@example.com", true, otherTeam)
	person("nobody@example.com", true, "")

	found, err := items.AssignableUsersByEmail(ctx, projectID, []string{
		"Ada@Example.com", "unverified@example.com", "outsider@example.com", "nobody@example.com", "unknown@example.com",
	})

	require.NoError(t, err)
	// the match ignores case, and only those verified and with access to the project are found
	assert.Equal(t, map[string]string{"ada@example.com": ada}, found)

	found, err = items.AssignableUsersByEmail(ctx, projectID, nil)
	require.NoError(t, err)
	assert.Empty(t, found)
}
