package wshub

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestMemoryBus(t *testing.T) {
	ctx := context.Background()

	t.Run("delivers to every subscriber of the room in order", func(t *testing.T) {
		bus := NewMemoryBus()
		var got []string
		for _, name := range []string{"first", "second"} {
			_, err := bus.Subscribe("poker", "room1", func(e Envelope) { got = append(got, name+":"+string(e.Data)) })
			require.NoError(t, err)
		}

		require.NoError(t, bus.Publish(ctx, Envelope{Kind: KindBroadcast, Namespace: "poker", Room: "room1", Data: []byte("a")}))

		assert.Equal(t, []string{"first:a", "second:a"}, got)
	})

	t.Run("keeps rooms and namespaces apart", func(t *testing.T) {
		bus := NewMemoryBus()
		delivered := 0
		_, err := bus.Subscribe("poker", "room1", func(Envelope) { delivered++ })
		require.NoError(t, err)

		require.NoError(t, bus.Publish(ctx, Envelope{Namespace: "poker", Room: "room2"}))
		require.NoError(t, bus.Publish(ctx, Envelope{Namespace: "retro", Room: "room1"}))

		assert.Equal(t, 0, delivered)
	})

	t.Run("stops delivering after unsubscribe", func(t *testing.T) {
		bus := NewMemoryBus()
		delivered := 0
		unsubscribe, err := bus.Subscribe("", "room1", func(Envelope) { delivered++ })
		require.NoError(t, err)

		unsubscribe()
		require.NoError(t, bus.Publish(ctx, Envelope{Room: "room1"}))

		assert.Equal(t, 0, delivered)
		assert.Empty(t, bus.rooms)
	})

	t.Run("close drops subscriptions", func(t *testing.T) {
		bus := NewMemoryBus()
		delivered := 0
		_, err := bus.Subscribe("", "room1", func(Envelope) { delivered++ })
		require.NoError(t, err)

		require.NoError(t, bus.Close())
		require.NoError(t, bus.Publish(ctx, Envelope{Room: "room1"}))

		assert.Equal(t, 0, delivered)
	})
}

// testNode is a hub with one registered connection in a room, running on a shared bus.
type testNode struct {
	hub  *Hub
	conn Connection
}

func newTestNode(t *testing.T, bus Bus, room string) *testNode {
	t.Helper()
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{Namespace: "poker"}})
	hub.bus = bus
	go hub.Run()

	conn := Connection{send: make(chan []byte, 8)}
	hub.Register(Subscription{Conn: conn, RoomID: room, UserID: "user-" + hub.nodeID})
	// registering returns before the hub follows the room on the bus, and what is published meanwhile is missed
	if memory, ok := bus.(*MemoryBus); ok {
		require.Eventually(t, func() bool { return subscribed(memory, "poker", room) }, 2*time.Second, 5*time.Millisecond)
	}

	return &testNode{hub: hub, conn: conn}
}

func (n *testNode) received(t *testing.T) []string {
	t.Helper()
	got := make([]string, 0)
	for {
		select {
		case data := <-n.conn.send:
			got = append(got, string(data))
		case <-time.After(100 * time.Millisecond):
			return got
		}
	}
}

func TestHubBus(t *testing.T) {
	t.Run("broadcast reaches connections on another node exactly once", func(t *testing.T) {
		bus := NewMemoryBus()
		a := newTestNode(t, bus, "room1")
		b := newTestNode(t, bus, "room1")

		a.hub.Broadcast(Message{Room: "room1", Data: []byte("hello")})

		assert.Equal(t, []string{"hello"}, a.received(t))
		assert.Equal(t, []string{"hello"}, b.received(t))
	})

	t.Run("broadcast stays in its room", func(t *testing.T) {
		bus := NewMemoryBus()
		a := newTestNode(t, bus, "room1")
		b := newTestNode(t, bus, "room2")

		a.hub.Broadcast(Message{Room: "room1", Data: []byte("hello")})

		assert.Equal(t, []string{"hello"}, a.received(t))
		assert.Empty(t, b.received(t))
	})

	t.Run("hubs on separate buses don't share rooms", func(t *testing.T) {
		a := newTestNode(t, NewMemoryBus(), "room1")
		b := newTestNode(t, NewMemoryBus(), "room1")

		a.hub.Broadcast(Message{Room: "room1", Data: []byte("hello")})

		assert.Equal(t, []string{"hello"}, a.received(t))
		assert.Empty(t, b.received(t))
	})

	t.Run("a room is unsubscribed once nobody is connected to it", func(t *testing.T) {
		bus := NewMemoryBus()
		a := newTestNode(t, bus, "room1")

		assert.Eventually(t, func() bool { return subscribed(bus, "poker", "room1") }, time.Second, 10*time.Millisecond)

		a.hub.DisconnectWhere(func(string, string) bool { return true })

		// the hub drops the room in its run loop, so wait for it
		assert.Eventually(t, func() bool {
			return !subscribed(bus, "poker", "room1")
		}, time.Second, 10*time.Millisecond)
	})
}

// subscribed reports whether anything follows the room on the bus
func subscribed(bus *MemoryBus, namespace string, room string) bool {
	bus.mu.RLock()
	defer bus.mu.RUnlock()

	return len(bus.rooms[[2]string{namespace, room}]) > 0
}

// slowBus takes a while to subscribe, as a networked bus may
type slowBus struct{ *MemoryBus }

func (b slowBus) Subscribe(namespace string, room string, handle func(Envelope)) (func(), error) {
	time.Sleep(50 * time.Millisecond)

	return b.MemoryBus.Subscribe(namespace, room, handle)
}

func TestRegisterFollowsTheRoomFirst(t *testing.T) {
	bus := slowBus{NewMemoryBus()}
	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{Namespace: "poker"}})
	hub.bus = bus
	go hub.Run()

	hub.Register(Subscription{Conn: Connection{send: make(chan []byte, 8)}, RoomID: "room1", UserID: "alice"})

	assert.True(t, bus.Has("poker", "room1"))
}
