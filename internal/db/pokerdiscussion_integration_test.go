package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPokerDiscussion(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	voterID := insertUser(t, d)
	otherID := insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	newStory := func(t *testing.T) (string, string) {
		t.Helper()
		game, err := games.CreateGame(ctx, voterID, "integration", scaleID, []string{"1", "2"},
			[]*thunderdome.Story{{Name: "story"}}, false, "ceil", "", "", false, "", thunderdome.PokerVoteTimer{})
		require.NoError(t, err)
		_, err = games.ActivateStoryVoting(game.ID, game.Stories[0].ID)
		require.NoError(t, err)

		return game.ID, game.Stories[0].ID
	}
	story := func(gameID string, viewer string) *thunderdome.Story { return games.GetStories(gameID, viewer)[0] }

	t.Run("a reason stays with its vote through a changed vote and is kept from others until revealed", func(t *testing.T) {
		gameID, storyID := newStory(t)
		_, _, err := games.SetVote(gameID, voterID, storyID, "1")
		require.NoError(t, err)
		_, _, err = games.SetVote(gameID, otherID, storyID, "2")
		require.NoError(t, err)
		_, err = games.SetVoteComment(gameID, voterID, storyID, "  too big  ")
		require.NoError(t, err)
		_, _, err = games.SetVote(gameID, voterID, storyID, "2")
		require.NoError(t, err)

		own := story(gameID, voterID)
		require.Len(t, own.Votes, 2)
		assert.Equal(t, "too big", own.Votes[0].Comment, "a changed vote keeps its reason")
		assert.Equal(t, "2", own.Votes[0].VoteValue)
		assert.Empty(t, story(gameID, otherID).Votes[0].Comment, "hidden from the other voter while voting")
		assert.Empty(t, story(gameID, "").Votes[0].Comment, "hidden in what is broadcast")

		_, err = games.EndStoryVoting(gameID, storyID)
		require.NoError(t, err)
		assert.Equal(t, "too big", story(gameID, "").Votes[0].Comment, "revealed with the votes")

		_, err = games.SetVoteComment(gameID, voterID, storyID, "late")
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected, "no reasons once voting has ended")
	})

	t.Run("a reason can be cleared, and needs a vote", func(t *testing.T) {
		gameID, storyID := newStory(t)
		_, err := games.SetVoteComment(gameID, voterID, storyID, "no vote yet")
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)

		_, _, err = games.SetVote(gameID, voterID, storyID, "1")
		require.NoError(t, err)
		_, err = games.SetVoteComment(gameID, voterID, storyID, "why")
		require.NoError(t, err)
		_, err = games.SetVoteComment(gameID, voterID, storyID, "")
		require.NoError(t, err)
		assert.Empty(t, story(gameID, voterID).Votes[0].Comment)

		_, err = games.SetVoteComment(gameID, voterID, storyID, strings.Repeat("x", thunderdome.PokerVoteCommentMaxLength+1))
		assert.ErrorIs(t, err, thunderdome.ErrPokerTextTooLong)
	})

	t.Run("retracting removes the vote and its reason, and leaves the others", func(t *testing.T) {
		gameID, storyID := newStory(t)
		for _, id := range []string{voterID, otherID} {
			_, _, err := games.SetVote(gameID, id, storyID, "1")
			require.NoError(t, err)
			_, err = games.SetVoteComment(gameID, id, storyID, "reason "+id)
			require.NoError(t, err)
		}
		_, err := games.RetractVote(gameID, voterID, storyID)
		require.NoError(t, err)

		got := story(gameID, otherID)
		require.Len(t, got.Votes, 1)
		assert.Equal(t, otherID, got.Votes[0].UserID)
		assert.Equal(t, "reason "+otherID, got.Votes[0].Comment)
	})

	t.Run("a reason is kept with its round when voting restarts", func(t *testing.T) {
		gameID, storyID := newStory(t)
		_, _, err := games.SetVote(gameID, voterID, storyID, "1")
		require.NoError(t, err)
		_, err = games.SetVoteComment(gameID, voterID, storyID, "first thoughts")
		require.NoError(t, err)
		_, err = games.EndStoryVoting(gameID, storyID)
		require.NoError(t, err)
		_, err = games.ActivateStoryVoting(gameID, storyID)
		require.NoError(t, err)

		got := story(gameID, voterID)
		require.Len(t, got.PreviousRounds, 1)
		assert.Equal(t, "first thoughts", got.PreviousRounds[0].Votes[0].Comment)
		assert.Empty(t, got.Votes)
	})

	t.Run("notes are sanitized and the final reason resets with a revote", func(t *testing.T) {
		gameID, storyID := newStory(t)
		_, err := games.SetStoryNotes(gameID, storyID, `<p>split <b>3</b> vs 13</p><script>alert(1)</script>`)
		require.NoError(t, err)
		_, err = games.SetFinalRationale(gameID, storyID, "  went with the higher  ")
		require.NoError(t, err)

		got := story(gameID, voterID)
		assert.Contains(t, got.Notes, "<b>3</b>")
		assert.NotContains(t, got.Notes, "script")
		assert.Equal(t, "went with the higher", got.FinalRationale)

		_, err = games.ActivateStoryVoting(gameID, storyID)
		require.NoError(t, err)
		got = story(gameID, voterID)
		assert.Empty(t, got.FinalRationale, "its points are cleared by the revote, so is the reason for them")
		assert.Contains(t, got.Notes, "<b>3</b>", "notes about the discussion stay")

		_, err = games.SetFinalRationale(gameID, storyID, strings.Repeat("x", thunderdome.PokerFinalRationaleMaxLength+1))
		assert.ErrorIs(t, err, thunderdome.ErrPokerTextTooLong)
		_, err = games.SetStoryNotes(gameID, "00000000-0000-0000-0000-000000000000", "x")
		assert.Error(t, err, "a story of another game is refused")
	})

	t.Run("a story can be marked as needing information", func(t *testing.T) {
		gameID, storyID := newStory(t)
		_, err := games.SetStoryNeedsInfo(gameID, storyID, true, "  need the API spec  ")
		require.NoError(t, err)
		got := story(gameID, voterID)
		assert.True(t, got.NeedsInfo)
		assert.Equal(t, "need the API spec", got.NeedsInfoNote)

		_, err = games.SetStoryNeedsInfo(gameID, storyID, true, strings.Repeat("x", thunderdome.PokerNeedsInfoNoteMaxLength+1))
		assert.ErrorIs(t, err, thunderdome.ErrPokerTextTooLong)

		_, err = games.SetStoryNeedsInfo(gameID, storyID, false, "left over")
		require.NoError(t, err)
		got = story(gameID, voterID)
		assert.False(t, got.NeedsInfo)
		assert.Empty(t, got.NeedsInfoNote, "clearing the mark clears the note")
	})
}
