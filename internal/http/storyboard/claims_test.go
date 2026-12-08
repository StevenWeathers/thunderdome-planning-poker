package storyboard

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	boardA = "board-a"
	boardB = "board-b"
	storyA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	storyB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func testClaims() (*claims, *clock) {
	clk := &clock{now: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
	c := newClaims()
	c.now = clk.Now

	return c, clk
}

type moveStub struct {
	StoryboardDataSvc
	moved    int
	assigned int
	hidden   bool
}

func (m *moveStub) StoryHiddenFrom(context.Context, string, string, string) (bool, error) {
	return m.hidden, nil
}

func (m *moveStub) MoveStoryboardStory(string, string, string, string, string, string) ([]*thunderdome.StoryboardGoal, error) {
	m.moved++
	return make([]*thunderdome.StoryboardGoal, 0), nil
}

func (m *moveStub) AssignStoryRelease(context.Context, string, string, string, string) ([]*thunderdome.StoryboardGoal, error) {
	m.assigned++
	return make([]*thunderdome.StoryboardGoal, 0), nil
}

func TestClaims(t *testing.T) {
	t.Run("a held claim refuses everyone else", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(boardA, storyA, "alice"))

		assert.ErrorIs(t, c.acquire(boardA, storyA, "bob"), thunderdome.ErrStoryboardStoryLocked)
		assert.ErrorIs(t, c.check(boardA, storyA, "bob"), thunderdome.ErrStoryboardStoryLocked)
		assert.NoError(t, c.check(boardA, storyA, "alice"))
	})

	t.Run("other stories and storyboards are not affected", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(boardA, storyA, "alice"))

		assert.NoError(t, c.acquire(boardA, storyB, "bob"))
		assert.NoError(t, c.acquire(boardB, storyA, "bob"))
	})

	t.Run("the holder renews and the claim outlives the original ttl", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.acquire(boardA, storyA, "alice"))

		clk.now = clk.now.Add(claimTTL - time.Second)
		require.NoError(t, c.acquire(boardA, storyA, "alice"))
		clk.now = clk.now.Add(claimTTL - time.Second)

		assert.ErrorIs(t, c.check(boardA, storyA, "bob"), thunderdome.ErrStoryboardStoryLocked)
	})

	t.Run("a claim that is not renewed frees itself", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.acquire(boardA, storyA, "alice"))

		clk.now = clk.now.Add(claimTTL)

		assert.NoError(t, c.check(boardA, storyA, "bob"))
		assert.NoError(t, c.acquire(boardA, storyA, "bob"))
	})

	t.Run("only the holder releases", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(boardA, storyA, "alice"))

		assert.False(t, c.release(boardA, storyA, "bob"))
		assert.True(t, c.release(boardA, storyA, "alice"))
		assert.False(t, c.release(boardA, storyA, "alice"))
		assert.NoError(t, c.acquire(boardA, storyA, "bob"))
	})

	t.Run("a user who leaves lets go of everything", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(boardA, storyA, "alice"))
		require.NoError(t, c.acquire(boardA, storyB, "bob"))

		c.releaseUser(boardA, "alice")

		assert.NoError(t, c.acquire(boardA, storyA, "bob"))
		assert.ErrorIs(t, c.acquire(boardA, storyB, "alice"), thunderdome.ErrStoryboardStoryLocked)
	})

	t.Run("a nil claims refuses nothing", func(t *testing.T) {
		var c *claims

		assert.NoError(t, c.acquire(boardA, storyA, "alice"))
		assert.NoError(t, c.check(boardA, storyA, "alice"))
		assert.False(t, c.release(boardA, storyA, "alice"))
		assert.NotPanics(t, func() { c.releaseUser(boardA, "alice") })
	})
}

func TestStoryDragClaims(t *testing.T) {
	ctx := context.Background()
	start := func(story string) string { return `{"storyId":"` + story + `","dragging":true}` }
	end := func(story string) string { return `{"storyId":"` + story + `","dragging":false}` }

	t.Run("a second person can't drag a story that is held", func(t *testing.T) {
		s := &Service{StoryboardService: &moveStub{}, states: newRoomStates(), claims: newClaims()}

		_, msg, err, _ := s.DraggingStory(ctx, boardA, "alice", start(storyA))
		require.NoError(t, err)
		assert.NotEmpty(t, msg)

		_, msg, err, _ = s.DraggingStory(ctx, boardA, "bob", start(storyA))
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryLocked)
		assert.Empty(t, msg)
	})

	t.Run("letting go tells the room only when there was a claim", func(t *testing.T) {
		s := &Service{StoryboardService: &moveStub{}, states: newRoomStates(), claims: newClaims()}

		_, msg, err, _ := s.DraggingStory(ctx, boardA, "alice", end(storyA))
		require.NoError(t, err)
		assert.Empty(t, msg, "nothing was held")

		_, _, err, _ = s.DraggingStory(ctx, boardA, "alice", start(storyA))
		require.NoError(t, err)
		_, msg, err, _ = s.DraggingStory(ctx, boardA, "bob", end(storyA))
		require.NoError(t, err)
		assert.Empty(t, msg, "bob doesn't hold it")

		_, msg, err, _ = s.DraggingStory(ctx, boardA, "alice", end(storyA))
		require.NoError(t, err)
		assert.Equal(t, "story_dragging", decode(t, msg).Type)
	})

	t.Run("a move under someone else's claim is refused and saves nothing", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{StoryboardService: stub, states: newRoomStates(), claims: newClaims()}
		_, _, _, _ = s.DraggingStory(ctx, boardA, "alice", start(storyA))

		move := `{"storyId":"` + storyA + `","goalId":"g","columnId":"c","placeBefore":""}`
		_, _, err, _ := s.MoveStory(ctx, boardA, "bob", move)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryLocked)
		_, _, err, _ = s.AssignStoryRelease(ctx, boardA, "bob", `{"storyId":"`+storyA+`","releaseId":""}`)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryLocked)
		assert.Zero(t, stub.moved+stub.assigned)

		_, _, err, _ = s.MoveStory(ctx, boardA, "alice", move)
		require.NoError(t, err)
		assert.Equal(t, 1, stub.moved)
		assert.NoError(t, s.claims.check(boardA, storyA, "bob"), "the drop lets go of the claim")
	})

}
