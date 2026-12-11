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

// TestRevoteKeepsEarlierRounds checks that restarting voting keeps the round it replaces.
func TestRevoteKeepsEarlierRounds(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	userID := insertUser(t, d)
	svc := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)
	game, err := svc.CreateGame(ctx, userID, "rounds", scaleID, []string{"1", "3", "5"}, nil, false, "ceil", "", "", false, "", thunderdome.PokerVoteTimer{})
	require.NoError(t, err)
	_, err = svc.CreateStory(game.ID, "story", "story", "", "", "", "", 1)
	require.NoError(t, err)
	storyID := insertID(t, d, `SELECT id FROM thunderdome.poker_story WHERE poker_id = $1`, game.ID)
	story := func() *thunderdome.Story {
		for _, s := range svc.GetStories(game.ID, userID) {
			if s.ID == storyID {
				return s
			}
		}
		t.Fatal("story missing")
		return nil
	}

	_, err = svc.ActivateStoryVoting(game.ID, storyID)
	require.NoError(t, err)
	assert.Empty(t, story().PreviousRounds, "a first round has nothing before it")

	_, err = svc.ActivateStoryVoting(game.ID, storyID)
	require.NoError(t, err)
	assert.Empty(t, story().PreviousRounds, "a round nobody voted in is not kept")

	_, _, err = svc.SetVote(game.ID, userID, storyID, "3")
	require.NoError(t, err)
	_, err = svc.EndStoryVoting(game.ID, storyID)
	require.NoError(t, err)
	_, err = svc.ActivateStoryVoting(game.ID, storyID)
	require.NoError(t, err)

	s := story()
	require.Len(t, s.PreviousRounds, 1)
	assert.Equal(t, 1, s.PreviousRounds[0].Round)
	require.Len(t, s.PreviousRounds[0].Votes, 1)
	assert.Equal(t, "3", s.PreviousRounds[0].Votes[0].VoteValue)
	assert.Empty(t, s.Votes, "the new round starts empty")

	_, _, err = svc.SetVote(game.ID, userID, storyID, "5")
	require.NoError(t, err)
	_, err = svc.ActivateStoryVoting(game.ID, storyID)
	require.NoError(t, err)

	s = story()
	require.Len(t, s.PreviousRounds, 2)
	assert.Equal(t, 2, s.PreviousRounds[1].Round)
	assert.Equal(t, "5", s.PreviousRounds[1].Votes[0].VoteValue)

	_, err = svc.DeleteStory(game.ID, storyID)
	require.NoError(t, err)
	assert.Equal(t, 0, count(t, d, `SELECT count(*) FROM thunderdome.poker_story_round WHERE story_id = $1`, storyID))
}
