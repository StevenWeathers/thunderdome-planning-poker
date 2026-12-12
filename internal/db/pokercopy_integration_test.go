package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCopyGame(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	owner := insertUser(t, d)
	outsider := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, owner)
	require.NoError(t, err)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	source, err := games.TeamCreateGame(ctx, teamID, owner, "Sprint 1", scaleID, []string{"1", "2", "3"},
		[]*thunderdome.Story{
			{Name: "pointed", Description: "a"},
			{Name: "skipped", Description: "b", AcceptanceCriteria: "c", Link: "https://example.com", ReferenceID: "X-1", Type: "bug", Priority: 2},
			{Name: "open"},
		}, true, "floor", "join", "lead", true, thunderdome.PokerVotingModeAsync,
		thunderdome.PokerVoteTimer{VoteTimeLimitSec: 90, VoteTimeAutoEnd: true})
	require.NoError(t, err)

	_, err = d.DB.Exec(`UPDATE thunderdome.poker_story SET points = '3', votes = '[{"userId":"x"}]' WHERE id = $1`, source.Stories[0].ID)
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.poker_story SET skipped = true WHERE id = $1`, source.Stories[1].ID)
	require.NoError(t, err)
	projectID := insertID(t, d, `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CPY', 'Copy', $1) RETURNING id`, teamID)
	imageID := insertID(t, d, `INSERT INTO thunderdome.project_image (project_id, content_type, size, data) VALUES ($1, 'image/png', 1, 'x') RETURNING id`, projectID)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.poker_story_image (story_id, image_id) VALUES ($1, $2)`, source.Stories[1].ID, imageID)
	require.NoError(t, err)

	t.Run("unpointed stories only", func(t *testing.T) {
		got, err := games.CopyGame(ctx, source.ID, owner, "Sprint 2", false)
		require.NoError(t, err)

		assert.NotEqual(t, source.ID, got.ID)
		assert.Equal(t, "Sprint 2", got.Name)
		assert.Equal(t, []string{"1", "2", "3"}, got.PointValuesAllowed)
		assert.Equal(t, "floor", got.PointAverageRounding)
		assert.True(t, got.AutoFinishVoting)
		assert.True(t, got.HideVoterIdentity)
		assert.Equal(t, thunderdome.PokerVotingModeAsync, got.VotingMode)
		require.NotNil(t, got.AsyncPhase)
		assert.Equal(t, thunderdome.PokerAsyncPhaseSetup, *got.AsyncPhase)
		assert.Equal(t, 90, got.VoteTimeLimitSec)
		assert.Equal(t, teamID, got.TeamID)
		assert.Equal(t, []string{owner}, got.Facilitators)
		assert.Empty(t, got.JoinCode)
		assert.Empty(t, got.FacilitatorCode)

		require.Len(t, got.Stories, 2)
		assert.Equal(t, "skipped", got.Stories[0].Name)
		assert.Equal(t, "open", got.Stories[1].Name)
		assert.Equal(t, "c", got.Stories[0].AcceptanceCriteria)
		assert.Equal(t, "X-1", got.Stories[0].ReferenceID)
		assert.EqualValues(t, 2, got.Stories[0].Priority)
		assert.False(t, got.Stories[0].Skipped)
		assert.Empty(t, got.Stories[0].Votes)

		var images int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.poker_story_image WHERE story_id = $1 AND image_id = $2`,
			got.Stories[0].ID, imageID).Scan(&images))
		assert.Equal(t, 1, images)
	})

	t.Run("all stories", func(t *testing.T) {
		got, err := games.CopyGame(ctx, source.ID, owner, "Sprint 2", true)
		require.NoError(t, err)

		require.Len(t, got.Stories, 3)
		assert.Equal(t, "pointed", got.Stories[0].Name)
		assert.Empty(t, got.Stories[0].Points)
	})

	t.Run("a user outside the team", func(t *testing.T) {
		got, err := games.CopyGame(ctx, source.ID, outsider, "Mine", false)
		require.NoError(t, err)

		assert.Empty(t, got.TeamID)
	})

	t.Run("no such game", func(t *testing.T) {
		_, err := games.CopyGame(ctx, "00000000-0000-0000-0000-000000000000", owner, "x", false)
		assert.Error(t, err)
	})
}
