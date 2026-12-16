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
		event, err := readType(watcher, "item_dragging")
		require.NoError(t, err)
		assert.Contains(t, event, `"type":"item_dragging"`)
		assert.Contains(t, event, `"userId":"member"`)
		assert.Contains(t, event, itemA)
		assert.ErrorIs(t, s.CheckItems(projectID, "other", itemA), thunderdome.ErrItemLocked)
		assert.NoError(t, s.CheckItems(projectID, "member", itemA))

		require.NoError(t, holder.WriteMessage(1, []byte(drag(itemA, false))))
		event, err = readType(watcher, "item_dragging")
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
		_, err := readType(other, "item_dragging")
		require.NoError(t, err)

		require.NoError(t, other.WriteMessage(1, []byte(drag(itemB, true))))
		event, err := readType(other, "event_error")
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
		event, err := readType(holder, "event_error")
		require.NoError(t, err)
		assert.Contains(t, event, `"type":"event_error"`)
	})
}

func TestReleaseItems(t *testing.T) {
	s := newService(map[string]bool{"member": true})
	require.NoError(t, s.claims.Claim(projectID, "", itemA, "member"))
	s.ReleaseItems(projectID, "other", itemA)
	assert.ErrorIs(t, s.CheckItems(projectID, "other", itemA), thunderdome.ErrItemLocked, "only the holder lets go")

	s.ReleaseItems(projectID, "member", itemA)
	assert.NoError(t, s.CheckItems(projectID, "other", itemA))
}
