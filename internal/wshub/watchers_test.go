package wshub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// watching reads the names in the next watchers event sent to the subscription
func watching(t *testing.T, sub Subscription) []string {
	t.Helper()

	select {
	case data := <-sub.Conn.send:
		var event SocketEvent
		require.NoError(t, json.Unmarshal(data, &event))
		require.Equal(t, "watchers_updated", event.Type)

		var watchers []thunderdome.Watcher
		require.NoError(t, json.Unmarshal([]byte(event.Value), &watchers))
		names := make([]string, 0, len(watchers))
		for _, watcher := range watchers {
			names = append(names, watcher.Name)
		}
		return names
	case <-time.After(time.Second):
		require.FailNow(t, "no watchers event")
		return nil
	}
}

func TestWatchersAreAnnounced(t *testing.T) {
	hub := NewHub(nil, Config{}, nil, nil, nil, nil)
	go hub.Run()
	// registering is handled before the next request to the hub is
	settle := func() { hub.RoomExists("room") }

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

	participant := hub.NewSubscriber(socket(), "participant", "room")
	settle()
	assert.Empty(t, participant.Conn.send, "nothing is said while nobody watches")

	zoe := &thunderdome.User{ID: "z", Name: "Zoe"}
	first := hub.NewWatcher(socket(), zoe, "room")
	assert.Equal(t, []string{"Zoe"}, watching(t, participant))
	assert.Equal(t, []string{"Zoe"}, watching(t, first))

	secondTab := hub.NewWatcher(socket(), zoe, "room")
	assert.Equal(t, []string{"Zoe"}, watching(t, participant), "listed once")

	hub.NewWatcher(socket(), &thunderdome.User{ID: "a", Name: "Ann"}, "room")
	assert.Equal(t, []string{"Ann", "Zoe"}, watching(t, participant))

	late := hub.NewSubscriber(socket(), "late", "room")
	assert.Equal(t, []string{"Ann", "Zoe"}, watching(t, late), "told who is already watching")

	hub.Unregister(secondTab)
	assert.Equal(t, []string{"Ann", "Zoe"}, watching(t, participant), "still watching in another tab")

	hub.Unregister(first)
	assert.Equal(t, []string{"Ann"}, watching(t, participant))
}
