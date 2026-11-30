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

func TestPokerVoting(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	voterID := insertUser(t, d)
	otherID := insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	// newStory creates a game with a single story that is open for voting
	newStory := func(t *testing.T) (string, string) {
		t.Helper()
		game, err := games.CreateGame(ctx, voterID, "integration", scaleID, []string{"1", "2"},
			[]*thunderdome.Story{{Name: "story"}}, false, "ceil", "", "", false, "", thunderdome.PokerVoteTimer{})
		require.NoError(t, err)
		storyID := game.Stories[0].ID
		_, err = games.ActivateStoryVoting(game.ID, storyID)
		require.NoError(t, err)

		return game.ID, storyID
	}
	// votes returns the stored votes keyed by user ID
	votes := func(t *testing.T, gameID string, storyID string) map[string]string {
		t.Helper()
		_, err := games.EndStoryVoting(gameID, storyID)
		require.NoError(t, err)
		result := map[string]string{}
		for _, v := range games.GetStories(gameID, "")[0].Votes {
			result[v.UserID] = v.VoteValue
		}

		return result
	}

	t.Run("a vote can be cast and changed", func(t *testing.T) {
		gameID, storyID := newStory(t)

		for _, v := range []struct{ userID, value string }{{voterID, "1"}, {otherID, "1"}, {voterID, "2"}} {
			_, _, err := games.SetVote(gameID, v.userID, storyID, v.value)
			require.NoError(t, err)
		}

		assert.Equal(t, map[string]string{voterID: "2", otherID: "1"}, votes(t, gameID, storyID))
	})

	t.Run("a crafted value cannot vote for someone else", func(t *testing.T) {
		gameID, storyID := newStory(t)

		_, _, err := games.SetVote(gameID, voterID, storyID, `1"},{"warriorId":"`+otherID+`","vote":"2`)

		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)
		assert.Empty(t, votes(t, gameID, storyID))
	})

	t.Run("a vote can be retracted while voting is open", func(t *testing.T) {
		gameID, storyID := newStory(t)
		_, _, err := games.SetVote(gameID, voterID, storyID, "1")
		require.NoError(t, err)

		_, err = games.RetractVote(gameID, voterID, storyID)

		require.NoError(t, err)
		assert.Empty(t, votes(t, gameID, storyID))
	})

	closed := []struct {
		name  string
		close func(gameID string, storyID string) error
	}{
		{"voting has ended", func(gameID string, storyID string) error {
			_, err := games.EndStoryVoting(gameID, storyID)
			return err
		}},
		{"the story was skipped", func(gameID string, storyID string) error {
			_, err := games.SkipStory(gameID, storyID)
			return err
		}},
		{"the game has ended", func(gameID string, _ string) error {
			_, _, err := games.EndGame(ctx, gameID, "Completed")
			return err
		}},
	}
	for _, tt := range closed {
		t.Run("votes cannot change after "+tt.name, func(t *testing.T) {
			gameID, storyID := newStory(t)
			_, _, err := games.SetVote(gameID, voterID, storyID, "1")
			require.NoError(t, err)
			require.NoError(t, tt.close(gameID, storyID))

			_, _, err = games.SetVote(gameID, voterID, storyID, "2")
			assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)
			_, err = games.RetractVote(gameID, voterID, storyID)
			assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)

			assert.Equal(t, map[string]string{voterID: "1"}, votes(t, gameID, storyID))
		})
	}

	t.Run("a story in another game cannot be voted on", func(t *testing.T) {
		gameID, _ := newStory(t)
		otherGameID, otherStoryID := newStory(t)

		_, _, err := games.SetVote(gameID, voterID, otherStoryID, "1")

		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)
		assert.Empty(t, votes(t, otherGameID, otherStoryID))
	})
}
