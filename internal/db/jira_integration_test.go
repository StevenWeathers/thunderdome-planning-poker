package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/jira"
)

func TestJiraInstanceTokens(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	instances := &jira.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "integration-test-key"}
	userID := insertUser(t, d)

	created, err := instances.CreateInstance(ctx, userID, "https://example.com", "a@example.com", "first", true)
	require.NoError(t, err)
	assert.Empty(t, created.AccessToken)
	assert.True(t, created.JiraDataCenter)

	updated, err := instances.UpdateInstance(ctx, userID, created.ID, "https://example.org", "a@example.com", "second")
	require.NoError(t, err)
	assert.Empty(t, updated.AccessToken)
	assert.True(t, updated.JiraDataCenter)

	list, err := instances.FindInstancesByUserID(ctx, userID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Empty(t, list[0].AccessToken)
	assert.Equal(t, "https://example.org", list[0].Host)

	// only the one made to call Jira with reads the token, which is stored encrypted
	used, err := instances.GetInstanceByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "second", used.AccessToken)
	var stored string
	require.NoError(t, d.DB.QueryRow(`SELECT secret FROM thunderdome.integration_connection WHERE id = $1`, created.ID).
		Scan(&stored))
	assert.NotContains(t, stored, "second")
}
