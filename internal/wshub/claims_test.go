package wshub

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	roomA = "room-a"
	roomB = "room-b"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func testClaims() (*Claims, *clock) {
	clk := &clock{now: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
	c := NewClaims()
	c.now = clk.Now

	return c, clk
}

func TestClaims(t *testing.T) {
	t.Run("a held claim refuses everyone else", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))

		assert.ErrorIs(t, c.Claim(roomA, "a", "bob"), ErrClaimed)
		assert.ErrorIs(t, c.Check(roomA, "a", "bob"), ErrClaimed)
		assert.NoError(t, c.Check(roomA, "a", "alice"))
	})

	t.Run("other keys and rooms are not affected", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))

		assert.NoError(t, c.Claim(roomA, "b", "bob"))
		assert.NoError(t, c.Claim(roomB, "a", "bob"))
	})

	t.Run("one user can hold several keys", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))
		require.NoError(t, c.Claim(roomA, "b", "alice"))

		assert.ErrorIs(t, c.Check(roomA, "a", "bob"), ErrClaimed)
		assert.ErrorIs(t, c.Check(roomA, "b", "bob"), ErrClaimed)
	})

	t.Run("the holder renews and the claim outlives the original ttl", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))

		clk.now = clk.now.Add(claimTTL - time.Second)
		require.NoError(t, c.Claim(roomA, "a", "alice"))
		clk.now = clk.now.Add(claimTTL - time.Second)

		assert.ErrorIs(t, c.Check(roomA, "a", "bob"), ErrClaimed)
	})

	t.Run("a claim nobody renews frees itself", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))

		clk.now = clk.now.Add(claimTTL)

		assert.NoError(t, c.Check(roomA, "a", "bob"))
		assert.NoError(t, c.Claim(roomA, "a", "bob"))
	})

	t.Run("only the holder can release", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))

		assert.False(t, c.Release(roomA, "a", "bob"))
		assert.ErrorIs(t, c.Check(roomA, "a", "bob"), ErrClaimed)
		assert.True(t, c.Release(roomA, "a", "alice"))
		assert.False(t, c.Release(roomA, "a", "alice"), "already released")
		assert.NoError(t, c.Claim(roomA, "a", "bob"))
	})

	t.Run("an expired claim can't be released", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))

		clk.now = clk.now.Add(claimTTL)

		assert.False(t, c.Release(roomA, "a", "alice"), "nothing is held to tell anyone about")
	})

	t.Run("a user leaving frees everything they held in that room only", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))
		require.NoError(t, c.Claim(roomA, "b", "alice"))
		require.NoError(t, c.Claim(roomA, "c", "bob"))
		require.NoError(t, c.Claim(roomB, "a", "alice"))

		c.ReleaseUser(roomA, "alice")

		assert.NoError(t, c.Check(roomA, "a", "bob"))
		assert.NoError(t, c.Check(roomA, "b", "bob"))
		assert.ErrorIs(t, c.Check(roomA, "c", "alice"), ErrClaimed)
		assert.ErrorIs(t, c.Check(roomB, "a", "bob"), ErrClaimed)
	})

	t.Run("nothing is left over once everything is released or expired", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.Claim(roomA, "a", "alice"))
		require.NoError(t, c.Claim(roomB, "a", "alice"))
		c.Release(roomA, "a", "alice")
		clk.now = clk.now.Add(claimTTL)
		_ = c.Check(roomB, "a", "bob")

		assert.Empty(t, c.byRoom)
	})
}

func TestHubReleasesClaimsWithTheLastConnection(t *testing.T) {
	hub := NewHub(nil, Config{}, nil, nil, nil, nil)
	go hub.Run()
	// a request is only answered once the hub has handled the one before it
	leave := func(sub Subscription) {
		hub.Unregister(sub)
		hub.RoomExists(sub.RoomID)
	}

	// the hub closes the sockets of those who leave, so they need real ones
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil); err == nil {
			_, _, _ = ws.ReadMessage()
			_ = ws.Close()
		}
	}))
	t.Cleanup(server.Close)
	socket := func() *websocket.Conn {
		ws, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = ws.Close() })
		_ = response.Body.Close()
		return ws
	}

	firstTab := hub.NewSubscriber(socket(), "alice", roomA)
	secondTab := hub.NewSubscriber(socket(), "alice", roomA)
	hub.NewSubscriber(socket(), "bob", roomA)
	elsewhere := hub.NewSubscriber(socket(), "alice", roomB)
	require.NoError(t, hub.Claims().Claim(roomA, "a", "alice"))
	require.NoError(t, hub.Claims().Claim(roomB, "a", "alice"))

	leave(firstTab)
	assert.ErrorIs(t, hub.Claims().Check(roomA, "a", "bob"), ErrClaimed, "still connected in another tab")

	leave(secondTab)
	assert.NoError(t, hub.Claims().Check(roomA, "a", "bob"), "the last tab closed")
	assert.ErrorIs(t, hub.Claims().Check(roomB, "a", "bob"), ErrClaimed, "other rooms keep theirs")

	// a connection the hub already dropped, as when access is revoked, still releases when it unregisters
	hub.DisconnectWhere(func(roomID string, userID string) bool { return roomID == roomB && userID == "alice" })
	hub.RoomExists(roomB)
	leave(elsewhere)
	assert.NoError(t, hub.Claims().Check(roomB, "a", "bob"))
}
