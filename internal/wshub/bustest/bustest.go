// Package bustest is the contract every wshub.Bus driver has to meet. A driver's tests give Run a way to make nodes that
// share a backend, and it checks what the hubs rely on: delivery to other nodes, no duplicates for the publisher's own
// subscribers, rooms and games kept apart, unsubscribing, order, large events and recovering from a lost connection.
package bustest

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// Harness is what Run needs of a driver
type Harness struct {
	// New makes a bus that stands for one node, sharing its backend with the others made. The test closes it.
	New func(t *testing.T) wshub.Bus
	// Disrupt cuts the connection of every node to the backend, which they get again by themselves. Nil skips the
	// recovery test, for a driver with nothing to lose.
	Disrupt func(t *testing.T)
	// MaxPayload is the largest envelope the backend takes, 0 when it takes the sizes tested. A larger one has to fail
	// to publish, not to arrive damaged.
	MaxPayload int
	// Pings says the driver reports whether its backend can be reached, for readiness checks, as every driver with a
	// backend does. A bus in the process has nothing to reach.
	Pings bool
}

// inbox collects what a subscription is sent
type inbox struct {
	mu  sync.Mutex
	got []wshub.Envelope
}

func (i *inbox) handle(e wshub.Envelope) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.got = append(i.got, e)
}

func (i *inbox) all() []wshub.Envelope {
	i.mu.Lock()
	defer i.mu.Unlock()

	return append([]wshub.Envelope(nil), i.got...)
}

func (i *inbox) count() int { return len(i.all()) }

// ofKind is what was heard of the kind
func (i *inbox) ofKind(kind string) []wshub.Envelope {
	var out []wshub.Envelope
	for _, e := range i.all() {
		if e.Kind == kind {
			out = append(out, e)
		}
	}

	return out
}

func subscribe(t *testing.T, bus wshub.Bus, namespace string, room string) *inbox {
	t.Helper()
	in := &inbox{}
	unsubscribe, err := bus.Subscribe(namespace, room, in.handle)
	require.NoError(t, err)
	t.Cleanup(unsubscribe)

	return in
}

// reaches publishes probes until the inbox hears one, as a backend may take a moment to carry what was just subscribed
func reaches(t *testing.T, from wshub.Bus, namespace string, room string, into *inbox) {
	t.Helper()
	require.Eventually(t, func() bool {
		before := len(into.ofKind("probe"))
		require.NoError(t, from.Publish(context.Background(), wshub.Envelope{Kind: "probe", Namespace: namespace, Room: room}))
		time.Sleep(50 * time.Millisecond)

		return len(into.ofKind("probe")) > before
	}, 20*time.Second, 50*time.Millisecond, "the other node never heard the room")
}

func newBus(t *testing.T, h Harness) wshub.Bus {
	t.Helper()
	bus := h.New(t)
	t.Cleanup(func() { _ = bus.Close() })

	return bus
}

// Run checks the driver against the contract
func Run(t *testing.T, h Harness) {
	ctx := context.Background()

	t.Run("an envelope reaches the room on another node whole", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		in := subscribe(t, b, "poker", "room-1")
		reaches(t, a, "poker", "room-1", in)
		want := wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-1", Origin: "node-a", Data: []byte(`{"a":"é\u0000"}`)}

		require.NoError(t, a.Publish(ctx, want))

		require.Eventually(t, func() bool { return len(in.ofKind("x")) == 1 }, 5*time.Second, 10*time.Millisecond)
		assert.Equal(t, want, in.ofKind("x")[0])
	})

	t.Run("the publisher's own subscribers hear it once, not again from the backend", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		own := subscribe(t, a, "poker", "room-2")
		other := subscribe(t, b, "poker", "room-2")
		reaches(t, a, "poker", "room-2", other)

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-2"}))

		require.Eventually(t, func() bool { return len(other.ofKind("x")) == 1 }, 5*time.Second, 10*time.Millisecond)
		time.Sleep(300 * time.Millisecond)
		assert.Len(t, own.ofKind("x"), 1)
		assert.Len(t, other.ofKind("x"), 1)
	})

	t.Run("every subscriber of the room hears it", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		first, second := subscribe(t, b, "poker", "room-3"), subscribe(t, b, "poker", "room-3")
		reaches(t, a, "poker", "room-3", second)

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-3"}))

		require.Eventually(t, func() bool { return len(first.ofKind("x")) == 1 && len(second.ofKind("x")) == 1 },
			5*time.Second, 10*time.Millisecond)
	})

	t.Run("rooms and games stay apart", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		same := subscribe(t, b, "poker", "room-4")
		otherRoom := subscribe(t, b, "poker", "room-5")
		otherGame := subscribe(t, b, "retro", "room-4")
		reaches(t, a, "poker", "room-4", same)

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-4"}))

		require.Eventually(t, func() bool { return len(same.ofKind("x")) == 1 }, 5*time.Second, 10*time.Millisecond)
		time.Sleep(300 * time.Millisecond)
		assert.Zero(t, otherRoom.count())
		assert.Zero(t, otherGame.count())
	})

	t.Run("a room can be called anything", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		for _, room := range []string{"a.b", "a:b", "*", ">", "a b", "é", strings.Repeat("r", 200)} {
			in := subscribe(t, b, "poker", room)
			reaches(t, a, "poker", room, in)
			require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: room}))
			require.Eventually(t, func() bool { return len(in.ofKind("x")) == 1 }, 5*time.Second, 10*time.Millisecond, room)
		}
	})

	t.Run("a node hears nothing once it unsubscribes, however often it does", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		in := &inbox{}
		unsubscribe, err := b.Subscribe("poker", "room-6", in.handle)
		require.NoError(t, err)
		reaches(t, a, "poker", "room-6", in)
		unsubscribe()
		unsubscribe()
		before := in.count()

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-6"}))

		time.Sleep(300 * time.Millisecond)
		assert.Equal(t, before, in.count())
	})

	t.Run("unsubscribing one subscriber leaves the others", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		leaving, staying := &inbox{}, subscribe(t, b, "poker", "room-7")
		unsubscribe, err := b.Subscribe("poker", "room-7", leaving.handle)
		require.NoError(t, err)
		reaches(t, a, "poker", "room-7", staying)
		unsubscribe()

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-7"}))

		require.Eventually(t, func() bool { return len(staying.ofKind("x")) == 1 }, 5*time.Second, 10*time.Millisecond)
		assert.Empty(t, leaving.ofKind("x"))
	})

	t.Run("envelopes arrive in the order they were published", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		in := subscribe(t, b, "poker", "room-8")
		reaches(t, a, "poker", "room-8", in)

		for i := range 100 {
			require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-8", Data: []byte{byte(i)}}))
		}

		require.Eventually(t, func() bool { return len(in.ofKind("x")) == 100 }, 10*time.Second, 10*time.Millisecond)
		for i, e := range in.ofKind("x") {
			require.Equal(t, []byte{byte(i)}, e.Data)
		}
	})

	t.Run("a large event arrives whole and in its place, or fails to publish", func(t *testing.T) {
		a, b := newBus(t, h), newBus(t, h)
		in := subscribe(t, b, "poker", "room-9")
		reaches(t, a, "poker", "room-9", in)
		large := []byte(strings.Repeat("0123456789", 40_000))

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-9", Data: []byte("before")}))
		err := a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-9", Data: large})
		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-9", Data: []byte("after")}))

		if err != nil {
			assert.Positive(t, h.MaxPayload, "a backend with no limit has to take %d bytes", len(large))
			assert.Greater(t, len(large), h.MaxPayload)
			require.Eventually(t, func() bool { return len(in.ofKind("x")) == 2 }, 5*time.Second, 10*time.Millisecond)
			return
		}
		require.Eventually(t, func() bool { return len(in.ofKind("x")) == 3 }, 10*time.Second, 10*time.Millisecond)
		got := in.ofKind("x")
		assert.Equal(t, []byte("before"), got[0].Data)
		assert.Equal(t, large, got[1].Data)
		assert.Equal(t, []byte("after"), got[2].Data)
	})

	if h.MaxPayload > 0 {
		t.Run("an event over the limit of the backend is refused, not cut", func(t *testing.T) {
			a, b := newBus(t, h), newBus(t, h)
			in := subscribe(t, b, "poker", "room-10")
			reaches(t, a, "poker", "room-10", in)

			err := a.Publish(ctx, wshub.Envelope{
				Kind: "x", Namespace: "poker", Room: "room-10", Data: make([]byte, h.MaxPayload+1),
			})

			assert.Error(t, err)
			time.Sleep(300 * time.Millisecond)
			assert.Empty(t, in.ofKind("x"))
		})
	}

	if h.Disrupt != nil {
		t.Run("it carries on after the connection to the backend is lost", func(t *testing.T) {
			a, b := newBus(t, h), newBus(t, h)
			in := subscribe(t, b, "poker", "room-11")
			reaches(t, a, "poker", "room-11", in)

			h.Disrupt(t)

			reaches(t, a, "poker", "room-11", in)
			require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-11", Data: []byte("later")}))
			require.Eventually(t, func() bool { return len(in.ofKind("x")) == 1 }, 5*time.Second, 10*time.Millisecond)
		})
	}

	if h.Pings {
		t.Run("it says it can be reached while it can", func(t *testing.T) {
			pinger, ok := newBus(t, h).(wshub.Pinger)

			require.True(t, ok, "the driver must implement wshub.Pinger")
			assert.NoError(t, pinger.Ping(ctx))
		})
	}

	t.Run("a closed bus delivers nothing more", func(t *testing.T) {
		a, b := h.New(t), h.New(t)
		t.Cleanup(func() { _ = a.Close() })
		in := subscribe(t, b, "poker", "room-12")
		reaches(t, a, "poker", "room-12", in)
		require.NoError(t, b.Close())
		before := in.count()

		_ = a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room-12"})

		time.Sleep(300 * time.Millisecond)
		assert.Equal(t, before, in.count())
	})
}
