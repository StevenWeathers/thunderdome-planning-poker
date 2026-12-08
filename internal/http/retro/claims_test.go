package retro

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	retroA = "11111111-1111-1111-1111-111111111111"
	retroB = "22222222-2222-2222-2222-222222222222"
	itemA  = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	itemB  = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	groupA = "cccccccc-cccc-cccc-cccc-cccccccccccc"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func testClaims() (*claims, *clock) {
	clk := &clock{now: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
	c := newClaims()
	c.now = clk.Now

	return c, clk
}

func TestClaims(t *testing.T) {
	t.Run("a held claim refuses everyone else", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))

		assert.ErrorIs(t, c.acquire(retroA, claimItem, itemA, "bob"), thunderdome.ErrRetroItemLocked)
		assert.ErrorIs(t, c.check(retroA, claimItem, itemA, "bob"), thunderdome.ErrRetroItemLocked)
		assert.NoError(t, c.check(retroA, claimItem, itemA, "alice"))
	})

	t.Run("other items, groups and retros are not affected", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))

		assert.NoError(t, c.acquire(retroA, claimItem, itemB, "bob"))
		assert.NoError(t, c.acquire(retroB, claimItem, itemA, "bob"))
		assert.NoError(t, c.acquire(retroA, claimGroup, itemA, "bob"), "same id, different kind")
	})

	t.Run("groups report their own error", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(retroA, claimGroup, groupA, "alice"))

		assert.ErrorIs(t, c.acquire(retroA, claimGroup, groupA, "bob"), thunderdome.ErrRetroGroupLocked)
	})

	t.Run("the holder renews and the claim outlives the original ttl", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))

		clk.now = clk.now.Add(claimTTL - time.Second)
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))
		clk.now = clk.now.Add(claimTTL - time.Second)

		assert.ErrorIs(t, c.check(retroA, claimItem, itemA, "bob"), thunderdome.ErrRetroItemLocked)
	})

	t.Run("a claim nobody renews frees itself", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))

		clk.now = clk.now.Add(claimTTL)

		assert.NoError(t, c.check(retroA, claimItem, itemA, "bob"))
		assert.NoError(t, c.acquire(retroA, claimItem, itemA, "bob"))
		assert.Empty(t, c.byRetro[retroB])
	})

	t.Run("only the holder can release", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))

		assert.False(t, c.release(retroA, claimItem, itemA, "bob"))
		assert.ErrorIs(t, c.check(retroA, claimItem, itemA, "bob"), thunderdome.ErrRetroItemLocked)
		assert.True(t, c.release(retroA, claimItem, itemA, "alice"))
		assert.False(t, c.release(retroA, claimItem, itemA, "alice"), "already released")
		assert.NoError(t, c.acquire(retroA, claimItem, itemA, "bob"))
	})

	t.Run("a user leaving frees everything they held in that retro only", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))
		require.NoError(t, c.acquire(retroA, claimGroup, groupA, "alice"))
		require.NoError(t, c.acquire(retroA, claimItem, itemB, "bob"))
		require.NoError(t, c.acquire(retroB, claimItem, itemA, "alice"))

		c.releaseUser(retroA, "alice")

		assert.NoError(t, c.check(retroA, claimItem, itemA, "bob"))
		assert.NoError(t, c.check(retroA, claimGroup, groupA, "bob"))
		assert.ErrorIs(t, c.check(retroA, claimItem, itemB, "alice"), thunderdome.ErrRetroItemLocked)
		assert.ErrorIs(t, c.check(retroB, claimItem, itemA, "bob"), thunderdome.ErrRetroItemLocked)
	})

	t.Run("nothing is left over once everything is released", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))
		c.release(retroA, claimItem, itemA, "alice")

		assert.Empty(t, c.byRetro)
	})

	t.Run("a nil table refuses nothing", func(t *testing.T) {
		var c *claims

		assert.NoError(t, c.acquire(retroA, claimItem, itemA, "alice"))
		assert.NoError(t, c.check(retroA, claimItem, itemA, "bob"))
		assert.False(t, c.release(retroA, claimItem, itemA, "alice"))
		c.releaseUser(retroA, "alice")
	})
}

type moveStub struct {
	RetroDataSvc
	moved []string
}

func (s *moveStub) GroupRetroItem(_ string, itemID string, groupID string) (thunderdome.RetroGroupMove, error) {
	s.moved = append(s.moved, itemID)
	return thunderdome.RetroGroupMove{Item: thunderdome.RetroItem{ID: itemID, GroupID: groupID}}, nil
}

func (s *moveStub) GroupNameChange(_ string, groupID string, name string) (thunderdome.RetroGroup, error) {
	return thunderdome.RetroGroup{ID: groupID, Name: name}, nil
}

func (s *moveStub) RetroRetreatUser(string, string) []*thunderdome.RetroUser {
	return []*thunderdome.RetroUser{}
}

func TestClaimEvents(t *testing.T) {
	ctx := context.Background()
	itemValue := `{"itemId":"` + itemA + `"}`
	groupValue := `{"groupId":"` + groupA + `"}`

	t.Run("starting a drag tells everyone who is dragging", func(t *testing.T) {
		s := &Service{claims: newClaims()}

		_, msg, err, _ := s.ItemDragStart(ctx, retroA, "alice", itemValue)

		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"item_drag_started","value":"{\"itemId\":\"`+itemA+`\"}","userId":"alice"}`, string(msg))
	})

	t.Run("a second user can't start dragging the same card", func(t *testing.T) {
		s := &Service{claims: newClaims()}
		_, _, err, _ := s.ItemDragStart(ctx, retroA, "alice", itemValue)
		require.NoError(t, err)

		_, msg, err, _ := s.ItemDragStart(ctx, retroA, "bob", itemValue)

		assert.ErrorIs(t, err, thunderdome.ErrRetroItemLocked)
		assert.Nil(t, msg)
	})

	t.Run("ending a drag tells everyone only when the user held it", func(t *testing.T) {
		s := &Service{claims: newClaims()}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		_, msg, err, _ := s.ItemDragEnd(ctx, retroA, "bob", itemValue)
		require.NoError(t, err)
		assert.Nil(t, msg, "bob held nothing")

		_, msg, err, _ = s.ItemDragEnd(ctx, retroA, "alice", itemValue)
		require.NoError(t, err)
		assert.Contains(t, string(msg), "item_drag_ended")

		_, msg, err, _ = s.ItemDragEnd(ctx, retroA, "alice", itemValue)
		require.NoError(t, err)
		assert.Nil(t, msg, "already released")
	})

	t.Run("moving a card someone else is dragging is refused", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{claims: newClaims(), RetroService: stub}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		_, msg, err, _ := s.GroupItem(ctx, retroA, "bob", `{"itemId":"`+itemA+`","groupId":"`+groupA+`"}`)

		assert.ErrorIs(t, err, thunderdome.ErrRetroItemLocked)
		assert.Nil(t, msg)
		assert.Empty(t, stub.moved)
	})

	t.Run("dropping a card releases the claim", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{claims: newClaims(), RetroService: stub}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		_, _, err, _ := s.GroupItem(ctx, retroA, "alice", `{"itemId":"`+itemA+`","groupId":"`+groupA+`"}`)
		require.NoError(t, err)

		_, _, err, _ = s.ItemDragStart(ctx, retroA, "bob", itemValue)
		assert.NoError(t, err)
	})

	t.Run("a card nobody is dragging moves as before", func(t *testing.T) {
		stub := &moveStub{}
		s := &Service{claims: newClaims(), RetroService: stub}

		_, msg, err, _ := s.GroupItem(ctx, retroA, "bob", `{"itemId":"`+itemA+`","groupId":"`+groupA+`"}`)

		require.NoError(t, err)
		assert.Contains(t, string(msg), "item_moved")
	})

	t.Run("renaming a group someone else is renaming is refused", func(t *testing.T) {
		s := &Service{claims: newClaims(), RetroService: &moveStub{}}
		_, msg, err, _ := s.GroupEditStart(ctx, retroA, "alice", groupValue)
		require.NoError(t, err)
		assert.Contains(t, string(msg), "group_edit_started")

		_, msg, err, _ = s.GroupNameChange(ctx, retroA, "bob", `{"groupId":"`+groupA+`","name":"Mine"}`)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupLocked)
		assert.Nil(t, msg)

		_, _, err, _ = s.GroupNameChange(ctx, retroA, "alice", `{"groupId":"`+groupA+`","name":"Hers"}`)
		assert.NoError(t, err)
		_, _, err, _ = s.GroupEditStart(ctx, retroA, "bob", groupValue)
		assert.NoError(t, err, "alice's save released it")
	})

	t.Run("leaving the retro releases what the user held", func(t *testing.T) {
		s := &Service{claims: newClaims(), RetroService: &moveStub{}}
		_, _, _, _ = s.ItemDragStart(ctx, retroA, "alice", itemValue)

		s.RetreatUser(retroA, "alice")

		_, _, err, _ := s.ItemDragStart(ctx, retroA, "bob", itemValue)
		assert.NoError(t, err)
	})

	t.Run("ids must be ids", func(t *testing.T) {
		s := &Service{claims: newClaims()}

		for _, value := range []string{`{}`, `{"itemId":"not-a-uuid"}`, `{"itemId":""}`, `nope`} {
			_, msg, err, _ := s.ItemDragStart(ctx, retroA, "alice", value)
			assert.Error(t, err, value)
			assert.Nil(t, msg)
		}
	})
}

func (s *moveStub) GetRetroPhaseGuard(context.Context, string, string) (thunderdome.RetroPhaseGuard, error) {
	return thunderdome.RetroPhaseGuard{Phase: "group"}, nil
}
