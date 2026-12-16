package wikilive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// sharedStore is a Store every node uses, as the database is
type sharedStore struct {
	mu   sync.Mutex
	next int
	log  []string
}

func (st *sharedStore) Enter(context.Context, string, int, string) (Joined, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	return Joined{Epoch: "e", Version: 1, Updates: append([]string{}, st.log...), Next: st.next, Seed: st.next == 0}, nil
}
func (st *sharedStore) Leave(context.Context, string) error { return nil }
func (st *sharedStore) Keep(_ context.Context, _ string, update string, onlyFirst bool) (int, bool, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if onlyFirst && st.next > 0 {
		return 0, false, nil
	}
	st.log = append(st.log, update)
	st.next++

	return st.next - 1, true, nil
}
func (st *sharedStore) Compact(context.Context, string, int, string) error { return nil }
func (st *sharedStore) Saved(context.Context, string, int) error           { return nil }
func (st *sharedStore) Hold(context.Context, time.Duration) error          { return nil }

// node serves the live editing of one instance, and joins a writer to the page on it
func node(t *testing.T, bus wshub.Bus, store Store) func(user string) *websocket.Conn {
	t.Helper()

	s := New(wshub.Config{
		WriteWaitSec: 5, PongWaitSec: 60, PingPeriodSec: 54, Cluster: &wshub.Cluster{Bus: bus},
	}, otelzap.New(zap.NewNop()), store)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Join(w, r, page, r.URL.Query().Get("user"), 1, "")
	}))
	t.Cleanup(server.Close)

	return func(user string) *websocket.Conn {
		ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"?user="+user, nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = ws.Close() })
		require.NoError(t, ws.SetReadDeadline(time.Now().Add(5*time.Second)))

		return ws
	}
}

func event(t *testing.T, ws *websocket.Conn) (string, string) {
	t.Helper()
	_, msg, err := ws.ReadMessage()
	require.NoError(t, err)
	var e struct{ Type, Value string }
	require.NoError(t, json.Unmarshal(msg, &e))

	return e.Type, e.Value
}

func send(t *testing.T, ws *websocket.Conn, kind string, value string) {
	t.Helper()
	msg, _ := json.Marshal(map[string]string{"type": kind, "value": value})
	require.NoError(t, ws.WriteMessage(websocket.TextMessage, msg))
}

func TestWritersOnTwoNodes(t *testing.T) {
	bus := wshub.NewMemoryBus()
	store := &sharedStore{}
	joinA, joinB := node(t, bus, store), node(t, bus, store)

	ann := joinA("ann")
	kind, _ := event(t, ann)
	require.Equal(t, "init", kind)
	bob := joinB("bob")
	kind, _ = event(t, bob)
	require.Equal(t, "init", kind)

	t.Run("a change on one node reaches the writer on the other, numbered by the shared log", func(t *testing.T) {
		send(t, ann, "seed", "start")
		for _, ws := range []*websocket.Conn{ann, bob} {
			kind, value := event(t, ws)
			assert.Equal(t, "update", kind)
			assert.JSONEq(t, `{"n":0,"u":"start"}`, value)
		}

		send(t, bob, "update", "typed")
		for _, ws := range []*websocket.Conn{ann, bob} {
			_, value := event(t, ws)
			assert.JSONEq(t, `{"n":1,"u":"typed"}`, value)
		}
	})

	t.Run("someone joining on either node is told of everything so far", func(t *testing.T) {
		cat := joinB("cat")
		kind, value := event(t, cat)
		assert.Equal(t, "init", kind)
		var joined Joined
		require.NoError(t, json.Unmarshal([]byte(value), &joined))
		assert.Equal(t, []string{"start", "typed"}, joined.Updates)
		assert.Equal(t, 2, joined.Next)
		assert.False(t, joined.Seed)
	})
}
