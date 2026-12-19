package wshub

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"io"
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

	return joinServerWith(t, added, Config{WriteWaitSec: 5, PongWaitSec: 60, PingPeriodSec: 54})
}

func joinServerWith(t *testing.T, added *[]string, config Config) *httptest.Server {
	t.Helper()
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: config})
	// ann is disabled where "disabled" belongs
	hub.confirmParticipant = func(_ context.Context, roomID string, userID string) error {
		if roomID == "unchecked" {
			return errors.New("database down")
		}
		if roomID == "disabled" && userID == "ann" {
			return thunderdome.ErrMemberDisabled
		}

		return nil
	}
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
			case "coded", "disabled", "unchecked":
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

	t.Run("someone disabled where the room belongs isn't asked for its join code", func(t *testing.T) {
		code, text := closeCode(t, dialJoin(t, server, "disabled", "s1"))
		assert.Equal(t, 4004, code)
		assert.Equal(t, "game not found", text)
	})

	t.Run("a failed check of who may take part closes with 4005", func(t *testing.T) {
		code, _ := closeCode(t, dialJoin(t, server, "unchecked", "s2"))
		assert.Equal(t, 4005, code)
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

func TestJoinCodeWaitLimits(t *testing.T) {
	// waits for the server to drop the connection, failing if it is still open after a few seconds
	assertDropped := func(t *testing.T, ws *websocket.Conn) {
		t.Helper()
		conn := ws.UnderlyingConn()
		require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
		_, err := io.Copy(io.Discard, conn)
		assert.NoError(t, err)
	}
	waiting := func(t *testing.T, config Config, added *[]string) *websocket.Conn {
		t.Helper()
		ws := dialJoin(t, joinServerWith(t, added, config), "coded", "s1")
		require.NoError(t, ws.SetReadDeadline(time.Now().Add(5*time.Second)))
		_, msg, err := ws.ReadMessage()
		require.NoError(t, err)
		require.Contains(t, string(msg), "join_code_required")

		return ws
	}
	short := Config{WriteWaitSec: 1, PongWaitSec: 2, PingPeriodSec: 1}

	t.Run("refuses a message over the limit", func(t *testing.T) {
		var added []string
		ws := waiting(t, Config{}, &added)

		// only the header of a masked text frame of one byte over the limit, so nothing is left unread to reset the
		// connection
		header := []byte{0x81, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 3, 4}
		binary.BigEndian.PutUint64(header[2:10], maxMessageSize+1)
		_, err := ws.UnderlyingConn().Write(header)
		require.NoError(t, err)

		_, _, err = ws.ReadMessage()
		assert.True(t, websocket.IsCloseError(err, websocket.CloseMessageTooBig), "got %v", err)
		assert.Empty(t, added)
	})

	t.Run("drops a client that stops answering pings", func(t *testing.T) {
		var added []string
		ws := waiting(t, short, &added)

		assertDropped(t, ws)
		assert.Empty(t, added)
	})

	t.Run("keeps a client that answers pings while the code is typed", func(t *testing.T) {
		var added []string
		ws := waiting(t, short, &added)

		// reading answers the pings
		events := make(chan string, 1)
		go func() {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				msg = []byte(err.Error())
			}
			events <- string(msg)
		}()
		time.Sleep(3 * time.Second)
		require.NoError(t, ws.WriteJSON(map[string]string{"type": "auth_game", "value": "letmein"}))

		assert.Contains(t, <-events, `"init"`)
	})

	t.Run("closes the socket of a client that leaves", func(t *testing.T) {
		var added []string
		ws := waiting(t, Config{}, &added)

		require.NoError(t, ws.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second)))
		_, _, err := ws.ReadMessage()
		require.True(t, websocket.IsCloseError(err, websocket.CloseNormalClosure), "got %v", err)

		assertDropped(t, ws)
		assert.Empty(t, added)
	})
}

// the limit the wait for a join code sets must still hold once the client is in the room
func TestJoinedMessageLimit(t *testing.T) {
	var added []string
	ws := dialJoin(t, joinServer(t, &added), "open", "s1")
	require.NoError(t, ws.SetReadDeadline(time.Now().Add(5*time.Second)))
	for range 2 { // init and user_joined
		_, _, err := ws.ReadMessage()
		require.NoError(t, err)
	}

	header := []byte{0x81, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 3, 4}
	binary.BigEndian.PutUint64(header[2:10], maxMessageSize+1)
	_, err := ws.UnderlyingConn().Write(header)
	require.NoError(t, err)

	_, _, err = ws.ReadMessage()
	assert.True(t, websocket.IsCloseError(err, websocket.CloseMessageTooBig), "got %v", err)
}
