package projectlive

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	itemA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	itemB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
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
		require.NoError(t, c.acquire(projectID, itemA, "alice"))

		assert.ErrorIs(t, c.acquire(projectID, itemA, "bob"), thunderdome.ErrItemLocked)
		assert.ErrorIs(t, c.check(projectID, itemA, "bob"), thunderdome.ErrItemLocked)
		assert.NoError(t, c.check(projectID, itemA, "alice"))
		assert.NoError(t, c.check(projectID, itemB, "bob"), "other items are free")
	})

	t.Run("a claim is only kept in its own project", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(projectID, itemA, "alice"))

		assert.NoError(t, c.check("another-project", itemA, "bob"))
	})

	t.Run("renewing keeps the claim alive", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.acquire(projectID, itemA, "alice"))
		clk.now = clk.now.Add(claimTTL - time.Second)
		require.NoError(t, c.acquire(projectID, itemA, "alice"))
		clk.now = clk.now.Add(claimTTL - time.Second)

		assert.ErrorIs(t, c.check(projectID, itemA, "bob"), thunderdome.ErrItemLocked)
	})

	t.Run("a claim nobody renews frees itself", func(t *testing.T) {
		c, clk := testClaims()
		require.NoError(t, c.acquire(projectID, itemA, "alice"))
		clk.now = clk.now.Add(claimTTL)

		assert.NoError(t, c.check(projectID, itemA, "bob"))
		assert.NoError(t, c.acquire(projectID, itemA, "bob"))
	})

	t.Run("only the holder lets go", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(projectID, itemA, "alice"))

		assert.False(t, c.release(projectID, itemA, "bob"))
		assert.ErrorIs(t, c.check(projectID, itemA, "bob"), thunderdome.ErrItemLocked)
		assert.True(t, c.release(projectID, itemA, "alice"))
		assert.NoError(t, c.check(projectID, itemA, "bob"))
	})

	t.Run("leaving lets go of everything held", func(t *testing.T) {
		c, _ := testClaims()
		require.NoError(t, c.acquire(projectID, itemA, "alice"))
		require.NoError(t, c.acquire(projectID, itemB, "alice"))
		c.releaseUser(projectID, "alice")

		assert.NoError(t, c.check(projectID, itemA, "bob"))
		assert.NoError(t, c.check(projectID, itemB, "bob"))
		assert.Empty(t, c.byProject)
	})
}

func TestDraggingItem(t *testing.T) {
	s := newService(map[string]bool{"member": true, "other": true})
	mux := http.NewServeMux()
	mux.Handle("/api/projects/{projectId}/live", s.ServeWs())
	server := httptest.NewServer(mux)
	defer server.Close()

	drag := func(itemID string, dragging bool) string {
		value := `{\"itemId\":\"` + itemID + `\",\"dragging\":` + map[bool]string{true: "true", false: "false"}[dragging] + `}`
		return `{"type":"dragging_item","value":"` + value + `"}`
	}

	t.Run("members are told who is dragging and who let go", func(t *testing.T) {
		holder := dial(t, server, "member")
		watcher := dial(t, server, "other")
		_, _ = read(holder)
		_, _ = read(watcher)

		require.NoError(t, holder.WriteMessage(1, []byte(drag(itemA, true))))
		event, err := read(watcher)
		require.NoError(t, err)
		assert.Contains(t, event, `"type":"item_dragging"`)
		assert.Contains(t, event, `"userId":"member"`)
		assert.Contains(t, event, itemA)
		assert.ErrorIs(t, s.CheckItems(projectID, "other", itemA), thunderdome.ErrItemLocked)
		assert.NoError(t, s.CheckItems(projectID, "member", itemA))

		require.NoError(t, holder.WriteMessage(1, []byte(drag(itemA, false))))
		event, err = read(watcher)
		require.NoError(t, err)
		assert.Contains(t, event, `\"dragging\":false`)
		assert.NoError(t, s.CheckItems(projectID, "other", itemA))
	})

	t.Run("a second person can't take what is held", func(t *testing.T) {
		holder := dial(t, server, "member")
		other := dial(t, server, "other")
		_, _ = read(holder)
		_, _ = read(other)

		require.NoError(t, holder.WriteMessage(1, []byte(drag(itemB, true))))
		_, err := read(other)
		require.NoError(t, err)

		require.NoError(t, other.WriteMessage(1, []byte(drag(itemB, true))))
		event, err := read(other)
		require.NoError(t, err)
		assert.Contains(t, event, `"type":"event_error"`)
		assert.Contains(t, event, "ITEM_LOCKED")
	})

	t.Run("leaving lets go", func(t *testing.T) {
		const leaver = "leaver"
		s.projectService = projectStub{members: map[string]bool{leaver: true, "other": true}}
		holder := dial(t, server, leaver)
		_, _ = read(holder)
		require.NoError(t, holder.WriteMessage(1, []byte(drag(itemA, true))))
		require.Eventually(t, func() bool {
			return s.CheckItems(projectID, "other", itemA) != nil
		}, 2*time.Second, 10*time.Millisecond)

		require.NoError(t, holder.Close())
		require.Eventually(t, func() bool {
			return s.CheckItems(projectID, "other", itemA) == nil
		}, 2*time.Second, 10*time.Millisecond)
	})

	t.Run("a bad item is refused", func(t *testing.T) {
		holder := dial(t, server, "other")
		_, _ = read(holder)

		require.NoError(t, holder.WriteMessage(1, []byte(drag("not-an-id", true))))
		event, err := read(holder)
		require.NoError(t, err)
		assert.Contains(t, event, `"type":"event_error"`)
	})
}

func TestReleaseItems(t *testing.T) {
	s := newService(map[string]bool{"member": true})
	require.NoError(t, s.claims.acquire(projectID, itemA, "member"))
	s.ReleaseItems(projectID, "other", itemA)
	assert.ErrorIs(t, s.CheckItems(projectID, "other", itemA), thunderdome.ErrItemLocked, "only the holder lets go")

	s.ReleaseItems(projectID, "member", itemA)
	assert.NoError(t, s.CheckItems(projectID, "other", itemA))
}
