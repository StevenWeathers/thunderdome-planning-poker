package wshub

import (
	"time"

	"github.com/gorilla/websocket"
)

// Connection is the websocket connection for a client.
type Connection struct {
	// The websocket connection.
	Ws *websocket.Conn
	// Buffered channel of outbound messages.
	send       chan []byte
	WriteWait  time.Duration
	PingPeriod time.Duration
	PongWait   time.Duration
}

// Send returns the channel to send messages to the client.
func (c *Connection) Send() chan<- []byte { return c.send }

// Close closes the websocket client connection.
func (c *Connection) Close() {
	if c.Ws != nil {
		_ = c.Ws.Close()
	}
}

// Write a message with the given message type and payload.
func (c *Connection) Write(mt int, payload []byte) error {
	_ = c.Ws.SetWriteDeadline(time.Now().Add(c.WriteWait))
	return c.Ws.WriteMessage(mt, payload)
}

// keepAlive pings the peer and fails reads once it stops answering, for a connection read before its pumps run. Call
// stop when done.
func (c *Connection) keepAlive() (stop func()) {
	extend := func() { _ = c.Ws.SetReadDeadline(time.Now().Add(c.PongWait)) }
	extend()
	c.Ws.SetPongHandler(func(string) error {
		extend()
		return nil
	})

	done := make(chan struct{})
	ticker := time.NewTicker(c.PingPeriod)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				// safe alongside Write, and a failure shows up as the read deadline passing
				_ = c.Ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(c.WriteWait))
			}
		}
	}()

	return func() { close(done) }
}
