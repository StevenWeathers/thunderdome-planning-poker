package wshub

import (
	"context"
	"database/sql"
	"errors"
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

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type joinRoom struct{ code string }

// joinServer serves a game whose rooms are "open", "coded" with the join code "letmein", "duplicate", "broken" and no
// others, and says who has been added
func joinServer(t *testing.T, added *[]string) *httptest.Server {
	t.Helper()
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{WriteWaitSec: 5, PongWaitSec: 60, PingPeriodSec: 54}})
	go hub.Run()
	identity := Identity{
		SessionCookie: func(_ http.ResponseWriter, r *http.Request) (string, error) {
			return r.URL.Query().Get("session"), nil
		},
		UserCookie: cookie("", errors.New(ErrCookieNotFound)),
		Sessions:   fakeSessions{"s1": {ID: "ann"}, "s2": {ID: "bob"}},
		Guests:     fakeGuests{},
	}
	game := Game[joinRoom]{
		Name: "game", NotFound: "game not found", DuplicateError: "DUPLICATE_USER", JoinCodeEvent: "auth_game",
		Open: func(roomID string, _ *thunderdome.User) (joinRoom, string, error) {
			switch roomID {
			case "open", "duplicate", "broken":
				return joinRoom{}, "", nil
			case "coded":
				return joinRoom{code: "letmein"}, "letmein", nil
			}

			return joinRoom{}, "", errors.New("missing")
		},
		ActiveStatus: func(roomID string, userID string) error {
			switch {
			case roomID == "duplicate":
				return errors.New("DUPLICATE_USER")
			case roomID == "broken":
				return errors.New("database down")
			case userID == "bob":
				return nil
			}

			return sql.ErrNoRows
		},
		Enter: func(_ context.Context, _ joinRoom, _ string, user *thunderdome.User, watching bool) (string, string) {
			if !watching {
				*added = append(*added, user.ID)
			}

			return `"room"`, `["` + user.ID + `"]`
		},
	}
	mux := http.NewServeMux()
	mux.Handle("/{roomId}", JoinHandler(hub, "roomId", identity, game))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

func dialJoin(t *testing.T, server *httptest.Server, room string, session string) *websocket.Conn {
	t.Helper()
	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/"+room+"?session="+session, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ws.Close() })
	require.NoError(t, ws.SetReadDeadline(time.Now().Add(5*time.Second)))

	return ws
}

func closeCode(t *testing.T, ws *websocket.Conn) (int, string) {
	t.Helper()
	_, _, err := ws.ReadMessage()
	var closed *websocket.CloseError
	require.ErrorAs(t, err, &closed)

	return closed.Code, closed.Text
}

func TestJoinHandler(t *testing.T) {
	var added []string
	server := joinServer(t, &added)

	t.Run("a room that isn't there closes with 4004", func(t *testing.T) {
		code, text := closeCode(t, dialJoin(t, server, "nowhere", "s1"))
		assert.Equal(t, 4004, code)
		assert.Equal(t, "game not found", text)
	})

	t.Run("someone already connected closes with 4003", func(t *testing.T) {
		code, text := closeCode(t, dialJoin(t, server, "duplicate", "s1"))
		assert.Equal(t, 4003, code)
		assert.Equal(t, "duplicate session", text)
	})

	t.Run("a failed status check closes with 4005", func(t *testing.T) {
		code, text := closeCode(t, dialJoin(t, server, "broken", "s1"))
		assert.Equal(t, 4005, code)
		assert.Equal(t, "internal error", text)
	})

	t.Run("an unknown person closes with 4001 before the room is looked at", func(t *testing.T) {
		code, _ := closeCode(t, dialJoin(t, server, "open", "nobody"))
		assert.Equal(t, 4001, code)
	})

	t.Run("a new person joins an open room and the room is told", func(t *testing.T) {
		ws := dialJoin(t, server, "open", "s1")
		_, msg, err := ws.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(msg), `"type":"init"`)
		_, msg, err = ws.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(msg), `"type":"user_joined"`)
		assert.Contains(t, added, "ann")
	})

	t.Run("a room with a join code asks for it, refuses a wrong one and takes the right one", func(t *testing.T) {
		ws := dialJoin(t, server, "coded", "s1")
		_, msg, err := ws.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(msg), "join_code_required")

		require.NoError(t, ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"auth_game","value":"wrong"}`)))
		_, msg, err = ws.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(msg), "join_code_incorrect")

		require.NoError(t, ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"auth_game","value":"letmein"}`)))
		_, msg, err = ws.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(msg), `"type":"init"`)
	})

	t.Run("someone who joined before needs no join code", func(t *testing.T) {
		ws := dialJoin(t, server, "coded", "s2")
		_, msg, err := ws.ReadMessage()
		require.NoError(t, err)
		assert.Contains(t, string(msg), `"type":"init"`)
	})
}
