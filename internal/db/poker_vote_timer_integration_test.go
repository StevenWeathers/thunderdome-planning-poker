package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPokerVoteTimer(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	userID := insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)
	// newOpenStory opens voting on a story and backdates it by elapsed
	newOpenStory := func(t *testing.T, timer thunderdome.PokerVoteTimer, elapsed time.Duration) (string, string) {
		t.Helper()
		game, err := games.CreateGame(ctx, userID, "integration", scaleID, []string{"1"},
			[]*thunderdome.Story{{Name: "first"}}, false, "ceil", "", "", false, "", timer)
		require.NoError(t, err)
		storyID := game.Stories[0].ID
		_, err = games.ActivateStoryVoting(game.ID, storyID)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.poker_story SET votestart_time = NOW() - make_interval(secs => $2)
			WHERE id = $1`, storyID, elapsed.Seconds())
		require.NoError(t, err)

		return game.ID, storyID
	}
	timed := thunderdome.PokerVoteTimer{VoteTimeLimitSec: 120, VoteTimeAutoEnd: true}

	t.Run("the timer is saved with the game and can be changed", func(t *testing.T) {
		gameID, _ := newOpenStory(t, timed, 0)

		game, err := games.GetGameByID(gameID, userID)
		require.NoError(t, err)
		assert.Equal(t, timed, game.PokerVoteTimer)

		changed := thunderdome.PokerVoteTimer{VoteTimeLimitSec: 45}
		require.NoError(t, games.UpdateGame(gameID, "integration", []string{"1"}, false, "ceil", false, "", "", "", changed))
		game, err = games.GetGameByID(gameID, userID)
		require.NoError(t, err)
		assert.Equal(t, changed, game.PokerVoteTimer)
	})

	t.Run("adds to the time left", func(t *testing.T) {
		gameID, storyID := newOpenStory(t, timed, time.Minute)

		stories, err := games.ExtendVoteTime(gameID, storyID, 30)
		require.NoError(t, err)
		assert.Equal(t, 30, stories[0].VoteTimeExtensionSec)

		stories, err = games.ExtendVoteTime(gameID, storyID, 60)
		require.NoError(t, err)
		assert.Equal(t, 90, stories[0].VoteTimeExtensionSec)
	})

	t.Run("gives the full extension once time has run out", func(t *testing.T) {
		gameID, storyID := newOpenStory(t, timed, 10*time.Minute)

		stories, err := games.ExtendVoteTime(gameID, storyID, 30)

		require.NoError(t, err)
		// 600 seconds elapsed, 120 allowed, 30 more
		assert.InDelta(t, 510, stories[0].VoteTimeExtensionSec, 5)
		expired, err := games.VoteTimeExpired(gameID, storyID)
		require.NoError(t, err)
		assert.False(t, expired, "a late timeout doesn't end the extended vote")
	})

	t.Run("restarting voting clears added time", func(t *testing.T) {
		gameID, storyID := newOpenStory(t, timed, 0)
		_, err := games.ExtendVoteTime(gameID, storyID, 60)
		require.NoError(t, err)

		stories, err := games.ActivateStoryVoting(gameID, storyID)

		require.NoError(t, err)
		assert.Zero(t, stories[0].VoteTimeExtensionSec)
	})

	t.Run("expires only once time has run out and the game ends voting itself", func(t *testing.T) {
		tests := []struct {
			name    string
			timer   thunderdome.PokerVoteTimer
			elapsed time.Duration
			want    bool
		}{
			{"time left", timed, time.Minute, false},
			{"run out", timed, 2 * time.Minute, true},
			{"facilitator clock slightly ahead", timed, 110 * time.Second, true},
			{"warn only", thunderdome.PokerVoteTimer{VoteTimeLimitSec: 120}, time.Hour, false},
			{"no limit", thunderdome.PokerVoteTimer{VoteTimeAutoEnd: true}, time.Hour, false},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				gameID, storyID := newOpenStory(t, tt.timer, tt.elapsed)

				expired, err := games.VoteTimeExpired(gameID, storyID)

				require.NoError(t, err)
				assert.Equal(t, tt.want, expired)
			})
		}
	})

	t.Run("only the open story of its own game can be extended", func(t *testing.T) {
		gameID, storyID := newOpenStory(t, timed, 0)
		otherGameID, _ := newOpenStory(t, timed, 0)
		_, err := games.ExtendVoteTime(otherGameID, storyID, 30)
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteNotTimed)

		_, err = games.EndStoryVoting(gameID, storyID)
		require.NoError(t, err)
		_, err = games.ExtendVoteTime(gameID, storyID, 30)
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteNotTimed)
		expired, err := games.VoteTimeExpired(gameID, storyID)
		require.NoError(t, err)
		assert.False(t, expired)
	})

	t.Run("default settings keep the timer", func(t *testing.T) {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
		created, err := games.CreateSettings(ctx, &thunderdome.PokerSettings{
			TeamID: &teamID, PointAverageRounding: "ceil", PokerVoteTimer: timed,
		})
		require.NoError(t, err)

		got, err := games.GetSettingsByTeam(ctx, teamID)
		require.NoError(t, err)
		assert.Equal(t, timed, got.PokerVoteTimer)

		got.PokerVoteTimer = thunderdome.PokerVoteTimer{VoteTimeLimitSec: 90}
		_, err = games.UpdateTeamSettings(ctx, got)
		require.NoError(t, err)
		_, err = games.UpdateSettings(ctx, got)
		require.NoError(t, err)
		got, err = games.GetSettingsByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, 90, got.VoteTimeLimitSec)
		assert.False(t, got.VoteTimeAutoEnd)
	})
}
