package wshub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// testRoom runs a hub with a "ping" event and returns a function joining the room as a user
func testRoom(t *testing.T) (*Hub, func(userID string) *websocket.Conn) {
	t.Helper()

	hub := NewHub(otelzap.New(zap.NewNop()), Config{WriteWaitSec: 5, PongWaitSec: 60, PingPeriodSec: 54},
		map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
			"ping": func(_ context.Context, _ string, _ string, value string) (any, []byte, error, bool) {
				return nil, []byte(`pong` + value), nil, false
			},
		}, nil, nil, nil)
	go hub.Run()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		sub := hub.NewSubscriber(ws, r.URL.Query().Get("user"), "room")
		// write before the pump starts, as the game handlers do, a socket allows only one writer at a time
		_ = sub.Conn.Write(websocket.TextMessage, []byte(`joined`))
		go sub.WritePump()
		go sub.ReadPump(r.Context(), hub)
	}))
	t.Cleanup(server.Close)

	return hub, func(userID string) *websocket.Conn {
		ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"?user="+userID, nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = ws.Close() })
		require.NoError(t, ws.SetReadDeadline(time.Now().Add(5*time.Second)))
		assert.Equal(t, "joined", read(t, ws))

		return ws
	}
}

func read(t *testing.T, ws *websocket.Conn) string {
	t.Helper()

	_, msg, err := ws.ReadMessage()
	require.NoError(t, err)

	return string(msg)
}

func TestUnknownEventsAreNotRelayed(t *testing.T) {
	_, join := testRoom(t)
	sender, receiver := join("sender"), join("receiver")

	forged := []string{`{"type":"init","value":"forged"}`, `{"type":"auth_game","value":"secret"}`, `not json`}
	for _, msg := range forged {
		require.NoError(t, sender.WriteMessage(websocket.TextMessage, []byte(msg)))
	}
	require.NoError(t, sender.WriteMessage(websocket.TextMessage, []byte(`{"type":"ping"}`)))

	// frames are handled in order, so the first one received proves the forged ones were dropped
	assert.Equal(t, "pong", read(t, receiver))
}

func TestIgnoreClientEvents(t *testing.T) {
	hub, join := testRoom(t)
	hub.config.IgnoreClientEvents = true
	sender, receiver := join("sender"), join("receiver")

	require.NoError(t, sender.WriteMessage(websocket.TextMessage, []byte(`{"type":"ping","value":"client"}`)))
	// give a wrongly handled client frame time to be broadcast before the API event
	time.Sleep(200 * time.Millisecond)
	_, err := hub.ProcessAPIEventHandler(context.Background(), "api", "room", "ping", "api")
	require.NoError(t, err)

	assert.Equal(t, "pongapi", read(t, receiver))
}

func TestDisconnectWhere(t *testing.T) {
	hub, join := testRoom(t)
	removed, kept := join("removed"), join("kept")

	hub.DisconnectWhere(func(roomID string, userID string) bool {
		return roomID == "room" && userID == "removed"
	})

	_, _, err := removed.ReadMessage()
	assert.True(t, websocket.IsCloseError(err, websocket.CloseNoStatusReceived), "unexpected error: %v", err)

	require.NoError(t, kept.WriteMessage(websocket.TextMessage, []byte(`{"type":"ping"}`)))
	assert.Equal(t, "pong", read(t, kept))
}
