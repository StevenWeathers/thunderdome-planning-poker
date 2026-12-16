package wshub

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// node is a hub on a shared bus, standing in for a server instance
type node struct {
	hub *Hub
	// retreated are the users the hub marked as having left, in order
	mu        sync.Mutex
	retreated []string
}

func newNode(t *testing.T, bus Bus, handlers map[string]func(context.Context, string, string, string) (any, []byte, error, bool)) *node {
	t.Helper()

	return newNodeIn(t, bus, "poker", handlers)
}

// newNodeIn is a node of the game with the namespace
func newNodeIn(t *testing.T, bus Bus, namespace string, handlers map[string]func(context.Context, string, string, string) (any, []byte, error, bool)) *node {
	t.Helper()

	return newNodeWith(t, bus, Config{Namespace: namespace}, handlers)
}

// newNodeWith is a node with the configuration
func newNodeWith(t *testing.T, bus Bus, config Config, handlers map[string]func(context.Context, string, string, string) (any, []byte, error, bool)) *node {
	t.Helper()

	n := &node{}
	n.hub = NewHub(otelzap.New(zap.NewNop()), RoomType{Config: config, Events: handlers, RetreatUser: func(_ string, userID string) string {
		n.mu.Lock()
		defer n.mu.Unlock()
		n.retreated = append(n.retreated, userID)

		return "[]"
	}})
	n.hub.bus = bus
	// quick enough to see a node go quiet, and slow enough not to get in the way
	n.hub.presenceRefresh = 50 * time.Millisecond
	go n.hub.Run()

	return n
}

func (n *node) retreatedUsers() []string {
	n.mu.Lock()
	defer n.mu.Unlock()

	return append([]string(nil), n.retreated...)
}

// join registers a connection without a socket behind it, which these tests never close through the hub
func (n *node) join(roomID string, userID string) Subscription {
	sub := Subscription{Conn: Connection{send: make(chan []byte, 16)}, RoomID: roomID, UserID: userID}
	n.hub.Register(sub)

	return sub
}

func (n *node) watch(roomID string, name string) Subscription {
	sub := Subscription{
		Conn: Connection{send: make(chan []byte, 16)}, RoomID: roomID, UserID: name,
		Watcher: &thunderdome.Watcher{ID: name, Name: name},
	}
	n.hub.Register(sub)

	return sub
}

// next returns the next event of the connection, or fails when there is none soon
func next(t *testing.T, sub Subscription) SocketEvent {
	t.Helper()

	select {
	case data, ok := <-sub.Conn.send:
		require.True(t, ok, "connection was closed")
		var event SocketEvent
		require.NoError(t, json.Unmarshal(data, &event))

		return event
	case <-time.After(2 * time.Second):
		require.FailNow(t, "no event")
		return SocketEvent{}
	}
}

// nextWatchers is the names in the next watchers event
func nextWatchers(t *testing.T, sub Subscription) []string {
	t.Helper()

	event := next(t, sub)
	require.Equal(t, "watchers_updated", event.Type)
	var watchers []thunderdome.Watcher
	require.NoError(t, json.Unmarshal([]byte(event.Value), &watchers))
	names := make([]string, 0, len(watchers))
	for _, w := range watchers {
		names = append(names, w.Name)
	}

	return names
}

// closed reports whether the hub closed the connection
func closed(sub Subscription) bool {
	timeout := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-sub.Conn.send:
			if !ok {
				return true
			}
		case <-timeout:
			return false
		}
	}
}

// open reports whether the connection is still open after giving a revocation time to arrive
func open(sub Subscription) bool {
	deadline := time.After(150 * time.Millisecond)
	for {
		select {
		case _, ok := <-sub.Conn.send:
			if !ok {
				return false
			}
		case <-deadline:
			return true
		}
	}
}

func TestRevocationReachesEveryNode(t *testing.T) {
	t.Run("a user's connections on other nodes are closed", func(t *testing.T) {
		bus := NewMemoryBus()
		a, b := newNode(t, bus, nil), newNode(t, bus, nil)
		onA, onB, other := a.join("room1", "removed"), b.join("room1", "removed"), b.join("room1", "kept")

		a.hub.RevokeUser("removed")

		assert.True(t, closed(onA))
		assert.True(t, closed(onB))
		assert.True(t, open(other))
	})

	t.Run("every connection on every node is closed", func(t *testing.T) {
		bus := NewMemoryBus()
		a, b := newNode(t, bus, nil), newNode(t, bus, nil)
		onA, onB := a.join("room1", "one"), b.join("room2", "two")

		b.hub.RevokeAll()

		assert.True(t, closed(onA))
		assert.True(t, closed(onB))
	})

	t.Run("each node checks its own connections against the membership check", func(t *testing.T) {
		bus := NewMemoryBus()
		a, b := newNode(t, bus, nil), newNode(t, bus, nil)
		for _, n := range []*node{a, b} {
			n.hub.membershipCheck = (func(_ context.Context, _ string, userID string) bool { return userID != "removed" })
		}
		onA, onB, kept := a.join("room1", "removed"), b.join("room1", "removed"), b.join("room1", "kept")

		a.hub.RevokeNonMembers(context.Background())

		assert.True(t, closed(onA))
		assert.True(t, closed(onB))
		assert.True(t, open(kept))
	})

	t.Run("a hub of another game is left alone", func(t *testing.T) {
		bus := NewMemoryBus()
		poker := newNode(t, bus, nil)
		retro := newNodeIn(t, bus, "retro", nil)
		onRetro := retro.join("room1", "user")
		onPoker := poker.join("room1", "user")

		poker.hub.RevokeUser("user")

		assert.True(t, closed(onPoker))
		assert.True(t, open(onRetro))
	})
}

func TestBroadcastDoesNotNeedConnectionsHere(t *testing.T) {
	handlers := map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
		"hello": func(_ context.Context, _ string, _ string, _ string) (any, []byte, error, bool) {
			return nil, CreateSocketEvent("hello", "", ""), nil, false
		},
	}
	bus := NewMemoryBus()
	a, apiNode := newNode(t, bus, nil), newNode(t, bus, handlers)
	onA := a.join("room1", "user")
	require.Eventually(t, func() bool { return subscribed(bus, "poker", "room1") }, time.Second, 5*time.Millisecond)

	_, err := apiNode.hub.ProcessAPIEventHandler(context.Background(), "user", "room1", "hello", "")

	require.NoError(t, err)
	assert.Equal(t, "hello", next(t, onA).Type)
}

func TestWatchersAreMergedAcrossNodes(t *testing.T) {
	bus := NewMemoryBus()
	a, b := newNode(t, bus, nil), newNode(t, bus, nil)
	onA := a.join("room1", "participant")
	zoe := b.watch("room1", "Zoe")

	assert.Equal(t, []string{"Zoe"}, nextWatchers(t, onA), "told of a viewer on another node")
	assert.Equal(t, []string{"Zoe"}, nextWatchers(t, zoe))

	ann := a.watch("room1", "Ann")
	assert.Equal(t, []string{"Ann", "Zoe"}, nextWatchers(t, onA))
	assert.Equal(t, []string{"Ann", "Zoe"}, nextWatchers(t, zoe))
	assert.Equal(t, []string{"Ann", "Zoe"}, nextWatchers(t, ann))

	// a node joining later is told who is already watching, without anyone changing
	late := b.join("room1", "late")
	assert.Equal(t, []string{"Ann", "Zoe"}, nextWatchers(t, late))
}

func TestWatchersOfANodeThatWentQuietAreForgotten(t *testing.T) {
	bus := NewMemoryBus()
	a := newNode(t, bus, nil)
	onA := a.join("room1", "participant")
	require.Eventually(t, func() bool { return subscribed(bus, "poker", "room1") }, time.Second, 5*time.Millisecond)

	// a node that says once who it has, and is never heard from again
	data, err := json.Marshal(presence{Users: []string{}, Watchers: []thunderdome.Watcher{{ID: "z", Name: "Zoe"}}})
	require.NoError(t, err)
	require.NoError(t, bus.Publish(context.Background(), Envelope{
		Kind: KindPresence, Namespace: "poker", Room: "room1", Origin: "ghost", Data: data,
	}))

	assert.Equal(t, []string{"Zoe"}, nextWatchers(t, onA))
	assert.Equal(t, []string{}, nextWatchers(t, onA), "forgotten once it stopped refreshing")
}

func TestUserLeavesOnlyWhenTheirLastConnectionCloses(t *testing.T) {
	t.Run("a connection on its own has left", func(t *testing.T) {
		a := newNode(t, NewMemoryBus(), nil)
		sub := a.join("room1", "user")

		assert.True(t, a.hub.HasLeft(sub))
	})

	t.Run("another tab here means they haven't", func(t *testing.T) {
		a := newNode(t, NewMemoryBus(), nil)
		first := a.join("room1", "user")
		a.join("room1", "user")

		assert.False(t, a.hub.HasLeft(first))
	})

	t.Run("a viewer's connection doesn't hold a participant in the room", func(t *testing.T) {
		a := newNode(t, NewMemoryBus(), nil)
		sub := a.join("room1", "user")
		a.watch("room1", "user")

		assert.True(t, a.hub.HasLeft(sub))
	})

	t.Run("a tab on another node means they haven't, until that one goes too", func(t *testing.T) {
		bus := NewMemoryBus()
		a, b := newNode(t, bus, nil), newNode(t, bus, nil)
		observer := a.join("room1", "observer")
		onA := a.join("room1", "user")
		onB := b.join("room1", "user")
		// a sees b's connection once b has said so
		require.Eventually(t, func() bool { return a.knows("room1", "user") }, 2*time.Second, 5*time.Millisecond)

		assert.False(t, a.hub.HasLeft(onA), "left to the other node")
		assert.Empty(t, a.retreatedUsers())

		// the connection then closes, as it does after the check
		a.hub.DisconnectWhere(func(_ string, userID string) bool { return userID == "user" })
		require.True(t, closed(onA))
		b.hub.DisconnectWhere(func(string, string) bool { return true })
		require.True(t, closed(onB))

		require.Eventually(t, func() bool { return len(a.retreatedUsers()) == 1 }, 2*time.Second, 5*time.Millisecond)
		assert.Equal(t, []string{"user"}, a.retreatedUsers())
		assert.Equal(t, "user_left", next(t, observer).Type, "the room is told")
	})

	t.Run("a connection that comes back cancels the wait", func(t *testing.T) {
		bus := NewMemoryBus()
		a, b := newNode(t, bus, nil), newNode(t, bus, nil)
		onA := a.join("room1", "user")
		b.join("room1", "user")
		require.Eventually(t, func() bool { return a.knows("room1", "user") }, 2*time.Second, 5*time.Millisecond)
		require.False(t, a.hub.HasLeft(onA))

		a.join("room1", "user")
		b.hub.DisconnectWhere(func(string, string) bool { return true })

		time.Sleep(200 * time.Millisecond)
		assert.Empty(t, a.retreatedUsers())
	})
}

// knows reports whether the node has been told another node has the user in the room
func (n *node) knows(roomID string, userID string) bool {
	response := make(chan bool, 1)
	n.hub.inbox <- func() { response <- n.hub.remoteHas(roomID, userID) }

	return <-response
}

// recordedClaims is a claim store that only notes who was released, standing in for one every node shares
type recordedClaims struct {
	Claims
	mu       sync.Mutex
	released []string
}

func (r *recordedClaims) ReleaseUser(roomID string, userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.released = append(r.released, roomID+"/"+userID)
}

func (r *recordedClaims) releasedUsers() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]string(nil), r.released...)
}

func TestClaimsAreReleasedWhenTheLastConnectionAnywhereCloses(t *testing.T) {
	bus := NewMemoryBus()
	store := &recordedClaims{}
	a := newNodeWith(t, bus, Config{Namespace: "poker", Claims: store}, nil)
	b := newNodeWith(t, bus, Config{Namespace: "poker", Claims: store}, nil)
	onA := a.join("room1", "user")
	onB := b.join("room1", "user")
	require.Eventually(t, func() bool { return a.knows("room1", "user") && b.knows("room1", "user") }, 2*time.Second, 5*time.Millisecond)

	a.hub.Unregister(onA)
	time.Sleep(100 * time.Millisecond)
	assert.Empty(t, store.releasedUsers(), "still connected to the other node")

	b.hub.Unregister(onB)
	require.Eventually(t, func() bool { return len(store.releasedUsers()) == 1 }, 2*time.Second, 5*time.Millisecond)
	assert.Equal(t, []string{"room1/user"}, store.releasedUsers())
}

func TestInvalidationReachesOtherNodesInOrder(t *testing.T) {
	bus := NewMemoryBus()
	a, b := newNode(t, bus, nil), newNode(t, bus, nil)
	var mu sync.Mutex
	var got []string
	b.hub.invalidated = (func(roomID string, key string) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, roomID+"/"+key)
	})
	var own []string
	a.hub.invalidated = (func(roomID string, key string) { own = append(own, roomID+"/"+key) })
	a.join("room1", "ann")
	sub := b.join("room1", "bob")
	require.Eventually(t, func() bool { return subscribed(bus, "poker", "room1") }, 2*time.Second, 5*time.Millisecond)
	require.Eventually(t, func() bool { return a.knows("room1", "bob") }, 2*time.Second, 5*time.Millisecond)

	a.hub.Invalidate("room1", "view")
	a.hub.Broadcast(Message{Room: "room1", Data: CreateSocketEvent("phase_updated", "", "")})

	require.Eventually(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 1 }, 2*time.Second, 5*time.Millisecond)
	assert.Equal(t, []string{"room1/view"}, got)
	assert.Equal(t, "phase_updated", next(t, sub).Type)
	assert.Empty(t, own, "the node that changed it already knows")
}

func TestAHubTakesItsBusAndClaimsFromTheCluster(t *testing.T) {
	bus := NewMemoryBus()
	var asked []string
	store := NewClaims()
	cluster := &Cluster{Bus: bus, Claims: func(namespace string) ClaimStore {
		asked = append(asked, namespace)
		return store
	}}

	hub := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{Namespace: "retro", Cluster: cluster}})

	assert.Same(t, bus, hub.bus)
	assert.Same(t, store, hub.Claims())
	assert.Equal(t, []string{"retro"}, asked)
	assert.NoError(t, cluster.Ping(context.Background()))
	assert.NoError(t, (*Cluster)(nil).Ping(context.Background()))
	assert.NoError(t, (*Cluster)(nil).Close())

	own := NewHub(otelzap.New(zap.NewNop()), RoomType{Config: Config{Namespace: "retro"}})
	assert.NotSame(t, bus, own.bus, "without a cluster a hub keeps its own bus")
}

type failingBus struct{ *MemoryBus }

func (failingBus) Publish(context.Context, Envelope) error { return errors.New("down") }

func TestClusterStats(t *testing.T) {
	t.Run("a cluster counts what goes wrong with its own counters", func(t *testing.T) {
		counters := &Counters{}
		cluster := &Cluster{Bus: failingBus{NewMemoryBus()}, Counters: counters}
		other := &Cluster{Bus: NewMemoryBus(), Counters: &Counters{}}

		counters.Reconnected()
		counters.Reconnected()
		hub := NewHub(nil, RoomType{Config: Config{Cluster: cluster, Namespace: "poker"}})
		hub.publish(Envelope{Kind: KindBroadcast, Namespace: "poker", Room: "room"})

		assert.Equal(t, Stats{PublishErrors: 1, Reconnects: 2}, cluster.Stats())
		assert.Equal(t, Stats{}, other.Stats(), "another cluster is not counted in")
	})

	t.Run("no cluster, no counters, no trouble", func(t *testing.T) {
		var none *Cluster
		var counters *Counters

		counters.Reconnected()
		assert.Equal(t, Stats{}, none.Stats())
		assert.Equal(t, Stats{}, (&Cluster{}).Stats())
		hub := NewHub(nil, RoomType{})
		assert.NotPanics(t, func() { hub.publish(Envelope{Room: "room"}) })
	})
}
