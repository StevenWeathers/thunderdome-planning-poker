package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardWorkshop checks the state a facilitator runs a workshop with.
func TestStoryboardWorkshop(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner, alice, bob := insertUser(t, d), insertUser(t, d), insertUser(t, d)

	// a storyboard with a goal and a column to add stories to
	newBoard := func(t *testing.T) (boardID string, goalID string, columnID string) {
		t.Helper()
		boardID = insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'workshop') RETURNING id`, owner)
		goalID = insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
		columnID = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)

		return boardID, goalID, columnID
	}

	t.Run("a storyboard that has had no workshop has the defaults", func(t *testing.T) {
		boardID, _, _ := newBoard(t)

		w, err := svc.GetStoryboardWorkshop(ctx, boardID, alice)

		require.NoError(t, err)
		assert.Nil(t, w.TimerEndsAt)
		assert.False(t, w.EditingPaused)
		assert.False(t, w.Brainstorm)
		assert.Equal(t, thunderdome.StoryboardDotStateOff, w.DotState)
		assert.Equal(t, thunderdome.StoryboardDotsDefault, w.DotsPerUser)
	})

	t.Run("the timer runs for the seconds asked and can be stopped", func(t *testing.T) {
		boardID, _, _ := newBoard(t)

		require.ErrorIs(t, svc.StartStoryboardTimer(ctx, boardID, 1), thunderdome.ErrStoryboardTimerInvalid)
		require.NoError(t, svc.StartStoryboardTimer(ctx, boardID, 300))

		w, err := svc.GetStoryboardWorkshop(ctx, boardID, "")
		require.NoError(t, err)
		require.NotNil(t, w.TimerEndsAt)
		assert.Equal(t, 300, w.TimerSeconds)
		assert.WithinDuration(t, time.Now().Add(300*time.Second), *w.TimerEndsAt, 10*time.Second)

		require.NoError(t, svc.StopStoryboardTimer(ctx, boardID))
		w, err = svc.GetStoryboardWorkshop(ctx, boardID, "")
		require.NoError(t, err)
		assert.Nil(t, w.TimerEndsAt)
	})

	t.Run("pausing editing is kept", func(t *testing.T) {
		boardID, _, _ := newBoard(t)

		require.NoError(t, svc.SetStoryboardEditingPaused(ctx, boardID, true))
		w, _ := svc.GetStoryboardWorkshop(ctx, boardID, "")
		assert.True(t, w.EditingPaused)

		require.NoError(t, svc.SetStoryboardEditingPaused(ctx, boardID, false))
		w, _ = svc.GetStoryboardWorkshop(ctx, boardID, "")
		assert.False(t, w.EditingPaused)
	})

	t.Run("a workshop of a storyboard that is not there can't be changed", func(t *testing.T) {
		err := svc.SetStoryboardEditingPaused(ctx, "00000000-0000-4000-8000-000000000000", true)

		assert.Error(t, err)
	})

	t.Run("stories added in a brainstorm are hidden from others until they are revealed", func(t *testing.T) {
		boardID, goalID, columnID := newBoard(t)
		require.NoError(t, svc.SetStoryboardBrainstorm(ctx, boardID, true))

		mine, err := svc.CreateStoryboardStory(boardID, goalID, columnID, alice, nil, "")
		require.NoError(t, err)
		_, err = svc.CreateStoryboardStory(boardID, goalID, columnID, bob, nil, "")
		require.NoError(t, err)
		_, err = svc.ReviseStoryName(boardID, alice, mine.ID, "Alice's idea")
		require.NoError(t, err)

		forAlice, err := svc.GetStoryboardByID(boardID, alice)
		require.NoError(t, err)
		forBob, err := svc.GetStoryboardByID(boardID, bob)
		require.NoError(t, err)
		aliceView := storiesByID(forAlice.Goals)
		bobView := storiesByID(forBob.Goals)

		assert.Equal(t, "Alice's idea", aliceView[mine.ID].Name)
		assert.False(t, aliceView[mine.ID].Masked)
		assert.True(t, bobView[mine.ID].Masked)
		assert.Empty(t, bobView[mine.ID].Name)
		assert.Equal(t, 2, forBob.Workshop.HiddenCount)

		hidden, err := svc.StoryHiddenFrom(ctx, boardID, mine.ID, bob)
		require.NoError(t, err)
		assert.True(t, hidden)
		hidden, err = svc.StoryHiddenFrom(ctx, boardID, mine.ID, alice)
		require.NoError(t, err)
		assert.False(t, hidden)

		goals, err := svc.RevealStoryboardStories(ctx, boardID)
		require.NoError(t, err)
		for _, story := range storiesByID(goals) {
			assert.False(t, story.Hidden)
		}
		forBob, _ = svc.GetStoryboardByID(boardID, bob)
		assert.Equal(t, "Alice's idea", storiesByID(forBob.Goals)[mine.ID].Name)
		assert.Zero(t, forBob.Workshop.HiddenCount)
	})

	t.Run("the storyboard sent to a room is left for each person's connection to hide from", func(t *testing.T) {
		boardID, goalID, columnID := newBoard(t)
		require.NoError(t, svc.SetStoryboardBrainstorm(ctx, boardID, true))
		story, err := svc.CreateStoryboardStory(boardID, goalID, columnID, alice, nil, "")
		require.NoError(t, err)
		_, err = svc.ReviseStoryName(boardID, alice, story.ID, "Alice's idea")
		require.NoError(t, err)

		forRoom, err := svc.GetStoryboardByID(boardID, "")
		require.NoError(t, err)

		got := storiesByID(forRoom.Goals)[story.ID]
		assert.True(t, got.Hidden)
		assert.False(t, got.Masked)
		assert.Equal(t, "Alice's idea", got.Name)
		assert.Equal(t, alice, *got.AuthorID)
	})

	t.Run("stories added outside a brainstorm are not hidden", func(t *testing.T) {
		boardID, goalID, columnID := newBoard(t)

		story, err := svc.CreateStoryboardStory(boardID, goalID, columnID, alice, nil, "")
		require.NoError(t, err)

		hidden, err := svc.StoryHiddenFrom(ctx, boardID, story.ID, bob)
		require.NoError(t, err)
		assert.False(t, hidden)
	})

	t.Run("a story that is not of the storyboard counts as hidden", func(t *testing.T) {
		boardID, _, _ := newBoard(t)

		hidden, err := svc.StoryHiddenFrom(ctx, boardID, "00000000-0000-4000-8000-000000000000", alice)
		require.NoError(t, err)
		assert.True(t, hidden)
		hidden, _ = svc.StoryHiddenFrom(ctx, boardID, "nope", alice)
		assert.True(t, hidden)
	})

	t.Run("dot voting gives each person their dots, keeps them private and reveals the counts", func(t *testing.T) {
		boardID, goalID, columnID := newBoard(t)
		first, err := svc.CreateStoryboardStory(boardID, goalID, columnID, owner, nil, "")
		require.NoError(t, err)
		second, err := svc.CreateStoryboardStory(boardID, goalID, columnID, owner, nil, "")
		require.NoError(t, err)

		// closed until a round is started
		_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, first.ID, true)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDotVotingClosed)
		require.ErrorIs(t, svc.StartStoryboardDotVoting(ctx, boardID, 0), thunderdome.ErrStoryboardDotsInvalid)
		require.NoError(t, svc.StartStoryboardDotVoting(ctx, boardID, 3))

		for _, storyID := range []string{first.ID, first.ID, second.ID} {
			_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, storyID, true)
			require.NoError(t, err)
		}
		_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, second.ID, true)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNoDotsLeft)
		mine, err := svc.ChangeStoryboardDot(ctx, boardID, bob, first.ID, true)
		require.NoError(t, err)
		assert.Equal(t, map[string]int{first.ID: 1}, mine)

		// taking one back frees it
		mine, err = svc.ChangeStoryboardDot(ctx, boardID, alice, first.ID, false)
		require.NoError(t, err)
		assert.Equal(t, map[string]int{first.ID: 1, second.ID: 1}, mine)
		_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, "nope", true)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryNotFound)

		// while voting nobody is told what anyone else put
		w, err := svc.GetStoryboardWorkshop(ctx, boardID, bob)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.StoryboardDotStateVoting, w.DotState)
		assert.Equal(t, map[string]int{first.ID: 1}, w.MyDots)
		assert.Empty(t, w.Counts)

		require.NoError(t, svc.RevealStoryboardDots(ctx, boardID))
		assert.ErrorIs(t, svc.RevealStoryboardDots(ctx, boardID), thunderdome.ErrStoryboardDotVotingClosed)
		w, err = svc.GetStoryboardWorkshop(ctx, boardID, bob)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.StoryboardDotStateRevealed, w.DotState)
		assert.Equal(t, map[string]int{first.ID: 2, second.ID: 1}, w.Counts)
		_, err = svc.ChangeStoryboardDot(ctx, boardID, bob, second.ID, true)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDotVotingClosed)

		require.NoError(t, svc.EndStoryboardDotVoting(ctx, boardID))
		w, _ = svc.GetStoryboardWorkshop(ctx, boardID, bob)
		assert.Equal(t, thunderdome.StoryboardDotStateOff, w.DotState)
		assert.Empty(t, w.Counts)
		assert.Empty(t, w.MyDots)
	})

	t.Run("a new round starts without the dots of the last", func(t *testing.T) {
		boardID, goalID, columnID := newBoard(t)
		story, err := svc.CreateStoryboardStory(boardID, goalID, columnID, owner, nil, "")
		require.NoError(t, err)
		require.NoError(t, svc.StartStoryboardDotVoting(ctx, boardID, 2))
		_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, story.ID, true)
		require.NoError(t, err)

		require.NoError(t, svc.StartStoryboardDotVoting(ctx, boardID, 2))

		w, err := svc.GetStoryboardWorkshop(ctx, boardID, alice)
		require.NoError(t, err)
		assert.Empty(t, w.MyDots)
	})

	t.Run("dots can't go on a story that is hidden from the voter", func(t *testing.T) {
		boardID, goalID, columnID := newBoard(t)
		require.NoError(t, svc.SetStoryboardBrainstorm(ctx, boardID, true))
		secret, err := svc.CreateStoryboardStory(boardID, goalID, columnID, alice, nil, "")
		require.NoError(t, err)
		require.NoError(t, svc.StartStoryboardDotVoting(ctx, boardID, 2))

		_, err = svc.ChangeStoryboardDot(ctx, boardID, bob, secret.ID, true)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryNotFound)
		_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, secret.ID, true)
		assert.NoError(t, err)
	})

	t.Run("dots are only for stories of the storyboard", func(t *testing.T) {
		boardID, _, _ := newBoard(t)
		otherBoard, goalID, columnID := newBoard(t)
		foreign, err := svc.CreateStoryboardStory(otherBoard, goalID, columnID, owner, nil, "")
		require.NoError(t, err)
		require.NoError(t, svc.StartStoryboardDotVoting(ctx, boardID, 2))

		_, err = svc.ChangeStoryboardDot(ctx, boardID, alice, foreign.ID, true)

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryNotFound)
	})
}
