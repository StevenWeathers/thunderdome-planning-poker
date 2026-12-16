package redisbus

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
	ctx := context.Background()

	t.Run("one way of reaching Redis exactly", func(t *testing.T) {
		_, err := New(ctx, Config{}, logger())
		assert.Error(t, err)
		_, err = New(ctx, Config{URL: "redis://x", ClusterAddrs: []string{"y:1"}}, logger())
		assert.Error(t, err)
		_, err = New(ctx, Config{Sentinel: Sentinel{MasterName: "m"}}, logger())
		assert.Error(t, err, "Sentinel needs addresses")
	})

	t.Run("a URL that isn't one is refused without echoing it", func(t *testing.T) {
		_, err := New(ctx, Config{URL: "http://user:secret@host"}, logger())
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "secret")
	})

	t.Run("an unreachable server fails at once", func(t *testing.T) {
		_, err := New(ctx, Config{URL: "redis://127.0.0.1:1"}, logger())
		assert.Error(t, err)
	})

	t.Run("a CA file that holds no certificate is refused", func(t *testing.T) {
		empty := t.TempDir() + "/ca.pem"
		require.NoError(t, os.WriteFile(empty, []byte("nothing"), 0o600))
		_, err := New(ctx, Config{URL: "redis://127.0.0.1:1", CAFile: empty}, logger())
		assert.ErrorContains(t, err, "certificate")
	})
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

// servers are the Redis compatible servers these tests need, from TEST_REDIS_URL, several separated by commas
func servers(t *testing.T) []string {
	t.Helper()
	urls := os.Getenv("TEST_REDIS_URL")
	if urls == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}

	return strings.Split(urls, ",")
}

func newBus(t *testing.T, url string) *Bus {
	t.Helper()
	b, err := New(context.Background(), Config{URL: url}, logger())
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

func TestRedisBus(t *testing.T) {
	ctx := context.Background()
	for _, url := range servers(t) {
		t.Run(url, func(t *testing.T) {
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
				same := subscribe(t, b, "poker", "room:2")
				glob := subscribe(t, b, "poker", "*")
				otherGame := subscribe(t, b, "retro", "room:2")

				require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room:2"}))

				require.Eventually(t, func() bool { return same.count() == 1 }, 5*time.Second, 10*time.Millisecond)
				time.Sleep(200 * time.Millisecond)
				assert.Zero(t, glob.count())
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
				assert.Empty(t, b.byChannel)
			})

			t.Run("envelopes, big ones too, arrive in the order they were published", func(t *testing.T) {
				a, b := newBus(t, url), newBus(t, url)
				in := subscribe(t, b, "poker", "room4")
				big := []byte(strings.Repeat("0123456789", 200_000))

				for i := range 100 {
					data := []byte{byte(i)}
					if i == 50 {
						data = big
					}
					require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room4", Data: data}))
				}

				require.Eventually(t, func() bool { return in.count() == 100 }, 10*time.Second, 10*time.Millisecond)
				for i, e := range in.all() {
					if i == 50 {
						require.Equal(t, big, e.Data)
						continue
					}
					require.Equal(t, []byte{byte(i)}, e.Data)
				}
			})
		})
	}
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

func (p *proxy) url() string { return "redis://" + p.listener.Addr().String() }

func (p *proxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		_ = c.Close()
	}
	p.conns = nil
}

func TestRedisBusAfterAConnectionIsLost(t *testing.T) {
	url := servers(t)[0]
	ctx := context.Background()
	p := newProxy(t, strings.TrimPrefix(url, "redis://"))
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

// TestRedisBusInACluster needs the address of a Redis Cluster node in TEST_REDIS_CLUSTER, with the 7 or later that
// sharded Pub/Sub needs
func TestRedisBusInACluster(t *testing.T) {
	address := os.Getenv("TEST_REDIS_CLUSTER")
	if address == "" {
		t.Skip("TEST_REDIS_CLUSTER is not set")
	}
	ctx := context.Background()
	newClusterBus := func() *Bus {
		b, err := New(ctx, Config{ClusterAddrs: []string{address}}, logger())
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.Close() })

		return b
	}
	a, b := newClusterBus(), newClusterBus()
	// rooms in different slots each get a connection of their own
	one, two := subscribe(t, b, "poker", "room1"), subscribe(t, b, "poker", "room2")

	require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room1", Data: []byte("1")}))
	require.NoError(t, a.Publish(ctx, wshub.Envelope{Kind: "x", Namespace: "poker", Room: "room2", Data: []byte("2")}))

	require.Eventually(t, func() bool { return one.count() == 1 && two.count() == 1 }, 5*time.Second, 10*time.Millisecond)
	assert.Equal(t, []byte("1"), one.all()[0].Data)
	assert.Equal(t, []byte("2"), two.all()[0].Data)

	unsubscribe, err := b.Subscribe("poker", "room3", func(wshub.Envelope) {})
	require.NoError(t, err)
	unsubscribe()
	assert.Len(t, b.rooms, 2)
}

func TestRedisBusMeetsTheContract(t *testing.T) {
	for _, url := range servers(t) {
		t.Run(url, func(t *testing.T) {
			p := newProxy(t, strings.TrimPrefix(url, "redis://"))

			bustest.Run(t, bustest.Harness{
				Pings: true,
				New: func(t *testing.T) wshub.Bus {
					b, err := New(context.Background(), Config{URL: p.url()}, logger())
					require.NoError(t, err)

					return b
				},
				Disrupt: func(*testing.T) { p.cut() },
			})
		})
	}
}
