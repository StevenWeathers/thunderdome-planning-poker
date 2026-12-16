package natsbus

import (
	"context"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/bustest"
)

func logger() *otelzap.Logger { return otelzap.New(zap.NewNop()) }

func TestConfigIsChecked(t *testing.T) {
	t.Run("a server is required", func(t *testing.T) {
		_, err := New(Config{}, logger())
		assert.Error(t, err)
	})

	t.Run("one way of authenticating at most", func(t *testing.T) {
		_, err := Config{URLs: "nats://x", Token: "a", User: "b"}.options()
		assert.Error(t, err)
		_, err = Config{URLs: "nats://x", Token: "a", CredsFile: "b"}.options()
		assert.Error(t, err)
		_, err = Config{URLs: "nats://x", Token: "a"}.options()
		assert.NoError(t, err)
	})

	t.Run("an unreachable server fails at once", func(t *testing.T) {
		_, err := New(Config{URLs: "nats://127.0.0.1:1"}, logger())
		assert.Error(t, err)
	})
}

func TestSubjectsAreSafe(t *testing.T) {
	b := &Bus{prefix: DefaultPrefix}

	assert.Equal(t, "thunderdome.ws.poker.0b8c-4d", b.subject("poker", "0b8c-4d"))
	for _, room := range []string{"a.b", "*", ">", "a b", "", "_control"} {
		subject := b.subject("poker", room)
		assert.Len(t, strings.Split(subject, "."), 4, "%q stays one token: %s", room, subject)
		assert.NotContains(t, strings.TrimPrefix(subject, DefaultPrefix+".poker."), "*")
		assert.NotContains(t, strings.TrimPrefix(subject, DefaultPrefix+".poker."), ">")
	}
	assert.NotEqual(t, b.subject("poker", "a.b"), b.subject("poker", "a~2e~b"), "encoding can't be forged")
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

// serverURL is the NATS server these tests need, from TEST_NATS_URL
func serverURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("TEST_NATS_URL is not set")
	}

	return url
}

func newBus(t *testing.T, url string) *Bus {
	t.Helper()
	b, err := New(Config{URLs: url}, logger())
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	return b
}

func subscribe(t *testing.T, b *Bus, namespace string, room string) *inbox {
	t.Helper()
	in := &inbox{}
	unsubscribe, err := b.Subscribe(namespace, room, in.handle)
	require.NoError(t, err)
	t.Cleanup(unsubscribe)

	return in
}

func TestNATSBus(t *testing.T) {
	url := serverURL(t)
	ctx := context.Background()

	t.Run("an envelope reaches the room on another node, and the publisher's own subscribers once", func(t *testing.T) {
		a, b := newBus(t, url), newBus(t, url)
		onA, onB := subscribe(t, a, "poker", "room1"), subscribe(t, b, "poker", "room1")
		want := wshub.Envelope{Kind: wshub.KindBroadcast, Namespace: "poker", Room: "room1", Origin: "node-a", Data: []byte("hi")}

		require.NoError(t, a.Publish(ctx, want))

		require.Eventually(t, func() bool { return onB.count() == 1 }, 5*time.Second, 10*time.Millisecond)
		assert.Equal(t, want, onB.all()[0])
		time.Sleep(200 * time.Millisecond)
		assert.Equal(t, 1, onA.count())
		assert.Equal(t, 1, onB.count())
	})

	t.Run("rooms and games stay apart, whatever the room is called", func(t *testing.T) {
		a, b := newBus(t, url), newBus(t, url)
		same := subscribe(t, b, "poker", "room.2")
		wildcard := subscribe(t, b, "poker", "*")
		everything := subscribe(t, b, "poker", ">")
		otherGame := subscribe(t, b, "retro", "room.2")

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room.2"}))

		require.Eventually(t, func() bool { return same.count() == 1 }, 5*time.Second, 10*time.Millisecond)
		time.Sleep(200 * time.Millisecond)
		assert.Zero(t, wildcard.count())
		assert.Zero(t, everything.count())
		assert.Zero(t, otherGame.count())
	})

	t.Run("a node hears nothing once it stops following the room", func(t *testing.T) {
		a, b := newBus(t, url), newBus(t, url)
		in := &inbox{}
		unsubscribe, err := b.Subscribe("poker", "room3", in.handle)
		require.NoError(t, err)
		unsubscribe()
		unsubscribe()

		require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room3"}))

		time.Sleep(200 * time.Millisecond)
		assert.Zero(t, in.count())
		assert.Empty(t, b.rooms)
	})

	t.Run("envelopes arrive in the order they were published", func(t *testing.T) {
		a, b := newBus(t, url), newBus(t, url)
		in := subscribe(t, b, "poker", "room4")

		for i := range 200 {
			require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room4", Data: []byte{byte(i)}}))
		}

		require.Eventually(t, func() bool { return in.count() == 200 }, 5*time.Second, 10*time.Millisecond)
		for i, e := range in.all() {
			require.Equal(t, []byte{byte(i)}, e.Data)
		}
	})

	t.Run("an envelope bigger than the server takes is refused", func(t *testing.T) {
		a := newBus(t, url)
		tooBig := make([]byte, a.nc.MaxPayload())

		err := a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room5", Data: tooBig})

		assert.ErrorIs(t, err, ErrTooLarge)
	})
}

// proxy forwards connections to the server, and can cut them off to look like a network failure
type proxy struct {
	listener net.Listener
	mu       sync.Mutex
	conns    []net.Conn
}

func newProxy(t *testing.T, target string) *proxy {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	p := &proxy{listener: listener}
	t.Cleanup(func() { _ = listener.Close(); p.cut() })

	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			server, err := net.Dial("tcp", target)
			if err != nil {
				_ = client.Close()
				continue
			}
			p.mu.Lock()
			p.conns = append(p.conns, client, server)
			p.mu.Unlock()
			go func() { _, _ = io.Copy(server, client); _ = server.Close() }()
			go func() { _, _ = io.Copy(client, server); _ = client.Close() }()
		}
	}()

	return p
}

func (p *proxy) url() string { return "nats://" + p.listener.Addr().String() }

func (p *proxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		_ = c.Close()
	}
	p.conns = nil
}

func TestNATSBusAfterAConnectionIsLost(t *testing.T) {
	url := serverURL(t)
	ctx := context.Background()
	hostPort := strings.TrimPrefix(url, "nats://")
	p := newProxy(t, hostPort)
	a, b := newBus(t, url), newBus(t, p.url())
	onA := subscribe(t, a, "poker", "room1")
	onB := subscribe(t, b, "poker", "room1")
	require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room1"}))
	require.Eventually(t, func() bool { return onB.count() == 1 }, 5*time.Second, 10*time.Millisecond)

	p.cut()

	// it follows the room again by itself, and asks the others who they have
	require.Eventually(t, func() bool {
		for _, e := range onA.all() {
			if e.Kind == wshub.KindPresenceSync {
				return true
			}
		}

		return false
	}, 15*time.Second, 20*time.Millisecond, "the others are asked for their presence")
	before := onB.count()
	require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "y", Namespace: "poker", Room: "room1"}))
	require.Eventually(t, func() bool { return onB.count() == before+1 }, 5*time.Second, 10*time.Millisecond)
}

func TestNATSBusMeetsTheContract(t *testing.T) {
	url := serverURL(t)
	p := newProxy(t, strings.TrimPrefix(url, "nats://"))

	bustest.Run(t, bustest.Harness{
		Pings: true,
		New: func(t *testing.T) wshub.Bus {
			// every node goes through the proxy, so cutting it is a lost connection for all of them
			b, err := New(Config{URLs: p.url()}, logger())
			require.NoError(t, err)

			return b
		},
		Disrupt:    func(*testing.T) { p.cut() },
		MaxPayload: 1 << 20,
	})
}
