package wshub

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// presenceRefresh is how often a node says again who it has connected, so one that was missed or went away is
	// sorted out
	presenceRefresh = 15 * time.Second
	// presenceMisses is how many refreshes a node may miss before what it said is forgotten
	presenceMisses = 3
	inboxSize      = 256
	outboxSize     = 256
	publishTimeout = 5 * time.Second
)

// presence is who a node has connected to a room. A node always says all of it, so the latest message replaces the
// last whatever the order they arrive in.
type presence struct {
	// Users are those taking part, each once however many connections they have
	Users    []string              `json:"users"`
	Watchers []thunderdome.Watcher `json:"watchers"`
}

type remotePresence struct {
	presence
	seen time.Time
}

type leaveRequest struct {
	roomID   string
	userID   string
	conn     Connection
	response chan bool
}

// localPresence is who is connected to the room here. Only Run may call it.
func (h *Hub) localPresence(roomID string) presence {
	p := presence{Users: make([]string, 0), Watchers: make([]thunderdome.Watcher, 0)}
	for conn, userID := range h.rooms[roomID] {
		if watcher, ok := h.watchers[conn]; ok {
			p.Watchers = append(p.Watchers, watcher)
		} else if !slices.Contains(p.Users, userID) {
			p.Users = append(p.Users, userID)
		}
	}
	slices.Sort(p.Users)
	p.Watchers = uniqueWatchers(p.Watchers)

	return p
}

// announce tells the other nodes who is connected to the room here. Only Run may call it.
func (h *Hub) announce(roomID string) {
	data, err := json.Marshal(h.localPresence(roomID))
	if err != nil {
		h.logError("marshal presence error", err, roomID)
		return
	}
	h.enqueue(Envelope{Kind: KindPresence, Namespace: h.config.Namespace, Room: roomID, Origin: h.nodeID, Data: data})
}

// flushPresence announces the rooms whose connections changed. Only Run may call it.
func (h *Hub) flushPresence() {
	for roomID := range h.dirty {
		h.announce(roomID)
		delete(h.dirty, roomID)
	}
}

// refreshPresence says again who is connected here, and forgets nodes that have gone quiet. Only Run may call it.
func (h *Hub) refreshPresence() {
	for roomID := range h.rooms {
		h.announce(roomID)
	}

	now := h.now()
	for roomID, nodes := range h.remote {
		before := h.allWatchers(roomID)
		changed := false
		for node, p := range nodes {
			if now.Sub(p.seen) > presenceMisses*h.presenceRefresh {
				delete(nodes, node)
				changed = true
			}
		}
		if changed {
			h.remoteChanged(roomID, before)
		}
	}
}

// applyRemote takes in who another node has connected to the room. Only Run may call it.
func (h *Hub) applyRemote(roomID string, node string, p presence) {
	if _, ok := h.unsubscribe[roomID]; !ok {
		return
	}

	before := h.allWatchers(roomID)
	if len(p.Users) == 0 && len(p.Watchers) == 0 {
		delete(h.remote[roomID], node)
	} else {
		if h.remote[roomID] == nil {
			h.remote[roomID] = make(map[string]remotePresence)
		}
		h.remote[roomID][node] = remotePresence{presence: p, seen: h.now()}
	}
	h.remoteChanged(roomID, before)
}

// remoteChanged follows up on a change to who other nodes have connected to the room. Only Run may call it.
func (h *Hub) remoteChanged(roomID string, watchersBefore []thunderdome.Watcher) {
	if !slices.Equal(watchersBefore, h.allWatchers(roomID)) {
		h.send(roomID, h.watchersEvent(roomID))
	}
	h.resolvePending(roomID)
}

// remoteHas reports whether another node has the user taking part in the room. Only Run may call it.
func (h *Hub) remoteHas(roomID string, userID string) bool {
	for _, p := range h.remote[roomID] {
		if slices.Contains(p.Users, userID) {
			return true
		}
	}

	return false
}

// localParticipant reports whether the user takes part in the room here through a connection other than except.
// Only Run may call it.
func (h *Hub) localParticipant(roomID string, userID string, except Connection) bool {
	for conn, connectedUserID := range h.rooms[roomID] {
		if _, watching := h.watchers[conn]; !watching && connectedUserID == userID && conn != except {
			return true
		}
	}

	return false
}

// leaving decides whether the user's connection closing means they have left the room. It only has when they have no
// other connection anywhere. When another node still has them, they are left to it, to be told once that goes too.
// Only Run may call it.
func (h *Hub) leaving(roomID string, userID string, conn Connection) bool {
	if h.localParticipant(roomID, userID, conn) {
		return false
	}
	if h.remoteHas(roomID, userID) {
		if h.pending[roomID] == nil {
			h.pending[roomID] = make(map[string]struct{})
		}
		h.pending[roomID][userID] = struct{}{}

		return false
	}
	delete(h.pending[roomID], userID)

	return true
}

// resolvePending retreats the users that were left to other nodes and are now gone from them. Only Run may call it.
func (h *Hub) resolvePending(roomID string) {
	for userID := range h.pending[roomID] {
		if h.remoteHas(roomID, userID) || h.localParticipant(roomID, userID, Connection{}) {
			continue
		}
		delete(h.pending[roomID], userID)
		go h.retreat(roomID, userID)
	}
	h.releaseRoom(roomID)
}

// retreat marks the user as having left the room and tells the room
func (h *Hub) retreat(roomID string, userID string) {
	if h.retreatUser == nil {
		return
	}
	h.Broadcast(Message{Room: roomID, Data: CreateSocketEvent("user_left", h.retreatUser(roomID, userID), userID)})
}

// HasLeft reports whether the user closing their connection means they have left the room, which is when they have
// no other connection to it on any node. Call it before unregistering the connection.
func (h *Hub) HasLeft(sub Subscription) bool {
	response := make(chan bool)
	h.leave <- leaveRequest{roomID: sub.RoomID, userID: sub.UserID, conn: sub.Conn, response: response}

	return <-response
}

// enqueue has the bus publish the envelope without the caller waiting on it. One that doesn't fit is dropped, what
// is published this way is sent again.
func (h *Hub) enqueue(e Envelope) {
	select {
	case h.outbox <- e:
	default:
		if h.logger != nil {
			h.logger.Warn("publish queue full, dropping event", zap.String("room_id", e.Room), zap.String("kind", e.Kind))
		}
	}
}

// publishLoop publishes what Run enqueued, in order
func (h *Hub) publishLoop() {
	for e := range h.outbox {
		h.publish(e)
	}
}

// publish sends the envelope over the bus and logs when it can't
func (h *Hub) publish(e Envelope) {
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()
	if err := h.bus.Publish(ctx, e); err != nil {
		h.counters().publishFailed()
		h.logError("publish error", err, e.Room)
	}
}
