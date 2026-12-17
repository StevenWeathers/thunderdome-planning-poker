package db_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/bustest"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/pgbus"
)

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

func dsnOf(c *db.Config) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode)
}

func TestPostgresWebsocketBus(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	newBus := func(t *testing.T) *pgbus.Bus {
		t.Helper()
		b, err := pgbus.New(ctx, dsnOf(d.Config), d.DB, d.Logger)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.Close() })

		return b
	}
	// a published envelope is only heard once the other node's connection is listening, so publish until it is
	listening := func(t *testing.T, from *pgbus.Bus, into *inbox, room string) {
		t.Helper()
		require.Eventually(t, func() bool {
			before := into.count()
			require.NoError(t, from.Publish(ctx, wshub.Envelope{Kind: "probe", Namespace: "poker", Room: room, Origin: "a"}))
			time.Sleep(50 * time.Millisecond)

			return into.count() > before
		}, 10*time.Second, 50*time.Millisecond)
	}
	// subscribed returns an inbox of the room on the bus, once its connection is listening
	subscribed := func(t *testing.T, b *pgbus.Bus, namespace string, room string) *inbox {
		t.Helper()
		in := &inbox{}
		unsubscribe, err := b.Subscribe(namespace, room, in.handle)
		require.NoError(t, err)
		t.Cleanup(unsubscribe)

		return in
	}

	t.Run("an envelope reaches the room on another node and the publisher's own, once each", func(t *testing.T) {
		a, b := newBus(t), newBus(t)
		onA, onB := subscribed(t, a, "poker", "room1"), subscribed(t, b, "poker", "room1")
		listening(t, a, onB, "room1")
		base, baseA := onB.count(), onA.count()

		require.NoError(t, a.Publish(ctx, wshub.Envelope{
			Kind: wshub.KindBroadcast, Namespace: "poker", Room: "room1", Origin: "node-a", Data: []byte("hello"),
		}))

		require.Eventually(t, func() bool { return onB.count() == base+1 }, 5*time.Second, 20*time.Millisecond)
		got := onB.all()[base]
		assert.Equal(t, wshub.Envelope{
			Kind: wshub.KindBroadcast, Namespace: "poker", Room: "room1", Origin: "node-a", Data: []byte("hello"),
		}, got)
		time.Sleep(200 * time.Millisecond)
		assert.Equal(t, base+1, onB.count())
		assert.Equal(t, baseA+1, onA.count(), "the publisher's own subscribers hear it once, not again from the database")
	})

	t.Run("rooms and games stay apart", func(t *testing.T) {
		a, b := newBus(t), newBus(t)
		same := subscribed(t, b, "poker", "room2")
		otherRoom := subscribed(t, b, "poker", "room3")
		otherGame := subscribed(t, b, "retro", "room2")
		listening(t, a, same, "room2")

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room2", Data: []byte("1")}))

		require.Eventually(t, func() bool { return same.count() >= 2 }, 5*time.Second, 20*time.Millisecond)
		assert.Zero(t, otherRoom.count())
		assert.Zero(t, otherGame.count())
	})

	t.Run("an event too big for a notification arrives whole and in order", func(t *testing.T) {
		a, b := newBus(t), newBus(t)
		in := subscribed(t, b, "poker", "room4")
		listening(t, a, in, "room4")
		base := in.count()
		big := []byte(strings.Repeat("0123456789", 100_000))

		for _, data := range [][]byte{[]byte("before"), big, []byte("after")} {
			require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room4", Data: data}))
		}

		require.Eventually(t, func() bool { return in.count() == base+3 }, 10*time.Second, 20*time.Millisecond)
		got := in.all()[base:]
		assert.Equal(t, []byte("before"), got[0].Data)
		assert.Equal(t, big, got[1].Data)
		assert.Equal(t, []byte("after"), got[2].Data)
	})

	t.Run("the bus listens again after its connection is lost", func(t *testing.T) {
		a, b := newBus(t), newBus(t)
		in := subscribed(t, b, "poker", "room5")
		listening(t, a, in, "room5")

		var killed int
		require.NoError(t, d.DB.QueryRow(`
			SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity
			WHERE application_name = 'thunderdome_ws_bus' AND datname = current_database()
				AND pid <> pg_backend_pid()`).Scan(&killed))
		require.Positive(t, killed)

		listening(t, a, in, "room5")
	})

	t.Run("a closed bus delivers nothing", func(t *testing.T) {
		a, b := newBus(t), newBus(t)
		in := subscribed(t, b, "poker", "room6")
		listening(t, a, in, "room6")
		require.NoError(t, b.Close())
		base := in.count()

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room6"}))

		time.Sleep(300 * time.Millisecond)
		assert.Equal(t, base, in.count())
	})
}

func TestPostgresWebsocketBusMeetsTheContract(t *testing.T) {
	d := testDB(t)

	bustest.Run(t, bustest.Harness{
		Pings: true,
		New: func(t *testing.T) wshub.Bus {
			b, err := pgbus.New(context.Background(), dsnOf(d.Config), d.DB, d.Logger)
			require.NoError(t, err)

			return b
		},
		Disrupt: func(t *testing.T) {
			var killed int
			require.NoError(t, d.DB.QueryRow(`
				SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity
				WHERE application_name = 'thunderdome_ws_bus' AND datname = current_database()
				AND pid <> pg_backend_pid()`).Scan(&killed))
			require.Positive(t, killed)
		},
	})
}
