package db_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPokerAsyncVoting(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(),
		AESHashKey: "integration",
	}
	facilitatorID := insertUser(t, d)
	voterID := insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	// newGame creates an async game with two stories, still in setup
	newGame := func(t *testing.T) (string, string, string) {
		t.Helper()
		game, err := games.CreateGame(ctx, facilitatorID, "integration", scaleID, []string{"1", "2"},
			[]*thunderdome.Story{{Name: "first"}, {Name: "second"}}, true, "ceil", "", "", false,
			thunderdome.PokerVotingModeAsync, thunderdome.PokerVoteTimer{})
		require.NoError(t, err)

		return game.ID, game.Stories[0].ID, game.Stories[1].ID
	}
	load := func(t *testing.T, gameID string, userID string) *thunderdome.Poker {
		t.Helper()
		game, err := games.GetGameByID(gameID, userID)
		require.NoError(t, err)

		return game
	}
	// votes returns the votes of a story as seen by the user, keyed by voter
	votes := func(t *testing.T, gameID string, storyID string, userID string) map[string]string {
		t.Helper()
		result := map[string]string{}
		for _, story := range games.GetStories(gameID, userID) {
			if story.ID == storyID {
				for _, v := range story.Votes {
					result[v.UserID] = v.VoteValue
				}
			}
		}

		return result
	}
	vote := func(gameID string, userID string, storyID string, value string) error {
		_, _, err := games.SetVote(gameID, userID, storyID, value)
		return err
	}
	open := func(t *testing.T, gameID string) {
		t.Helper()
		require.NoError(t, games.OpenAsyncVoting(ctx, gameID, nil))
	}

	t.Run("a new async game starts in setup without open voting", func(t *testing.T) {
		gameID, first, _ := newGame(t)

		game := load(t, gameID, facilitatorID)
		assert.Equal(t, thunderdome.PokerVotingModeAsync, game.VotingMode)
		require.NotNil(t, game.AsyncPhase)
		assert.Equal(t, thunderdome.PokerAsyncPhaseSetup, *game.AsyncPhase)
		assert.ErrorIs(t, vote(gameID, voterID, first, "1"), thunderdome.ErrPokerVoteRejected)
	})

	t.Run("a game is sync unless async is asked for", func(t *testing.T) {
		created, err := games.CreateGame(ctx, facilitatorID, "integration", scaleID, []string{"1"},
			[]*thunderdome.Story{{Name: "story"}}, false, "ceil", "", "", false, "", thunderdome.PokerVoteTimer{})
		require.NoError(t, err)

		game := load(t, created.ID, facilitatorID)
		assert.Equal(t, thunderdome.PokerVotingModeSync, game.VotingMode)
		assert.Nil(t, game.AsyncPhase)
		assert.ErrorIs(t, games.OpenAsyncVoting(ctx, created.ID, nil), thunderdome.ErrPokerPhaseInvalid)
		assert.ErrorIs(t, vote(created.ID, voterID, game.Stories[0].ID, "1"), thunderdome.ErrPokerVoteRejected)
	})

	t.Run("every story can be voted on and only your own votes are visible", func(t *testing.T) {
		gameID, first, second := newGame(t)
		open(t, gameID)

		require.NoError(t, vote(gameID, voterID, first, "1"))
		require.NoError(t, vote(gameID, voterID, second, "2"))
		require.NoError(t, vote(gameID, facilitatorID, first, "2"))

		assert.Equal(t, map[string]string{voterID: "1", facilitatorID: ""}, votes(t, gameID, first, voterID))
		assert.Equal(t, map[string]string{voterID: "", facilitatorID: "2"}, votes(t, gameID, first, facilitatorID))
		assert.Equal(t, map[string]string{voterID: ""}, votes(t, gameID, second, ""))

		_, err := games.RetractVote(gameID, voterID, second)
		require.NoError(t, err)
		assert.Empty(t, votes(t, gameID, second, voterID))
	})

	t.Run("concurrent votes on a story are all kept", func(t *testing.T) {
		gameID, first, _ := newGame(t)
		open(t, gameID)
		voters := make([]string, 20)
		for i := range voters {
			voters[i] = insertUser(t, d)
		}

		var wg sync.WaitGroup
		for _, userID := range voters {
			wg.Go(func() {
				assert.NoError(t, vote(gameID, userID, first, "1"))
			})
		}
		wg.Wait()

		assert.Len(t, votes(t, gameID, first, ""), len(voters))
	})

	t.Run("voting on all stories never counts as everyone having voted", func(t *testing.T) {
		gameID, first, _ := newGame(t)
		open(t, gameID)

		_, allVoted, err := games.SetVote(gameID, voterID, first, "1")

		require.NoError(t, err)
		assert.False(t, allVoted)
	})

	t.Run("controls that wipe or reveal votes wait for review", func(t *testing.T) {
		gameID, first, _ := newGame(t)
		controls := map[string]func() error{
			"activate": func() error { _, err := games.ActivateStoryVoting(gameID, first); return err },
			"end":      func() error { _, err := games.EndStoryVoting(gameID, first); return err },
			"skip":     func() error { _, err := games.SkipStory(gameID, first); return err },
			"finalize": func() error { _, err := games.FinalizeStory(gameID, first, "1"); return err },
		}

		for name, control := range controls {
			assert.ErrorIs(t, control(), thunderdome.ErrPokerPhaseInvalid, "%s during setup", name)
		}
		open(t, gameID)
		require.NoError(t, vote(gameID, voterID, first, "1"))
		for name, control := range controls {
			assert.ErrorIs(t, control(), thunderdome.ErrPokerPhaseInvalid, "%s during voting", name)
		}

		assert.Equal(t, map[string]string{voterID: "1"}, votes(t, gameID, first, voterID))
	})

	t.Run("closing reveals votes and reopening keeps them", func(t *testing.T) {
		gameID, first, second := newGame(t)
		open(t, gameID)
		require.NoError(t, vote(gameID, voterID, first, "1"))

		require.NoError(t, games.CloseAsyncVoting(ctx, gameID))
		assert.Equal(t, map[string]string{voterID: "1"}, votes(t, gameID, first, facilitatorID))
		assert.ErrorIs(t, vote(gameID, voterID, first, "2"), thunderdome.ErrPokerVoteRejected)
		assert.ErrorIs(t, vote(gameID, voterID, second, "2"), thunderdome.ErrPokerVoteRejected)
		assert.ErrorIs(t, games.CloseAsyncVoting(ctx, gameID), thunderdome.ErrPokerPhaseInvalid)

		open(t, gameID)
		assert.Equal(t, map[string]string{voterID: ""}, votes(t, gameID, first, facilitatorID))
		require.NoError(t, vote(gameID, facilitatorID, first, "2"))
		assert.Equal(t, map[string]string{voterID: "1", facilitatorID: ""}, votes(t, gameID, first, voterID))
	})

	t.Run("a story can be revoted live while another is pointed", func(t *testing.T) {
		gameID, first, second := newGame(t)
		open(t, gameID)
		require.NoError(t, vote(gameID, voterID, first, "1"))
		require.NoError(t, games.CloseAsyncVoting(ctx, gameID))

		_, err := games.ActivateStoryVoting(gameID, second)
		require.NoError(t, err)
		_, err = games.FinalizeStory(gameID, first, "2")
		require.NoError(t, err)

		game := load(t, gameID, voterID)
		assert.Equal(t, second, game.ActiveStoryID)
		assert.False(t, game.VotingLocked)
		assert.Equal(t, "2", game.Stories[0].Points)
		assert.Equal(t, map[string]string{voterID: "1"}, votes(t, gameID, first, ""))
		require.NoError(t, vote(gameID, voterID, second, "1"))

		_, err = games.FinalizeStory(gameID, second, "1")
		require.NoError(t, err)
		game = load(t, gameID, voterID)
		assert.Empty(t, game.ActiveStoryID)
		assert.True(t, game.VotingLocked)
	})

	t.Run("reopening ends a live revote", func(t *testing.T) {
		gameID, first, _ := newGame(t)
		open(t, gameID)
		require.NoError(t, games.CloseAsyncVoting(ctx, gameID))
		_, err := games.ActivateStoryVoting(gameID, first)
		require.NoError(t, err)

		open(t, gameID)

		game := load(t, gameID, voterID)
		assert.Empty(t, game.ActiveStoryID)
		assert.True(t, game.VotingLocked)
		assert.False(t, game.Stories[0].Active)
	})

	t.Run("votes are rejected after the deadline until it is extended", func(t *testing.T) {
		gameID, first, _ := newGame(t)
		past := time.Now().Add(-time.Minute)
		future := time.Now().Add(time.Hour)

		assert.ErrorIs(t, games.OpenAsyncVoting(ctx, gameID, &past), thunderdome.ErrPokerDeadlineInvalid)
		assert.ErrorIs(t, games.UpdateVotingDeadline(ctx, gameID, &future), thunderdome.ErrPokerPhaseInvalid)
		require.NoError(t, games.OpenAsyncVoting(ctx, gameID, &future))
		require.NoError(t, vote(gameID, voterID, first, "1"))

		_, err := d.DB.Exec(
			`UPDATE thunderdome.poker SET voting_deadline = NOW() - interval '1 second' WHERE id = $1`, gameID)
		require.NoError(t, err)
		assert.ErrorIs(t, vote(gameID, voterID, first, "2"), thunderdome.ErrPokerVoteRejected)
		_, err = games.RetractVote(gameID, voterID, first)
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)
		assert.Equal(t, thunderdome.PokerAsyncPhaseVoting, *load(t, gameID, voterID).AsyncPhase,
			"the facilitator advances the game")

		assert.ErrorIs(t, games.UpdateVotingDeadline(ctx, gameID, &past), thunderdome.ErrPokerDeadlineInvalid)
		require.NoError(t, games.UpdateVotingDeadline(ctx, gameID, &future))
		require.NoError(t, vote(gameID, voterID, first, "2"))
		require.NoError(t, games.UpdateVotingDeadline(ctx, gameID, nil))
		assert.Nil(t, load(t, gameID, voterID).VotingDeadline)
	})

	t.Run("a game without stories cannot be opened", func(t *testing.T) {
		game, err := games.CreateGame(ctx, facilitatorID, "integration", scaleID, []string{"1"}, nil,
			false, "ceil", "", "", false, thunderdome.PokerVotingModeAsync, thunderdome.PokerVoteTimer{})
		require.NoError(t, err)

		assert.ErrorIs(t, games.OpenAsyncVoting(ctx, game.ID, nil), thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("users who abandoned the game are marked", func(t *testing.T) {
		gameID, _, _ := newGame(t)
		_, err := games.AddUser(gameID, voterID)
		require.NoError(t, err)
		users, err := games.AbandonGame(gameID, voterID)
		require.NoError(t, err)

		abandoned := map[string]bool{}
		for _, u := range users {
			abandoned[u.ID] = u.Abandoned
		}
		assert.Equal(t, map[string]bool{facilitatorID: false, voterID: true}, abandoned)
	})

	t.Run("team settings store the default voting mode", func(t *testing.T) {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
		stored := func() string {
			settings, err := games.GetSettingsByTeam(ctx, teamID)
			require.NoError(t, err)
			return settings.VotingMode
		}

		created, err := games.CreateSettings(ctx, &thunderdome.PokerSettings{
			TeamID: &teamID, PointAverageRounding: "ceil",
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerVotingModeSync, created.VotingMode)
		assert.Equal(t, thunderdome.PokerVotingModeSync, stored())

		_, err = games.UpdateTeamSettings(ctx, &thunderdome.PokerSettings{
			TeamID: &teamID, PointAverageRounding: "ceil", VotingMode: thunderdome.PokerVotingModeAsync,
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerVotingModeAsync, stored())

		_, err = games.UpdateSettings(ctx, &thunderdome.PokerSettings{
			ID: created.ID, PointAverageRounding: "ceil", VotingMode: thunderdome.PokerVotingModeSync,
		})
		require.NoError(t, err)
		byID, err := games.GetSettingsByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerVotingModeSync, byID.VotingMode)
	})
}
