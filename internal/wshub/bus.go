package wshub

import (
	"cmp"
	"context"
	"slices"
	"sync"
)

// The kinds of envelope hubs send each other.
const (
	// KindBroadcast is an event for everyone in a room.
	KindBroadcast = "broadcast"
	// KindPresence says who a node has connected to a room, all of it each time.
	KindPresence = "presence"
	// KindPresenceSync asks the nodes with connections to a room to say who they have, sent when a node joins it.
	KindPresenceSync = "presence_sync"
	// KindRevoke closes connections on every node, sent to the ControlRoom.
	KindRevoke = "revoke"
	// KindInvalidate tells the other nodes with connections to a room that something they remember of it has changed.
	KindInvalidate = "invalidate"
)

// ControlRoom is the room of a namespace for what concerns no room in particular. Room IDs are UUIDs, so it can't
// clash with one.
const ControlRoom = "_control"

// Envelope is what travels over a Bus between hubs.
type Envelope struct {
	// Kind says what the envelope is for, so a driver can carry more than broadcasts later.
	Kind string
	// Namespace names the hub's game, so rooms of different games never meet on a shared bus.
	Namespace string
	Room      string
	// Origin is the node that published it, so a node can ignore its own echoes.
	Origin string
	Data   []byte
}

// Bus carries envelopes between the hubs of every node, so a room can have connections on more than one.
// Delivery is at most once and drivers differ in ordering and payload size, see their documentation.
type Bus interface {
	// Publish sends the envelope to every subscriber of its room, the publisher's own included.
	Publish(ctx context.Context, e Envelope) error
	// Subscribe calls handle for each envelope published to the room until the returned function is called. The hub
	// subscribes from its run loop, so it must not wait on the network for long. handle may block, and must not
	// change the envelope.
	Subscribe(namespace string, room string, handle func(Envelope)) (unsubscribe func(), err error)
	// Close stops the bus, ending its subscriptions.
	Close() error
}

type memorySubscriber struct {
	id     uint64
	handle func(Envelope)
}

// MemoryBus is the default Bus. It only reaches hubs in this process, so a hub with a bus of its own behaves as
// one without any.
type MemoryBus struct {
	mu     sync.RWMutex
	nextID uint64
	// subscribers by namespace and room
	rooms map[[2]string]map[uint64]memorySubscriber
}

// NewMemoryBus creates an in-process bus.
func NewMemoryBus() *MemoryBus {
	return &MemoryBus{rooms: make(map[[2]string]map[uint64]memorySubscriber)}
}

// Publish delivers the envelope to the room's subscribers on the calling goroutine, in subscription order.
func (b *MemoryBus) Publish(_ context.Context, e Envelope) error {
	b.mu.RLock()
	subscribers := make([]memorySubscriber, 0, len(b.rooms[[2]string{e.Namespace, e.Room}]))
	for _, s := range b.rooms[[2]string{e.Namespace, e.Room}] {
		subscribers = append(subscribers, s)
	}
	b.mu.RUnlock()

	// a handler may block, so none is called with the lock held
	slices.SortFunc(subscribers, func(a, b memorySubscriber) int { return cmp.Compare(a.id, b.id) })
	for _, s := range subscribers {
		s.handle(e)
	}

	return nil
}

// Subscribe adds a subscriber to the room.
func (b *MemoryBus) Subscribe(namespace string, room string, handle func(Envelope)) (func(), error) {
	key := [2]string{namespace, room}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextID++
	id := b.nextID
	if b.rooms[key] == nil {
		b.rooms[key] = make(map[uint64]memorySubscriber)
	}
	b.rooms[key][id] = memorySubscriber{id: id, handle: handle}

	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.rooms[key], id)
		if len(b.rooms[key]) == 0 {
			delete(b.rooms, key)
		}
	}, nil
}

// Close drops every subscription.
func (b *MemoryBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rooms = make(map[[2]string]map[uint64]memorySubscriber)

	return nil
}

// Has reports whether anything is subscribed to the room, for a bus that carries envelopes in to it and can skip
// the work of those nobody here wants.
func (b *MemoryBus) Has(namespace string, room string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return len(b.rooms[[2]string{namespace, room}]) > 0

}

// OnInvalidate sets what is done when another node reports a change to something it remembers of a room, such as a
// cached setting that decides what people may see. The key is the one the other node gave Invalidate. It is called from
// the bus's goroutines, so it must be safe to call concurrently. Call it before connections are accepted.
func (h *Hub) OnInvalidate(forget func(roomID string, key string)) {
	h.invalidated = forget
}

// Invalidate tells the other nodes with connections to the room that what they remember under the key is out of date.
// Call it after the change is stored and before broadcasting the event that depends on it, as the bus keeps the order
// so the other nodes forget it before they handle the event. It is not delivered to this node.
func (h *Hub) Invalidate(roomID string, key string) {
	err := h.bus.Publish(context.Background(), Envelope{
		Kind:      KindInvalidate,
		Namespace: h.config.Namespace,
		Room:      roomID,
		Origin:    h.nodeID,
		Data:      []byte(key),
	})
	if err != nil {
		publishErrors.Add(1)
		h.logError("publish invalidation error", err, roomID)
	}
}

// newBus is the bus a hub starts with: the cluster's, or one of its own that reaches no other node
func newBus(config Config) Bus {
	if config.Cluster != nil && config.Cluster.Bus != nil {
		return config.Cluster.Bus
	}

	return NewMemoryBus()
}
