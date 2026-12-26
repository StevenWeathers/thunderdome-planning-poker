package wshub

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

const (
	// Maximum message size allowed from peer.
	maxMessageSize = 1024 * 1024
)

// Message represents a message sent to the websocket hub.
type Message struct {
	Data []byte `json:"data"`
	Room string `json:"room"`
}

// unicastMessage is data for a single connection in a room
type unicastMessage struct {
	room string
	conn Connection
	data []byte
}

type roomExistsRequest struct {
	room     string
	response chan bool
}

// clientErrorCode matches the SCREAMING_SNAKE_CODE sentinel errors that are safe to show a client
var clientErrorCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,63}$`)

// member is a user connected to a room.
type member struct {
	roomID string
	userID string
}

// Hub maintains the set of active connections and broadcasts messages to the connections.
type Hub struct {
	rooms                     map[string]map[Connection]string
	watchers                  map[Connection]thunderdome.Watcher
	broadcast                 chan Message
	unicast                   chan unicastMessage
	register                  chan Subscription
	unregister                chan Subscription
	roomExists                chan roomExistsRequest
	members                   chan chan []member
	disconnect                chan []member
	logger                    *otelzap.Logger
	config                    *Config
	eventHandlers             map[string]func(context.Context, string, string, string) (any, []byte, error, bool)
	facilitatorOnlyOperations map[string]struct{}
	confirmFacilitator        func(roomId string, userId string) error
	retreatUser               func(roomId string, userId string) string
	confirmParticipant        func(ctx context.Context, roomID string, userID string) error
	redactor                  func(roomID string, userID string, data []byte) []byte
	eventGuard                func(ctx context.Context, roomID string, userID string, eventType string) error
	claims                    ClaimStore
	// invalidated is told of what other nodes changed in a room, from the bus's goroutines
	invalidated func(roomID string, key string)
	bus         Bus
	nodeID      string
	// membershipCheck tells whether a user may still be connected to a room, for RevokeNonMembers
	membershipCheck func(ctx context.Context, roomID string, userID string) bool

	// the rest is only for Run to use

	// unsubscribe by room, for the rooms with connections here or a retreat waiting on another node
	unsubscribe map[string]func()
	// remote is who other nodes have connected to a room, by room and node
	remote map[string]map[string]remotePresence
	// pending are the users whose last connection here closed while another node still had them, by room. Whoever
	// they were left to is told when it's gone.
	pending map[string]map[string]struct{}
	// dirty are the rooms whose connections here changed since it was last announced
	dirty map[string]struct{}
	// inbox runs what the bus delivers that has to happen in Run
	inbox chan func()
	// outbox holds what Run publishes, so it never waits on the bus
	outbox chan Envelope
	// leave asks whether a user who has just gone should be retreated from the room
	leave           chan leaveRequest
	presenceRefresh time.Duration
	now             func() time.Time
}

// subscribeRoom starts passing the room's envelopes from other nodes to its connections. Only Run may call it.
func (h *Hub) subscribeRoom(roomID string) {
	if _, ok := h.unsubscribe[roomID]; ok {
		return
	}
	unsubscribe, err := h.bus.Subscribe(h.config.Namespace, roomID, func(e Envelope) {
		if e.Origin == h.nodeID {
			return
		}
		switch e.Kind {
		case KindBroadcast:
			h.broadcast <- Message{Data: e.Data, Room: roomID}
		case KindPresence:
			var p presence
			if err := json.Unmarshal(e.Data, &p); err != nil {
				h.logError("presence error", err, roomID)
				return
			}
			h.inbox <- func() { h.applyRemote(roomID, e.Origin, p) }
		case KindInvalidate:
			if h.invalidated != nil {
				h.invalidated(roomID, string(e.Data))
			}
		case KindPresenceSync:
			h.inbox <- func() {
				if len(h.rooms[roomID]) > 0 {
					h.announce(roomID)
				}
			}
		}
	})
	if err != nil {
		h.logError("subscribe room error", err, roomID)
		return
	}
	h.unsubscribe[roomID] = unsubscribe
	// the others only say who they have when it changes, so ask
	h.enqueue(Envelope{Kind: KindPresenceSync, Namespace: h.config.Namespace, Room: roomID, Origin: h.nodeID})
}

// dropRoom removes the room once nobody is connected to it. Only Run may call it.
func (h *Hub) dropRoom(roomID string) {
	if len(h.rooms[roomID]) > 0 {
		return
	}
	delete(h.rooms, roomID)
	h.releaseRoom(roomID)
}

// releaseRoom stops following a room that has no connections here, once no retreat is waiting on another node. Only
// Run may call it.
func (h *Hub) releaseRoom(roomID string) {
	if len(h.rooms[roomID]) > 0 || len(h.pending[roomID]) > 0 {
		return
	}
	if unsubscribe, ok := h.unsubscribe[roomID]; ok {
		unsubscribe()
		delete(h.unsubscribe, roomID)
	}
	delete(h.remote, roomID)
	delete(h.pending, roomID)
}

// logError logs without a request, and is safe for a hub made without a logger
func (h *Hub) logError(msg string, err error, roomID string) {
	if h.logger != nil {
		h.logger.Error(msg, zap.Error(err), zap.String("room_id", roomID))
	}
}

// ConfirmParticipant returns an error unless the user may take part in the room
func (h *Hub) ConfirmParticipant(ctx context.Context, roomID string, userID string) error {
	if h.confirmParticipant == nil {
		return nil
	}

	return h.confirmParticipant(ctx, roomID, userID)
}

// Handler handles an event a user sent to a room. It returns what an API caller is given, the message to broadcast to the
// room, an error to refuse the event with, and whether to close the connection.
type Handler = func(ctx context.Context, roomID string, userID string, value string) (any, []byte, error, bool)

// RoomType declares a game's rooms: its events, who may send each, what is kept from whom and who may stay. A hub
// takes all of it when made, so nothing is added to a hub afterwards.
type RoomType struct {
	Config Config
	// Events are the events a client or the API may send, by name
	Events map[string]Handler
	// FacilitatorEvents are the events only a facilitator may send, as ConfirmFacilitator says. An event is declared in
	// Events or here, never both, so that one that needs a facilitator can't be left open by forgetting a second list.
	FacilitatorEvents map[string]Handler
	// ConfirmFacilitator returns an error unless the user is a facilitator of the room
	ConfirmFacilitator func(roomID string, userID string) error
	// RetreatUser marks a user who has left the room and returns what is told to the others, nothing when it is not
	RetreatUser func(roomID string, userID string) string
	// RequireParticipant makes every event, from a socket or the API, depend on the user being allowed to take part in
	// the room and not just watch it
	RequireParticipant func(ctx context.Context, roomID string, userID string) error
	// Redact is done to each message before it is queued for a person in a room: it returns what that person may see of
	// it, or nothing to leave it out
	Redact func(roomID string, userID string, data []byte) []byte
	// Guard makes every event, from a socket or the API, depend on it allowing it
	Guard func(ctx context.Context, roomID string, userID string, eventType string) error
	// Membership tells whether a user may stay connected to a room, for RevokeNonMembers. Every node runs it for its own
	// connections.
	Membership func(ctx context.Context, roomID string, userID string) bool
	// Invalidated is what is done when another node reports a change to something it remembers of a room, such as a
	// cached setting that decides what people may see. The key is the one the other node gave Invalidate. It is called
	// from the bus's goroutines, so it must be safe to call concurrently.
	Invalidated func(roomID string, key string)
}

// NewHub creates a websocket hub for the rooms the type declares.
func NewHub(logger *otelzap.Logger, room RoomType) *Hub {
	config := room.Config

	handlers := make(map[string]Handler, len(room.Events)+len(room.FacilitatorEvents))
	for name, handler := range room.Events {
		handlers[name] = handler
	}
	facilitatorOnly := make(map[string]struct{}, len(room.FacilitatorEvents))
	for name, handler := range room.FacilitatorEvents {
		if _, declared := handlers[name]; declared {
			panic("wshub: event " + name + " is declared both as an event and as a facilitator event")
		}
		handlers[name] = handler
		facilitatorOnly[name] = struct{}{}
	}

	return &Hub{
		broadcast:                 make(chan Message),
		unicast:                   make(chan unicastMessage),
		register:                  make(chan Subscription),
		unregister:                make(chan Subscription),
		rooms:                     make(map[string]map[Connection]string),
		watchers:                  make(map[Connection]thunderdome.Watcher),
		roomExists:                make(chan roomExistsRequest),
		members:                   make(chan chan []member),
		disconnect:                make(chan []member),
		logger:                    logger,
		config:                    &config,
		eventHandlers:             handlers,
		facilitatorOnlyOperations: facilitatorOnly,
		confirmFacilitator:        room.ConfirmFacilitator,
		retreatUser:               room.RetreatUser,
		confirmParticipant:        room.RequireParticipant,
		redactor:                  room.Redact,
		eventGuard:                room.Guard,
		membershipCheck:           room.Membership,
		invalidated:               room.Invalidated,
		claims:                    newClaimStore(config),
		bus:                       newBus(config),
		nodeID:                    uuid.NewString(),
		unsubscribe:               make(map[string]func()),
		remote:                    make(map[string]map[string]remotePresence),
		pending:                   make(map[string]map[string]struct{}),
		dirty:                     make(map[string]struct{}),
		inbox:                     make(chan func(), inboxSize),
		outbox:                    make(chan Envelope, outboxSize),
		leave:                     make(chan leaveRequest),
		presenceRefresh:           presenceRefresh,
		now:                       time.Now,
	}
}

// Claims returns the claims of the hub's rooms. A user's claims in a room are released when their last connection to
// it closes.
func (h *Hub) Claims() ClaimStore {
	return h.claims
}

// Run starts the hub.
func (h *Hub) Run() {
	h.subscribeControl()
	go h.publishLoop()
	refresh := time.NewTicker(h.presenceRefresh)
	defer refresh.Stop()

	for {
		select {
		case sub := <-h.register:
			if _, ok := h.rooms[sub.RoomID]; !ok {
				h.rooms[sub.RoomID] = make(map[Connection]string)
			}
			h.rooms[sub.RoomID][sub.Conn] = sub.UserID
			delete(h.pending[sub.RoomID], sub.UserID)
			h.subscribeRoom(sub.RoomID)
			h.dirty[sub.RoomID] = struct{}{}

			// queued here, so these follow what the connection is sent before its write pump starts
			if sub.Watcher != nil {
				h.watchers[sub.Conn] = *sub.Watcher
				h.send(sub.RoomID, h.watchersEvent(sub.RoomID))
			} else if h.hasWatchers(sub.RoomID) {
				sub.Conn.send <- h.watchersEvent(sub.RoomID)
			}

		case sub := <-h.unregister:
			h.dirty[sub.RoomID] = struct{}{}
			_, wasWatching := h.watchers[sub.Conn]
			delete(h.watchers, sub.Conn)
			// asked before the room is dropped, as dropping it forgets what other nodes said
			connectedElsewhere := h.remoteHas(sub.RoomID, sub.UserID)
			if _, ok := h.rooms[sub.RoomID]; ok {
				if _, ok := h.rooms[sub.RoomID][sub.Conn]; ok {
					delete(h.rooms[sub.RoomID], sub.Conn)
					sub.Conn.Close()
					h.dropRoom(sub.RoomID)
				}
			}
			// a user left to other nodes may have only been waiting on this connection to close
			h.resolvePending(sub.RoomID)
			// the connection may already be gone when it was disconnected or couldn't keep up
			if !h.isConnected(sub.RoomID, sub.UserID) && !connectedElsewhere {
				h.releaseClaims(sub.RoomID, sub.UserID)
			}
			if wasWatching {
				h.send(sub.RoomID, h.watchersEvent(sub.RoomID))
			}

		case m := <-h.broadcast:
			h.send(m.Room, m.Data)

		case m := <-h.unicast:
			// only still-registered connections, and never waiting on a slow one
			if _, ok := h.rooms[m.room][m.conn]; ok {
				select {
				case m.conn.send <- m.data:
				default:
				}
			}

		case response := <-h.members:
			members := make([]member, 0)
			for room, connections := range h.rooms {
				for _, userID := range connections {
					members = append(members, member{roomID: room, userID: userID})
				}
			}
			response <- members

		case revoked := <-h.disconnect:
			for _, m := range revoked {
				for conn, userID := range h.rooms[m.roomID] {
					if userID == m.userID {
						// the write pump closes the socket once the send channel is closed
						close(conn.send)
						delete(h.rooms[m.roomID], conn)
					}
				}
				h.dirty[m.roomID] = struct{}{}
				h.dropRoom(m.roomID)
				h.resolvePending(m.roomID)
			}

		case req := <-h.roomExists:
			_, exists := h.rooms[req.room]
			req.response <- exists

		case req := <-h.leave:
			req.response <- h.leaving(req.roomID, req.userID, req.conn)

		case f := <-h.inbox:
			f()

		case <-refresh.C:
			h.refreshPresence()
		}

		h.flushPresence()
	}
}

// send queues data for everyone in the room, dropping connections that can't keep up. Only Run may call it.
func (h *Hub) send(roomID string, data []byte) {
	connections, ok := h.rooms[roomID]
	if !ok {
		return
	}
	for conn, userID := range connections {
		out := data
		if h.redactor != nil {
			out = h.redactor(roomID, userID, data)
			if out == nil {
				continue
			}
		}
		select {
		case conn.Send() <- out:
		default:
			h.counters().connectionDropped()
			close(conn.Send())
			delete(connections, conn)
			h.dirty[roomID] = struct{}{}
			h.dropRoom(roomID)
		}
	}
}

// isConnected reports whether the user has any connection left in the room. Only Run may call it.
func (h *Hub) isConnected(roomID string, userID string) bool {
	for _, connectedUserID := range h.rooms[roomID] {
		if connectedUserID == userID {
			return true
		}
	}

	return false
}

// Register adds a subscription to the room. It returns once the room is followed on the bus, so that what is read
// afterwards misses nothing another node sends.
func (h *Hub) Register(sub Subscription) {
	h.register <- sub
	// Run takes this only once it has finished with the registration
	h.RoomExists(sub.RoomID)
}

// Unregister removes a subscription from the room.
func (h *Hub) Unregister(sub Subscription) {
	h.unregister <- sub
}

// Broadcast sends a message to all connections in the room, and through the bus to those on other nodes.
func (h *Hub) Broadcast(msg Message) {
	h.broadcast <- msg

	err := h.bus.Publish(context.Background(), Envelope{
		Kind:      KindBroadcast,
		Namespace: h.config.Namespace,
		Room:      msg.Room,
		Origin:    h.nodeID,
		Data:      msg.Data,
	})
	if err != nil {
		h.counters().publishFailed()
		h.logger.Error("publish room event error", zap.Error(err), zap.String("room_id", msg.Room))
	}
}

// sendEventError tells the sender of an event the hub's handler refused it. The code is only passed on when it is
// a SCREAMING_SNAKE_CODE sentinel error, anything else reaches the client as INTERNAL_ERROR.
func (h *Hub) sendEventError(sub *Subscription, eventType string, err error) {
	code := "INTERNAL_ERROR"
	if clientErrorCode.MatchString(err.Error()) {
		code = err.Error()
	}
	value, _ := json.Marshal(map[string]string{"event": eventType, "code": code})
	h.unicast <- unicastMessage{room: sub.RoomID, conn: sub.Conn, data: CreateSocketEvent("event_error", string(value), "")}
}

// IsWatching reports whether the user is a viewer who may only watch the room
func (h *Hub) IsWatching(ctx context.Context, roomID string, userID string) (bool, error) {
	err := h.ConfirmParticipant(ctx, roomID, userID)
	if errors.Is(err, thunderdome.ErrViewerReadOnly) {
		return true, nil
	}

	return false, err
}

// DisconnectWhere closes the connections of every room and user pair that matches. Sockets are only authorized
// when they connect, so this is how access is revoked afterwards. match runs on the calling goroutine.
func (h *Hub) DisconnectWhere(match func(roomID string, userID string) bool) {
	response := make(chan []member)
	h.members <- response

	revoked := make([]member, 0)
	for _, m := range <-response {
		if match(m.roomID, m.userID) {
			revoked = append(revoked, m)
		}
	}

	if len(revoked) > 0 {
		h.disconnect <- revoked
	}
}

// RoomExists checks if a room exists in the hub.
func (h *Hub) RoomExists(room string) bool {
	response := make(chan bool)
	h.roomExists <- roomExistsRequest{room: room, response: response}
	return <-response
}

// NewConnection creates a new websocket connection.
func (h *Hub) NewConnection(ws *websocket.Conn) Connection {
	return Connection{
		send:       make(chan []byte, 256),
		Ws:         ws,
		PingPeriod: h.config.PingPeriod(),
		WriteWait:  h.config.WriteWait(),
		PongWait:   h.config.PongWait(),
	}
}

// NewSubscriber creates a new subscription to the room for the given websocket connection.
func (h *Hub) NewSubscriber(ws *websocket.Conn, userID string, roomID string) Subscription {
	sub := Subscription{
		Conn:   h.NewConnection(ws),
		RoomID: roomID,
		UserID: userID,
	}

	h.Register(sub)

	return sub
}
