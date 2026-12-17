package wshub

import (
	"context"
	"net"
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

// TestHandleSocketClose checks the peer receives the close code and text, and the socket is closed
func TestHandleSocketClose(t *testing.T) {
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{}})
	afterClose := make(chan error, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			afterClose <- err
			return
		}
		hub.HandleSocketClose(context.Background(), conn, websocket.CloseNormalClosure, "test close")
		// fails with net.ErrClosed only if the socket was closed
		afterClose <- conn.UnderlyingConn().SetDeadline(time.Time{})
	}))
	defer server.Close()

	// The client sends nothing: closing a socket with unread data resets it, which loses the close frame on Windows
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	_, _, err = conn.ReadMessage()
	var closeErr *websocket.CloseError
	require.ErrorAs(t, err, &closeErr)
	assert.Equal(t, websocket.CloseNormalClosure, closeErr.Code)
	assert.Equal(t, "test close", closeErr.Text)
	assert.ErrorIs(t, <-afterClose, net.ErrClosed)
}

// TestWebSocketHandler tests the WebSocket handler
func TestWebSocketHandler(t *testing.T) {
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{}})

	authFunc := func(w http.ResponseWriter, r *http.Request, c *Connection, roomID string) *AuthError {
		return nil
	}

	handler := hub.WebSocketHandler("roomID", authFunc)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	_, _, err := websocket.DefaultDialer.Dial(url, nil)
	assert.NoError(t, err)
}
