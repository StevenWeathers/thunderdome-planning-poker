package db_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPokerAffinityEstimation(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(),
		AESHashKey: "integration",
	}
	facilitator := insertUser(t, d)
	alice := insertUser(t, d)
	bob := insertUser(t, d)
	watcher := insertUser(t, d)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	// newGame creates an affinity game in setup with the named stories and everyone joined
	newGame := func(t *testing.T, hideIdentity bool, names ...string) (string, []string) {
		t.Helper()
		stories := make([]*thunderdome.Story, 0, len(names))
		for _, name := range names {
			stories = append(stories, &thunderdome.Story{Name: name})
		}
		game, err := games.CreateGame(ctx, facilitator, "integration", scaleID, []string{"1", "2", "3", "☕️"},
			stories, true, "ceil", "", "", hideIdentity, thunderdome.PokerVotingModeAffinity, thunderdome.PokerVoteTimer{})
		require.NoError(t, err)
		for _, userID := range []string{alice, bob, watcher} {
			_, err = games.AddUser(game.ID, userID)
			require.NoError(t, err)
		}
		_, err = games.ToggleSpectator(game.ID, watcher, true)
		require.NoError(t, err)

		ids := make([]string, 0, len(names))
		for _, story := range game.Stories {
			ids = append(ids, story.ID)
		}

		return game.ID, ids
	}
	sorting := func(t *testing.T, gameID string) {
		t.Helper()
		require.NoError(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseSorting))
	}
	review := func(t *testing.T, gameID string) {
		t.Helper()
		require.NoError(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseReview))
	}
	move := func(gameID string, userID string, storyID string, column string) error {
		_, err := games.MoveAffinityCard(ctx, gameID, userID, storyID, column)
		return err
	}
	story := func(t *testing.T, gameID string, storyID string) *thunderdome.Story {
		t.Helper()
		for _, s := range games.GetStories(gameID, facilitator) {
			if s.ID == storyID {
				return s
			}
		}
		t.Fatalf("story %s not found", storyID)

		return nil
	}
	phase := func(t *testing.T, gameID string) string {
		t.Helper()
		game, err := games.GetGameByID(gameID, facilitator)
		require.NoError(t, err)
		require.NotNil(t, game.AffinityPhase)

		return *game.AffinityPhase
	}
	setPoints := func(t *testing.T, storyID string, points string) {
		t.Helper()
		_, err := d.DB.Exec(`UPDATE thunderdome.poker_story SET points = $2 WHERE id = $1`, storyID, points)
		require.NoError(t, err)
	}

	t.Run("a new game is in setup, where no card moves", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")

		game, err := games.GetGameByID(gameID, facilitator)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerVotingModeAffinity, game.VotingMode)
		assert.Nil(t, game.AsyncPhase)
		assert.Equal(t, thunderdome.PokerAffinityPhaseSetup, phase(t, gameID))
		assert.ErrorIs(t, move(gameID, alice, ids[0], "1"), thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("phases only move forward", func(t *testing.T) {
		gameID, _ := newGame(t, false, "first")

		assert.ErrorIs(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseReview),
			thunderdome.ErrPokerPhaseInvalid)
		sorting(t, gameID)
		assert.ErrorIs(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseSetup),
			thunderdome.ErrPokerPhaseInvalid)
		assert.ErrorIs(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseConfirmed),
			thunderdome.ErrPokerPhaseInvalid)
		review(t, gameID)
		assert.Equal(t, thunderdome.PokerAffinityPhaseReview, phase(t, gameID))
	})

	t.Run("review can go back to sorting without moving cards", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first", "second")
		// pointed before sorting, so starting sorting puts it in a column
		_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.poker_story SET points = '2' WHERE id = $1;`, ids[0])
		require.NoError(t, err)
		sorting(t, gameID)
		review(t, gameID)
		require.NoError(t, move(gameID, "", ids[0], ""))
		require.NoError(t, move(gameID, "", ids[1], "3"))

		sorting(t, gameID)

		assert.Equal(t, thunderdome.PokerAffinityPhaseSorting, phase(t, gameID))
		stories := games.GetStories(gameID, "")
		require.Len(t, stories, 2)
		assert.Empty(t, stories[0].AffinityColumn)
		assert.Equal(t, "3", stories[1].AffinityColumn)
	})

	t.Run("an open vote keeps a game in review", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)
		review(t, gameID)
		_, err := games.StartAffinityVote(ctx, gameID, ids[0])
		require.NoError(t, err)

		assert.ErrorIs(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseSorting),
			thunderdome.ErrPokerVoteOpen)
		assert.Equal(t, thunderdome.PokerAffinityPhaseReview, phase(t, gameID))
	})

	t.Run("sorting can't start without stories", func(t *testing.T) {
		gameID, _ := newGame(t, false)

		assert.ErrorIs(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseSorting),
			thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("pointed stories start in their column, others and later ones unsized", func(t *testing.T) {
		gameID, ids := newGame(t, false, "pointed", "unsure", "unknown value", "unpointed")
		setPoints(t, ids[0], "2")
		setPoints(t, ids[1], "?")
		setPoints(t, ids[2], "8")
		sorting(t, gameID)

		assert.Equal(t, "2", story(t, gameID, ids[0]).AffinityColumn)
		assert.Equal(t, "?", story(t, gameID, ids[1]).AffinityColumn)
		assert.Equal(t, "", story(t, gameID, ids[2]).AffinityColumn)
		assert.Equal(t, "", story(t, gameID, ids[3]).AffinityColumn)

		stories, err := games.CreateStory(gameID, "late", "Story", "", "", "", "", 0)
		require.NoError(t, err)
		assert.Equal(t, "", stories[len(stories)-1].AffinityColumn)
	})

	t.Run("participants and facilitators move cards while sorting, spectators don't", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)

		card, err := games.MoveAffinityCard(ctx, gameID, alice, ids[0], "2")
		require.NoError(t, err)
		assert.Equal(t, &thunderdome.AffinityCard{StoryID: ids[0], Column: "2", MovedBy: alice}, card)
		assert.Equal(t, "2", story(t, gameID, ids[0]).AffinityColumn)

		require.NoError(t, move(gameID, facilitator, ids[0], "?"))
		require.NoError(t, move(gameID, alice, ids[0], ""))
		assert.Equal(t, "", story(t, gameID, ids[0]).AffinityColumn)

		assert.ErrorIs(t, move(gameID, watcher, ids[0], "1"), thunderdome.ErrPokerSpectatorMove)
		assert.ErrorIs(t, move(gameID, insertUser(t, d), ids[0], "1"), thunderdome.ErrPokerSpectatorMove)
		assert.ErrorIs(t, move(gameID, alice, ids[0], "8"), thunderdome.ErrPokerColumnInvalid)
		assert.ErrorIs(t, move(gameID, alice, ids[0], "☕️"), thunderdome.ErrPokerColumnInvalid)
	})

	t.Run("a card of another game can't be moved", func(t *testing.T) {
		gameID, _ := newGame(t, false, "first")
		_, otherIDs := newGame(t, false, "other")
		sorting(t, gameID)

		assert.ErrorContains(t, move(gameID, alice, otherIDs[0], "1"), "STORY_NOT_FOUND")
	})

	t.Run("who moved a card is not told when identity is hidden", func(t *testing.T) {
		gameID, ids := newGame(t, true, "first")
		sorting(t, gameID)

		card, err := games.MoveAffinityCard(ctx, gameID, alice, ids[0], "2")
		require.NoError(t, err)
		assert.Empty(t, card.MovedBy)

		hidden, err := games.CheckAffinityMove(ctx, gameID, alice, ids[0])
		require.NoError(t, err)
		assert.True(t, hidden)
	})

	t.Run("a card is contested after two moves each by someone else", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)

		steps := []struct {
			by        string
			column    string
			contested bool
		}{
			{alice, "1", false}, // first placement
			{alice, "2", false}, // their own card
			{bob, "3", false},   // first disagreement
			{bob, "1", false},   // the same person again
			{alice, "1", false}, // not a move
			{alice, "", false},  // back to the pile
			{alice, "2", true},  // second disagreement
		}
		for i, step := range steps {
			card, err := games.MoveAffinityCard(ctx, gameID, step.by, ids[0], step.column)
			require.NoError(t, err)
			assert.Equal(t, step.contested, card.Contested, "step %d", i)
		}
		assert.True(t, story(t, gameID, ids[0]).Contested)
	})

	t.Run("people can move different cards at once", func(t *testing.T) {
		gameID, ids := newGame(t, false, "one", "two", "three", "four")
		sorting(t, gameID)

		var wg sync.WaitGroup
		errs := make(chan error, 200)
		for i, userID := range []string{alice, bob, facilitator, alice} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for n := range 50 {
					errs <- move(gameID, userID, ids[i], []string{"1", "2"}[n%2])
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
	})

	t.Run("a card in a column the game dropped shows as unsized", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "3"))
		require.NoError(t, games.UpdateGame(gameID, "integration", []string{"1", "2"}, true, "ceil", false, "", "", "",
			thunderdome.PokerVoteTimer{}))

		assert.Equal(t, "", story(t, gameID, ids[0]).AffinityColumn)
	})

	t.Run("only the facilitator moves cards in review, without contesting them", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "1"))
		require.NoError(t, move(gameID, bob, ids[0], "2"))
		review(t, gameID)

		assert.ErrorIs(t, move(gameID, alice, ids[0], "3"), thunderdome.ErrPokerFacilitatorMove)
		require.NoError(t, move(gameID, facilitator, ids[0], "3"))
		assert.False(t, story(t, gameID, ids[0]).Contested)
	})

	t.Run("confirming sets every story's points at once", func(t *testing.T) {
		gameID, ids := newGame(t, false, "sized", "unsure", "unsized")
		setPoints(t, ids[1], "1")
		setPoints(t, ids[2], "1")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "3"))
		require.NoError(t, move(gameID, alice, ids[1], "?"))
		require.NoError(t, move(gameID, alice, ids[2], ""))

		_, err := games.ConfirmAffinityEstimates(ctx, gameID)
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		review(t, gameID)

		estimates, err := games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.AffinityEstimate{{StoryID: ids[0], Points: "3"}}, estimates)
		assert.Equal(t, "3", story(t, gameID, ids[0]).Points)
		assert.Equal(t, "", story(t, gameID, ids[1]).Points)
		assert.Equal(t, "", story(t, gameID, ids[2]).Points)
		assert.Equal(t, thunderdome.PokerAffinityPhaseConfirmed, phase(t, gameID))
		assert.ErrorIs(t, move(gameID, facilitator, ids[0], "1"), thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("a confirmed game reopens to review and re-sends only changed estimates", func(t *testing.T) {
		gameID, ids := newGame(t, false, "same", "changed", "unsized later")
		confirmed := func(t *testing.T) bool {
			t.Helper()
			game, err := games.GetGameByID(gameID, facilitator)
			require.NoError(t, err)

			return game.AffinityConfirmed
		}
		sorting(t, gameID)
		for _, id := range ids {
			require.NoError(t, move(gameID, alice, id, "1"))
		}
		review(t, gameID)
		assert.False(t, confirmed(t))
		estimates, err := games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)
		assert.Len(t, estimates, 3)
		assert.True(t, confirmed(t))

		review(t, gameID)
		assert.Equal(t, thunderdome.PokerAffinityPhaseReview, phase(t, gameID))
		assert.True(t, confirmed(t), "reopening keeps the last confirmed points")
		assert.Equal(t, "1", story(t, gameID, ids[1]).Points)
		require.NoError(t, move(gameID, facilitator, ids[1], "3"))
		require.NoError(t, move(gameID, facilitator, ids[2], ""))

		estimates, err = games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.AffinityEstimate{{StoryID: ids[1], Points: "3"}}, estimates)
		assert.Equal(t, "3", story(t, gameID, ids[1]).Points)
		assert.Equal(t, "", story(t, gameID, ids[2]).Points)
	})

	t.Run("ending a reopened game puts cards back where they were confirmed", func(t *testing.T) {
		gameID, ids := newGame(t, false, "moved after", "unsure", "added after")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "3"))
		require.NoError(t, move(gameID, alice, ids[1], "?"))
		review(t, gameID)
		_, err := games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)
		review(t, gameID)
		require.NoError(t, move(gameID, facilitator, ids[0], "2"))
		require.NoError(t, move(gameID, facilitator, ids[1], "1"))
		require.NoError(t, move(gameID, facilitator, ids[2], "1"))

		_, _, err = games.EndGame(ctx, gameID, "Completed")
		require.NoError(t, err)

		assert.Equal(t, thunderdome.PokerAffinityPhaseConfirmed, phase(t, gameID))
		assert.Equal(t, "3", story(t, gameID, ids[0]).AffinityColumn)
		assert.Equal(t, "?", story(t, gameID, ids[1]).AffinityColumn)
		assert.Equal(t, "", story(t, gameID, ids[2]).AffinityColumn)
	})

	// turns starts turn taking on a game in sorting, with alice, bob and the facilitator able to take one
	turns := func(t *testing.T, names ...string) (string, []string) {
		t.Helper()
		gameID, ids := newGame(t, false, names...)
		_, err := games.AddUser(gameID, facilitator)
		require.NoError(t, err)
		sorting(t, gameID)
		_, err = games.SetAffinityStyle(ctx, gameID, thunderdome.PokerAffinityStyleTurns)
		require.NoError(t, err)

		return gameID, ids
	}
	turn := func(t *testing.T, gameID string) thunderdome.AffinityTurn {
		t.Helper()
		game, err := games.GetGameByID(gameID, facilitator)
		require.NoError(t, err)
		require.NotNil(t, game.AffinityTurn)

		return *game.AffinityTurn
	}
	holder := func(t *testing.T, gameID string) string {
		t.Helper()

		return turn(t, gameID).UserID
	}
	others := func(userID string) string {
		if userID == alice {
			return bob
		}

		return alice
	}

	t.Run("sorting is free until the facilitator switches to turns", func(t *testing.T) {
		gameID, _ := newGame(t, false, "first")
		assert.Equal(t, thunderdome.AffinityTurn{Style: thunderdome.PokerAffinityStyleFree}, turn(t, gameID))
		sorting(t, gameID)
		_, err := games.SetAffinityStyle(ctx, gameID, thunderdome.PokerAffinityStyleTurns)
		require.NoError(t, err)
		assert.Contains(t, []string{alice, bob}, holder(t, gameID), "spectators take no turns")
		_, err = games.SetAffinityStyle(ctx, gameID, thunderdome.PokerAffinityStyleFree)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerAffinityStyleFree, turn(t, gameID).Style)
		assert.Empty(t, turn(t, gameID).UserID)
		_, err = games.SetAffinityStyle(ctx, gameID, "random")
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("only the user on turn moves, once, and everyone gets a turn", func(t *testing.T) {
		gameID, ids := turns(t, "a", "b", "c", "d")
		seen := map[string]bool{}
		for i := range 3 {
			current := holder(t, gameID)
			seen[current] = true
			assert.ErrorIs(t, move(gameID, others(current), ids[i], "1"), thunderdome.ErrPokerNotYourTurn)
			card, err := games.MoveAffinityCard(ctx, gameID, current, ids[i], "1")
			require.NoError(t, err)
			require.NotNil(t, card.Turn)
			assert.Equal(t, holder(t, gameID), card.Turn.UserID)
			assert.NotEqual(t, current, card.Turn.UserID)
		}
		assert.Len(t, seen, 3, "facilitators take turns unless spectating")
		assert.True(t, seen[holder(t, gameID)], "turns go round")
	})

	t.Run("a turn can't unsize a card, and putting one back where it was doesn't use it", func(t *testing.T) {
		gameID, ids := turns(t, "a")
		require.NoError(t, move(gameID, holder(t, gameID), ids[0], "1"))
		current := holder(t, gameID)

		assert.ErrorIs(t, move(gameID, current, ids[0], ""), thunderdome.ErrPokerColumnInvalid)
		require.NoError(t, move(gameID, current, ids[0], "1"))
		assert.Equal(t, current, holder(t, gameID))
	})

	t.Run("everyone passing in a row is noticed, and a move starts the count again", func(t *testing.T) {
		gameID, ids := turns(t, "a")
		_, err := games.PassAffinityTurn(ctx, gameID, others(holder(t, gameID)))
		assert.ErrorIs(t, err, thunderdome.ErrPokerNotYourTurn)
		pass := func() *thunderdome.AffinityTurn {
			state, err := games.PassAffinityTurn(ctx, gameID, holder(t, gameID))
			require.NoError(t, err)

			return state
		}
		assert.False(t, pass().AllPassed)
		require.NoError(t, move(gameID, holder(t, gameID), ids[0], "1"))
		assert.False(t, pass().AllPassed)
		assert.False(t, pass().AllPassed)
		assert.True(t, pass().AllPassed)
		assert.True(t, turn(t, gameID).AllPassed)
	})

	t.Run("the facilitator skips, and people who leave or spectate are passed over", func(t *testing.T) {
		gameID, _ := turns(t, "a")
		first := holder(t, gameID)
		state, err := games.SkipAffinityTurn(ctx, gameID, first)
		require.NoError(t, err)
		second := state.UserID
		assert.NotEqual(t, first, second)
		assert.False(t, state.AllPassed)

		late, err := games.SkipAffinityTurn(ctx, gameID, first)
		require.NoError(t, err)
		assert.Equal(t, second, late.UserID, "a repeated skip skips nobody else")
		assert.Greater(t, late.Seq, state.Seq)

		games.RetreatUser(gameID, second)
		state, err = games.SyncAffinityTurn(ctx, gameID)
		require.NoError(t, err)
		require.NotNil(t, state, "leaving on your turn moves it on")
		third := state.UserID
		assert.NotContains(t, []string{first, second, ""}, third)

		state, err = games.SyncAffinityTurn(ctx, gameID)
		require.NoError(t, err)
		assert.Equal(t, third, state.UserID, "nothing changed")

		_, err = games.ToggleSpectator(gameID, third, true)
		require.NoError(t, err)
		state, err = games.SyncAffinityTurn(ctx, gameID)
		require.NoError(t, err)
		assert.Equal(t, first, state.UserID)
	})

	t.Run("late joiners go to the end", func(t *testing.T) {
		gameID, _ := turns(t, "a")
		late := insertUser(t, d)
		_, err := games.AddUser(gameID, late)
		require.NoError(t, err)

		order := []string{holder(t, gameID)}
		for range 3 {
			state, err := games.SkipAffinityTurn(ctx, gameID, order[len(order)-1])
			require.NoError(t, err)
			order = append(order, state.UserID)
		}
		assert.Equal(t, late, order[3])
	})

	t.Run("the facilitator puts one card to a vote in review, freezing the board", func(t *testing.T) {
		gameID, ids := newGame(t, false, "argued", "other")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "1"))
		_, err := games.StartAffinityVote(ctx, gameID, ids[0])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid, "only in review")
		review(t, gameID)
		_, _, err = games.SetVote(gameID, alice, ids[0], "2")
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected, "no vote is open yet")
		_, err = games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)
		review(t, gameID)

		_, err = games.StartAffinityVote(ctx, gameID, ids[0])
		require.NoError(t, err)
		assert.Equal(t, "1", story(t, gameID, ids[0]).Points, "a vote leaves confirmed points alone")
		assert.ErrorIs(t, move(gameID, facilitator, ids[1], "2"), thunderdome.ErrPokerVoteOpen)
		_, err = games.ConfirmAffinityEstimates(ctx, gameID)
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteOpen)
		_, err = games.StartAffinityVote(ctx, gameID, ids[1])
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteOpen)
		_, err = games.MoveAffinityVoteCard(ctx, gameID, ids[0], "2")
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteOpen, "votes are revealed first")

		_, _, err = games.SetVote(gameID, alice, ids[0], "2")
		require.NoError(t, err)
		for _, vote := range games.GetStories(gameID, bob)[0].Votes {
			assert.Empty(t, vote.VoteValue, "votes are hidden until revealed")
		}
		_, err = games.ActivateStoryVoting(gameID, ids[1])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		_, err = games.EndStoryVoting(gameID, ids[1])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		_, err = games.EndStoryVoting(gameID, ids[0])
		require.NoError(t, err)
		assert.Equal(t, "2", games.GetStories(gameID, bob)[0].Votes[0].VoteValue)
		_, err = games.EndStoryVoting(gameID, ids[0])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid, "a vote is only revealed once")

		// voting again records the first round
		_, err = games.StartAffinityVote(ctx, gameID, ids[0])
		require.NoError(t, err)
		assert.Len(t, story(t, gameID, ids[0]).PreviousRounds, 1)
		_, err = games.EndStoryVoting(gameID, ids[0])
		require.NoError(t, err)

		_, err = games.MoveAffinityVoteCard(ctx, gameID, ids[0], "")
		assert.ErrorIs(t, err, thunderdome.ErrPokerColumnInvalid)
		card, err := games.MoveAffinityVoteCard(ctx, gameID, ids[0], "2")
		require.NoError(t, err)
		assert.Equal(t, "2", card.Column)
		assert.Equal(t, "2", story(t, gameID, ids[0]).AffinityColumn)
		require.NoError(t, move(gameID, facilitator, ids[1], "2"), "the board thaws")
		game, err := games.GetGameByID(gameID, facilitator)
		require.NoError(t, err)
		assert.Empty(t, game.ActiveStoryID)
	})

	t.Run("organization, department and team settings can default to sorting in turns", func(t *testing.T) {
		orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('affinity') RETURNING id`)
		created, err := games.CreateSettings(ctx, &thunderdome.PokerSettings{
			OrganizationID: &orgID, PointAverageRounding: "ceil", VotingMode: thunderdome.PokerVotingModeAffinity,
			AffinitySortStyle: thunderdome.PokerAffinityStyleTurns,
		})
		require.NoError(t, err)
		for _, get := range []func() (*thunderdome.PokerSettings, error){
			func() (*thunderdome.PokerSettings, error) { return games.GetSettingsByOrganization(ctx, orgID) },
			func() (*thunderdome.PokerSettings, error) { return games.GetSettingsByID(ctx, created.ID) },
		} {
			settings, err := get()
			require.NoError(t, err)
			assert.Equal(t, thunderdome.PokerVotingModeAffinity, settings.VotingMode)
			assert.Equal(t, thunderdome.PokerAffinityStyleTurns, settings.AffinitySortStyle)
		}
		// clients that don't know of the style keep free sorting
		updated, err := games.UpdateOrganizationSettings(ctx, &thunderdome.PokerSettings{
			OrganizationID: &orgID, PointAverageRounding: "ceil",
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerAffinityStyleFree, updated.AffinitySortStyle)
	})

	t.Run("a game created to sort in turns starts them with sorting, and so does its clone", func(t *testing.T) {
		gameID, _ := newGame(t, false, "first")
		_, err := games.SetAffinityStyle(ctx, gameID, thunderdome.PokerAffinityStyleTurns)
		require.NoError(t, err)
		assert.Empty(t, turn(t, gameID).UserID, "nobody is on turn in setup")

		clone, err := games.CopyGame(ctx, gameID, facilitator, "clone", false)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerAffinityStyleTurns, turn(t, clone.ID).Style)

		sorting(t, gameID)
		assert.NotEmpty(t, holder(t, gameID))
	})

	t.Run("a column the game no longer allows points nothing", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "3"))
		require.NoError(t, games.UpdateGame(gameID, "integration", []string{"1", "2"}, true, "ceil", false, "", "", "",
			thunderdome.PokerVoteTimer{}))
		review(t, gameID)

		estimates, err := games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)
		assert.Empty(t, estimates)
		assert.Equal(t, "", story(t, gameID, ids[0]).Points)
	})

	t.Run("an ended game is left alone", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)
		_, _, err := games.EndGame(ctx, gameID, "Completed")
		require.NoError(t, err)

		assert.ErrorIs(t, move(gameID, alice, ids[0], "1"), thunderdome.ErrPokerPhaseInvalid)
		assert.ErrorIs(t, games.SetAffinityPhase(ctx, gameID, thunderdome.PokerAffinityPhaseReview),
			thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("stories aren't voted on or pointed one at a time", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)

		_, err := games.ActivateStoryVoting(gameID, ids[0])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		_, err = games.FinalizeStory(gameID, ids[0], "1")
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		_, err = games.SkipStory(gameID, ids[0])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		_, err = games.EndStoryVoting(gameID, ids[0])
		assert.ErrorIs(t, err, thunderdome.ErrPokerPhaseInvalid)
		_, _, err = games.SetVote(gameID, alice, ids[0], "1")
		assert.ErrorIs(t, err, thunderdome.ErrPokerVoteRejected)
		assert.ErrorIs(t, games.OpenAsyncVoting(ctx, gameID, nil), thunderdome.ErrPokerPhaseInvalid)
	})

	t.Run("a copy starts in setup with every card unsized and unpointed", func(t *testing.T) {
		gameID, ids := newGame(t, false, "first")
		sorting(t, gameID)
		require.NoError(t, move(gameID, alice, ids[0], "3"))
		review(t, gameID)
		_, err := games.ConfirmAffinityEstimates(ctx, gameID)
		require.NoError(t, err)

		copied, err := games.CopyGame(ctx, gameID, facilitator, "copy", true)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PokerVotingModeAffinity, copied.VotingMode)
		require.NotNil(t, copied.AffinityPhase)
		assert.Equal(t, thunderdome.PokerAffinityPhaseSetup, *copied.AffinityPhase)
		require.Len(t, copied.Stories, 1)
		assert.Equal(t, "", copied.Stories[0].AffinityColumn)
		assert.Equal(t, "", copied.Stories[0].Points)
	})
}
