package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/jira"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const connectionKey = "integration-test-key"

func TestJiraInstancesBecomeConnections(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	userID := insertUser(t, d)
	token, err := db.Encrypt("old-token", connectionKey)
	require.NoError(t, err)

	// as an instance was before the upgrade
	require.NoError(t, goose.DownTo(d.DB, "migrations", 20261207120000))
	id := insertID(t, d, `INSERT INTO thunderdome.jira_instance (user_id, host, client_mail, access_token, jira_data_center)
		VALUES ($1, 'https://jira.example.com', 'a@example.com', $2, true) RETURNING id`, userID, token)
	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	connections := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	conn, err := connections.GetConnection(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, userID, conn.UserID)
	assert.Equal(t, thunderdome.ProviderJiraDataCenter, conn.Provider)
	assert.Equal(t, "https://jira.example.com", conn.BaseURL)
	assert.Equal(t, "https://jira.example.com", conn.APIURL)
	assert.Equal(t, "a@example.com", conn.Account)
	assert.Equal(t, thunderdome.ConnectionStatusOK, conn.Status)

	instances := &jira.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	instance, err := instances.GetInstanceByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "old-token", instance.AccessToken)
	assert.True(t, instance.JiraDataCenter)

	// and back again
	require.NoError(t, goose.DownTo(d.DB, "migrations", 20261207120000))
	var stored string
	require.NoError(t, d.DB.QueryRow(`SELECT access_token FROM thunderdome.jira_instance WHERE id = $1`, id).Scan(&stored))
	assert.Equal(t, token, stored)
}

func TestConnections(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	connections := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID, otherID := insertUser(t, d), insertUser(t, d)
	expires := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)

	has, err := connections.HasConnections(ctx)
	require.NoError(t, err)
	assert.False(t, has)

	created, err := connections.CreateConnection(ctx, thunderdome.Connection{
		UserID: userID, Provider: thunderdome.ProviderJiraCloud, AuthType: thunderdome.ConnectionAuthToken,
		Name: "Work", BaseURL: "https://a.atlassian.net", APIURL: "https://a.atlassian.net", Account: "a@example.com",
		ExpiresAt: &expires,
	}, thunderdome.ConnectionSecret{Token: "first-token"})
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ConnectionStatusOK, created.Status)
	assert.True(t, expires.Equal(*created.ExpiresAt))

	var stored string
	require.NoError(t, d.DB.QueryRow(`SELECT secret FROM thunderdome.integration_connection WHERE id = $1`, created.ID).
		Scan(&stored))
	assert.NotContains(t, stored, "first-token")

	require.NoError(t, connections.RecordFailure(ctx, created.ID, "CONNECTION_UNAUTHORIZED", true))
	require.NoError(t, connections.RecordFailure(ctx, created.ID, "CONNECTION_FAILED", false))
	conn, err := connections.GetConnection(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ConnectionStatusReconnect, conn.Status, "a later failure doesn't clear it")
	assert.Equal(t, "CONNECTION_FAILED", conn.LastError)

	// another user can't change or remove it
	_, err = connections.ReplaceSecret(ctx, otherID, created.ID, thunderdome.ConnectionSecret{Token: "x"}, nil)
	assert.ErrorIs(t, err, thunderdome.ErrConnectionNotFound)
	assert.ErrorIs(t, connections.DeleteConnection(ctx, otherID, created.ID), thunderdome.ErrConnectionNotFound)

	replaced, err := connections.ReplaceSecret(ctx, userID, created.ID, thunderdome.ConnectionSecret{Token: "second-token"}, nil)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ConnectionStatusOK, replaced.Status)
	assert.Empty(t, replaced.LastError)
	assert.Nil(t, replaced.ExpiresAt)
	secret, err := connections.GetSecret(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "second-token", secret.Token)

	require.NoError(t, connections.RecordUse(ctx, created.ID, "test"))
	list, err := connections.ListConnections(ctx, userID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "test", list[0].LastUsedFor)
	assert.NotNil(t, list[0].LastUsedAt)

	// a changed key asks for the token again
	rekeyed := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "another"}
	_, err = rekeyed.GetSecret(ctx, created.ID)
	assert.ErrorIs(t, err, thunderdome.ErrConnectionReconnectRequired)
	instance, err := (&jira.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "another"}).GetInstanceByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ConnectionStatusReconnect, instance.Status)
	assert.Empty(t, instance.AccessToken)

	// deleting the user removes their connections
	_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, userID)
	require.NoError(t, err)
	_, err = connections.GetConnection(ctx, created.ID)
	assert.ErrorIs(t, err, thunderdome.ErrConnectionNotFound)
}
