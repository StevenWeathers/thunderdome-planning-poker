package wshub

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendEventError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
	}{
		{name: "sentinel code is passed on", err: errors.New("RETRO_VOTE_LIMIT_EXCEEDED"), wantCode: "RETRO_VOTE_LIMIT_EXCEEDED"},
		{name: "wrapped error text is not leaked", err: errors.New("pq: duplicate key value violates constraint"), wantCode: "INTERNAL_ERROR"},
		{name: "sentence is not leaked", err: errors.New("Vote limit exceeded"), wantCode: "INTERNAL_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := NewHub(nil, Config{ReportEventErrors: true}, nil, nil, nil, nil)
			go hub.Run()
			conn := Connection{send: make(chan []byte, 1)}
			sub := Subscription{Conn: conn, RoomID: "room", UserID: "user"}
			hub.register <- sub

			hub.sendEventError(&sub, "group_vote", tt.err)

			select {
			case data := <-conn.send:
				var event SocketEvent
				require.NoError(t, json.Unmarshal(data, &event))
				assert.Equal(t, "event_error", event.Type)
				var value map[string]string
				require.NoError(t, json.Unmarshal([]byte(event.Value), &value))
				assert.Equal(t, map[string]string{"event": "group_vote", "code": tt.wantCode}, value)
			case <-time.After(time.Second):
				t.Fatal("no event_error sent to the sender")
			}
		})
	}
}

func TestSendEventErrorOnlyReachesTheSender(t *testing.T) {
	hub := NewHub(nil, Config{ReportEventErrors: true}, nil, nil, nil, nil)
	go hub.Run()
	sender := Subscription{Conn: Connection{send: make(chan []byte, 1)}, RoomID: "room", UserID: "sender"}
	other := Subscription{Conn: Connection{send: make(chan []byte, 1)}, RoomID: "room", UserID: "other"}
	hub.register <- sender
	hub.register <- other

	hub.sendEventError(&sender, "group_vote", errors.New("RETRO_VOTE_LIMIT_EXCEEDED"))
	// the hub handles messages in order, so once this broadcast came through the unicast has been handled
	hub.Broadcast(Message{Room: "room", Data: []byte("done")})

	assert.Contains(t, string(<-sender.Conn.send), "event_error")
	assert.Equal(t, "done", string(<-other.Conn.send), "other participant only gets the broadcast")
}
