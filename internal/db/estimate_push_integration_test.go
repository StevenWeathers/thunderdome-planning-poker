package db_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestEstimateJobs(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	games := &poker.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	userID := insertUser(t, d)
	gameID := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Refine') RETURNING id`)
	otherGame := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Other') RETURNING id`)
	require.NoError(t, games.AddImportedStories(ctx, gameID, userID, []thunderdome.ImportedStory{{
		Name: "First", Source: thunderdome.ExternalRef{
			Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ContainerKey: "ABC",
			ExternalID: "10001", ExternalKey: "ABC-1", URL: "https://a.atlassian.net/browse/ABC-1",
		},
	}}))
	storyID := games.GetStories(gameID, userID)[0].ID
	conn, err := store.CreateConnection(ctx, thunderdome.Connection{
		UserID: userID, Provider: thunderdome.ProviderJiraCloud, AuthType: thunderdome.ConnectionAuthToken, Name: "Work",
		BaseURL: "https://a.atlassian.net", APIURL: "https://a.atlassian.net",
	}, thunderdome.ConnectionSecret{Token: "t"})
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ConnectionAccessRead, conn.Access, "read only unless allowed")
	conn, err = store.SetAccess(ctx, userID, conn.ID, thunderdome.ConnectionAccessWrite)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ConnectionAccessWrite, conn.Access)

	enabled, err := store.SendEstimates(ctx, gameID)
	require.NoError(t, err)
	assert.False(t, enabled, "off until turned on")
	require.NoError(t, store.SetSendEstimates(ctx, gameID, true))

	// a story is only found through its own game
	_, _, err = store.EstimateSource(ctx, otherGame, storyID)
	assert.ErrorIs(t, err, thunderdome.ErrEstimateStoryNotLinked)
	_, ref, err := store.EstimateSource(ctx, gameID, storyID)
	require.NoError(t, err)
	assert.Equal(t, "10001", ref.ExternalID)

	field, err := store.EstimateField(ctx, gameID, ref)
	require.NoError(t, err)
	assert.Empty(t, field)
	require.NoError(t, store.SetEstimateField(ctx, gameID, ref, "customfield_1"))
	require.NoError(t, store.SetEstimateField(ctx, gameID, ref, "customfield_2"))
	field, err = store.EstimateField(ctx, gameID, ref)
	require.NoError(t, err)
	assert.Equal(t, "customfield_2", field)

	job := func(value string) thunderdome.Job {
		return thunderdome.Job{
			Kind: thunderdome.JobKindEstimate, StoryID: storyID, UserID: userID, ConnectionID: conn.ID,
			Payload: json.RawMessage(`{"pokerId":"` + gameID + `","value":"` + value + `"}`), State: thunderdome.JobStatePending,
		}
	}
	require.NoError(t, store.Enqueue(ctx, job("3")))
	require.NoError(t, store.Enqueue(ctx, job("5")))

	claimed, ok, err := store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	assert.JSONEq(t, `{"pokerId":"`+gameID+`","value":"5"}`, string(claimed.Payload), "only the latest is sent")
	assert.Equal(t, 1, claimed.Attempts)
	_, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	assert.False(t, ok, "another instance can't take a leased job")

	// asked again while being sent: not sent alongside, and not marked done by the older run
	require.NoError(t, store.Enqueue(ctx, job("8")))
	_, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	assert.False(t, ok)
	require.NoError(t, store.Finish(ctx, claimed, thunderdome.JobStateSent, "", "", 0))
	claimed, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	assert.JSONEq(t, `{"pokerId":"`+gameID+`","value":"8"}`, string(claimed.Payload))

	// an abandoned run is picked up once its lease ends
	_, err = d.DB.Exec(`UPDATE thunderdome.integration_job SET lease_until = NOW() - interval '1 second'`)
	require.NoError(t, err)
	claimed, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, 2, claimed.Attempts)

	// a retry waits
	require.NoError(t, store.Finish(ctx, claimed, thunderdome.JobStatePending, "", "", time.Hour))
	_, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	assert.False(t, ok)

	// a newer request that has nothing to send with stays skipped when the older run ends
	require.NoError(t, store.Enqueue(ctx, job("13")))
	claimed, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	unsendable := job("20")
	unsendable.ConnectionID, unsendable.State, unsendable.Reason = "", thunderdome.JobStateSkipped, thunderdome.SendReasonNoConnection
	require.NoError(t, store.Enqueue(ctx, unsendable))
	require.NoError(t, store.Finish(ctx, claimed, thunderdome.JobStateSent, "", "", 0))

	estimates, err := store.GameEstimates(ctx, gameID)
	require.NoError(t, err)
	require.Len(t, estimates, 1)
	assert.Equal(t, thunderdome.JobStateSkipped, estimates[0].State)
	assert.Equal(t, thunderdome.SendReasonNoConnection, estimates[0].Reason)
	assert.Equal(t, "20", estimates[0].Value)
	assert.Equal(t, "ABC-1", estimates[0].ExternalKey)

	// removing the connection leaves the job without one
	require.NoError(t, store.Enqueue(ctx, job("21")))
	require.NoError(t, store.DeleteConnection(ctx, userID, conn.ID))
	claimed, ok, err = store.Claim(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Empty(t, claimed.ConnectionID)
}
