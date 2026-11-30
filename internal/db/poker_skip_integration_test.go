package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPokerSkipStory(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	userID := insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)
	newGame := func(t *testing.T) *thunderdome.Poker {
		t.Helper()
		game, err := games.CreateGame(ctx, userID, "integration", scaleID, []string{"1"},
			[]*thunderdome.Story{{Name: "first"}, {Name: "second"}}, false, "ceil", "", "", false, "", thunderdome.PokerVoteTimer{})
		require.NoError(t, err)

		return game
	}

	t.Run("only the skipped story is marked", func(t *testing.T) {
		game := newGame(t)
		storyID := game.Stories[0].ID
		_, err := games.ActivateStoryVoting(game.ID, storyID)
		require.NoError(t, err)

		stories, err := games.SkipStory(game.ID, storyID)
		require.NoError(t, err)

		assert.True(t, stories[0].Skipped)
		assert.False(t, stories[0].Active)
		assert.False(t, stories[1].Skipped, "other stories are untouched")
		updated, err := games.GetGameByID(game.ID, userID)
		require.NoError(t, err)
		assert.Empty(t, updated.ActiveStoryID)
		assert.True(t, updated.VotingLocked)
	})

	t.Run("a story from another game cannot be skipped", func(t *testing.T) {
		game, other := newGame(t), newGame(t)
		_, err := games.ActivateStoryVoting(game.ID, game.Stories[0].ID)
		require.NoError(t, err)

		_, err = games.SkipStory(game.ID, other.Stories[0].ID)

		assert.Error(t, err)
		assert.True(t, games.GetStories(game.ID, userID)[0].Active, "the live story keeps voting")
		assert.False(t, games.GetStories(other.ID, userID)[0].Skipped)
	})
}
