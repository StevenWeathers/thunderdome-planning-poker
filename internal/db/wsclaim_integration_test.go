package db_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wsclaim"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

func TestWebsocketClaims(t *testing.T) {
	d := testDB(t)
	// two services on one database stand in for two nodes
	nodeA := &wsclaim.Service{DB: d.DB, Logger: d.Logger, Namespace: "retro", TTL: 400 * time.Millisecond}
	nodeB := &wsclaim.Service{DB: d.DB, Logger: d.Logger, Namespace: "retro", TTL: 400 * time.Millisecond}

	t.Run("a claim is held against other users on any node, and renewed by its owner", func(t *testing.T) {
		require.NoError(t, nodeA.Claim("room1", "item", "ann"))
		assert.ErrorIs(t, nodeB.Claim("room1", "item", "bob"), wshub.ErrClaimed)
		assert.ErrorIs(t, nodeB.Check("room1", "item", "bob"), wshub.ErrClaimed)
		assert.NoError(t, nodeB.Check("room1", "item", "ann"))
		assert.NoError(t, nodeA.Claim("room1", "item", "ann"))
	})

	t.Run("rooms, keys and games are separate", func(t *testing.T) {
		require.NoError(t, nodeA.Claim("room2", "item", "ann"))
		assert.NoError(t, nodeB.Claim("room2", "other", "bob"))
		assert.NoError(t, nodeB.Claim("room3", "item", "bob"))
		other := &wsclaim.Service{DB: d.DB, Logger: d.Logger, Namespace: "storyboard"}
		assert.NoError(t, other.Claim("room2", "item", "bob"))
	})

	t.Run("only the owner releases", func(t *testing.T) {
		require.NoError(t, nodeA.Claim("room4", "item", "ann"))
		assert.False(t, nodeB.Release("room4", "item", "bob"))
		assert.True(t, nodeB.Release("room4", "item", "ann"))
		assert.False(t, nodeB.Release("room4", "item", "ann"))
		assert.NoError(t, nodeB.Claim("room4", "item", "bob"))
	})

	t.Run("releasing a user frees all they hold in the room and nothing else", func(t *testing.T) {
		require.NoError(t, nodeA.Claim("room5", "one", "ann"))
		require.NoError(t, nodeA.Claim("room5", "two", "ann"))
		require.NoError(t, nodeA.Claim("room5", "three", "bob"))
		require.NoError(t, nodeA.Claim("room6", "one", "ann"))

		nodeB.ReleaseUser("room5", "ann")

		assert.NoError(t, nodeB.Claim("room5", "one", "bob"))
		assert.NoError(t, nodeB.Claim("room5", "two", "bob"))
		assert.ErrorIs(t, nodeB.Claim("room5", "three", "ann"), wshub.ErrClaimed)
		assert.ErrorIs(t, nodeB.Claim("room6", "one", "bob"), wshub.ErrClaimed)
	})

	t.Run("a claim nobody renews is free again", func(t *testing.T) {
		require.NoError(t, nodeA.Claim("room7", "item", "ann"))
		require.ErrorIs(t, nodeB.Claim("room7", "item", "bob"), wshub.ErrClaimed)

		time.Sleep(500 * time.Millisecond)

		assert.NoError(t, nodeB.Check("room7", "item", "bob"))
		assert.NoError(t, nodeB.Claim("room7", "item", "bob"))
		assert.ErrorIs(t, nodeA.Claim("room7", "item", "ann"), wshub.ErrClaimed)
	})

	t.Run("of many claiming at once exactly one wins", func(t *testing.T) {
		long := &wsclaim.Service{DB: d.DB, Logger: d.Logger, Namespace: "retro"}
		var wins atomic.Int32
		var wg sync.WaitGroup
		for _, user := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if long.Claim("room8", "item", user) == nil {
					wins.Add(1)
				}
			}()
		}
		wg.Wait()

		assert.Equal(t, int32(1), wins.Load())
	})
}
