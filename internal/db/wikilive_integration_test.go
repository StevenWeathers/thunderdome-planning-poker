package db_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dbwikilive "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
)

func TestWikiLiveStore(t *testing.T) {
	d := testDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// two stores on one database stand in for two nodes
	nodeA := dbwikilive.New(ctx, d.DB, d.Logger)
	nodeB := dbwikilive.New(ctx, d.DB, d.Logger)

	t.Run("changes are numbered once across nodes and told to a writer joining on either", func(t *testing.T) {
		page := uuid.NewString()
		first, err := nodeA.Enter(ctx, page, 3, "")
		require.NoError(t, err)
		assert.True(t, first.Seed)
		assert.Equal(t, 0, first.Next)

		n, kept, err := nodeA.Keep(ctx, page, "start", true)
		require.NoError(t, err)
		assert.True(t, kept)
		assert.Equal(t, 0, n)
		_, kept, err = nodeB.Keep(ctx, page, "another start", true)
		require.NoError(t, err)
		assert.False(t, kept, "only the first start is taken")
		n, _, _ = nodeB.Keep(ctx, page, "typed", false)
		assert.Equal(t, 1, n)

		second, err := nodeB.Enter(ctx, page, 3, "")
		require.NoError(t, err)
		assert.Equal(t, first.Epoch, second.Epoch)
		assert.Equal(t, []string{"start", "typed"}, second.Updates)
		assert.Equal(t, 2, second.Next)
		assert.False(t, second.Seed)
	})

	t.Run("two nodes writing at once are never given the same number", func(t *testing.T) {
		page := uuid.NewString()
		_, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)

		var mu sync.Mutex
		seen := map[int]bool{}
		var wg sync.WaitGroup
		for i := range 40 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				store := nodeA
				if i%2 == 0 {
					store = nodeB
				}
				n, kept, err := store.Keep(ctx, page, "x", false)
				if assert.NoError(t, err) && assert.True(t, kept) {
					mu.Lock()
					assert.False(t, seen[n], "number %d given twice", n)
					seen[n] = true
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		assert.Len(t, seen, 40)
	})

	t.Run("compacting keeps the numbering and what was written since", func(t *testing.T) {
		page := uuid.NewString()
		_, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		for _, u := range []string{"a", "b", "c"} {
			_, _, err = nodeA.Keep(ctx, page, u, false)
			require.NoError(t, err)
		}
		require.NoError(t, nodeB.Compact(ctx, page, 2, "whole"))
		_, _, err = nodeA.Keep(ctx, page, "d", false)
		require.NoError(t, err)
		// a number beyond what exists is ignored
		require.NoError(t, nodeB.Compact(ctx, page, 99, "nonsense"))

		joined, err := nodeB.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"whole", "c", "d"}, joined.Updates)
		assert.Equal(t, 4, joined.Next)
	})

	t.Run("a page is full at the limit", func(t *testing.T) {
		page := uuid.NewString()
		_, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.wiki_live_room SET bytes = $2 WHERE page_id = $1`,
			page, wikilive.MaxRoomBytes)
		require.NoError(t, err)

		_, _, err = nodeB.Keep(ctx, page, "x", false)
		assert.ErrorIs(t, err, wikilive.ErrRoomFull)
	})

	t.Run("a room is kept while a writer is on any node, and forgotten after the last", func(t *testing.T) {
		page := uuid.NewString()
		first, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		_, err = nodeB.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		_, _, err = nodeA.Keep(ctx, page, "x", false)
		require.NoError(t, err)

		require.NoError(t, nodeA.Leave(ctx, page))
		again, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		assert.Equal(t, first.Epoch, again.Epoch)
		assert.Equal(t, []string{"x"}, again.Updates)

		require.NoError(t, nodeA.Leave(ctx, page))
		require.NoError(t, nodeB.Leave(ctx, page))
		require.NoError(t, nodeB.Leave(ctx, "other-page"))
		fresh, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		assert.NotEqual(t, first.Epoch, fresh.Epoch)
		assert.True(t, fresh.Seed)
	})

	t.Run("sent away writers keep the room for them to come back, which resumes their document", func(t *testing.T) {
		page := uuid.NewString()
		first, err := nodeA.Enter(ctx, page, 1, "")
		require.NoError(t, err)
		_, _, err = nodeA.Keep(ctx, page, "x", false)
		require.NoError(t, err)

		require.NoError(t, nodeA.Hold(ctx, 400*time.Millisecond))
		require.NoError(t, nodeA.Leave(ctx, page))
		back, err := nodeB.Enter(ctx, page, 1, first.Epoch)
		require.NoError(t, err)
		assert.Equal(t, first.Epoch, back.Epoch)
		assert.Equal(t, []string{"x"}, back.Updates)
		require.NoError(t, nodeB.Leave(ctx, page))

		time.Sleep(500 * time.Millisecond)
		// someone else's visit sweeps it
		_, err = nodeA.Enter(ctx, uuid.NewString(), 1, "")
		require.NoError(t, err)
		var rooms int
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT count(*) FROM thunderdome.wiki_live_room WHERE page_id = $1`, page).Scan(&rooms))
		assert.Zero(t, rooms)
	})

	t.Run("a resumed room is not seeded, and the saved version only goes up", func(t *testing.T) {
		page := uuid.NewString()
		resumed, err := nodeA.Enter(ctx, page, 5, uuid.NewString())
		require.NoError(t, err)
		assert.False(t, resumed.Seed)
		_, kept, err := nodeA.Keep(ctx, page, "start", true)
		require.NoError(t, err)
		assert.False(t, kept)

		require.NoError(t, nodeB.Saved(ctx, page, 7))
		require.NoError(t, nodeB.Saved(ctx, page, 6))
		joined, err := nodeB.Enter(ctx, page, 5, "")
		require.NoError(t, err)
		assert.Equal(t, 7, joined.Version)
	})
}
