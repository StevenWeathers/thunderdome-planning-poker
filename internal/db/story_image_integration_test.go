package db_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestImportedStoryImages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	jobs := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	gameID := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Images') RETURNING id`)
	otherGame := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Other') RETURNING id`)
	connection, err := jobs.CreateConnection(ctx, thunderdome.Connection{
		UserID: userID, Provider: thunderdome.ProviderJiraCloud, AuthType: thunderdome.ConnectionAuthToken, Name: "Work",
		BaseURL: "https://a.atlassian.net", APIURL: "https://a.atlassian.net",
	}, thunderdome.ConnectionSecret{Token: "t"})
	require.NoError(t, err)

	source := func(id string, images *thunderdome.StoryImageCopy) thunderdome.ImportedStory {
		return thunderdome.ImportedStory{
			Name: "Story " + id, Description: `<p>See <a href="https://a.atlassian.net/s.png">shot</a></p>`, Images: images,
			Source: thunderdome.ExternalRef{
				Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ExternalID: id,
				ExternalKey: "ABC-" + id, URL: "https://a.atlassian.net/browse/ABC-" + id,
			},
		}
	}
	require.NoError(t, games.AddImportedStories(ctx, gameID, userID, []thunderdome.ImportedStory{
		source("1", &thunderdome.StoryImageCopy{
			UserID: userID, ConnectionID: connection.ID, HTML: `<img src="https://a.atlassian.net/s.png" alt="shot">`,
		}),
		source("2", nil),
	}))
	stories := games.GetStories(gameID, userID)
	require.Len(t, stories, 2)

	// a story that wants its images copied has the job queued with it, the other doesn't
	var jobsQueued int
	var payload string
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*), COALESCE(MAX(payload::text), '') FROM thunderdome.integration_job WHERE kind = $1 AND poker_story_id = $2`,
		thunderdome.JobKindStoryImages, stories[0].ID).Scan(&jobsQueued, &payload))
	assert.Equal(t, 1, jobsQueued)
	assert.Contains(t, payload, `"expected"`)
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.integration_job WHERE poker_story_id = $1`, stories[1].ID).Scan(&jobsQueued))
	assert.Zero(t, jobsQueued)

	pixel, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
	require.NoError(t, err)
	image, err := thunderdome.NewProjectImage(pixel)
	require.NoError(t, err)

	first, err := games.StoreImportedImage(ctx, gameID, stories[0].ID, "https://a.atlassian.net/s.png", image)
	require.NoError(t, err)
	again, err := games.StoreImportedImage(ctx, gameID, stories[0].ID, "https://a.atlassian.net/s.png", image)
	require.NoError(t, err)
	assert.Equal(t, first, again, "the same source is kept once")

	// an image can only be stored for a story of the game
	_, err = games.StoreImportedImage(ctx, otherGame, stories[0].ID, "https://a.atlassian.net/x.png", image)
	assert.ErrorIs(t, err, thunderdome.ErrIssueTargetNotFound)

	got, err := games.GetImportedImage(ctx, gameID, first)
	require.NoError(t, err)
	assert.Equal(t, "image/png", got.ContentType)
	assert.Equal(t, pixel, got.Data)
	_, err = games.GetImportedImage(ctx, otherGame, first)
	assert.ErrorIs(t, err, thunderdome.ErrImageNotFound, "only through its own game")

	// a game takes only so much
	_, err = d.DB.Exec(`UPDATE thunderdome.poker_imported_image SET size = $2 WHERE id = $1`,
		first, thunderdome.StoryImagesMaxGameBytes-1)
	require.NoError(t, err)
	_, err = games.StoreImportedImage(ctx, gameID, stories[0].ID, "https://a.atlassian.net/more.png", image)
	assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)

	// the description is only replaced while it is the one the story was made with
	expected := stories[0].Description
	applied, err := games.ReplaceImportedDescription(ctx, gameID, stories[0].ID, "<p>edited</p>",
		`<img src="/api/battles/`+gameID+`/images/`+first+`">`)
	require.NoError(t, err)
	assert.False(t, applied)
	applied, err = games.ReplaceImportedDescription(ctx, gameID, stories[0].ID, expected,
		`<p><img src="/api/battles/`+gameID+`/images/`+first+`" alt="shot" onerror="x()"><script>y()</script></p>`)
	require.NoError(t, err)
	assert.True(t, applied)
	stories = games.GetStories(gameID, userID)
	assert.Equal(t, `<p><img src="/api/battles/`+gameID+`/images/`+first+`" alt="shot"></p>`, stories[0].Description)

	// images go with their story
	_, err = d.DB.Exec(`DELETE FROM thunderdome.poker_story WHERE id = $1`, stories[0].ID)
	require.NoError(t, err)
	_, err = games.GetImportedImage(ctx, gameID, first)
	assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
}
