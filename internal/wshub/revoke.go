package wshub

import (
	"context"
	"encoding/json"
	"time"
)

// revokeTimeout is how long the membership check of a revocation from another node may take
const revokeTimeout = 30 * time.Second

const (
	scopeUser    = "user"
	scopeAll     = "all"
	scopeMembers = "members"
	scopeRoom    = "room"
)

// revocation says whose connections to close
type revocation struct {
	Scope  string `json:"scope"`
	UserID string `json:"userId,omitempty"`
	RoomID string `json:"roomId,omitempty"`
}

// RevokeUser closes the user's connections on every node, used once the user may no longer sign in.
func (h *Hub) RevokeUser(userID string) {
	r := revocation{Scope: scopeUser, UserID: userID}
	h.applyRevocation(context.Background(), r)
	h.publishRevocation(r)
}

// RevokeRoom closes every connection to a room on every node, used once what it was for is no longer where it was.
func (h *Hub) RevokeRoom(roomID string) {
	r := revocation{Scope: scopeRoom, RoomID: roomID}
	h.applyRevocation(context.Background(), r)
	h.publishRevocation(r)
}

// RevokeAll closes every connection on every node.
func (h *Hub) RevokeAll() {
	r := revocation{Scope: scopeAll}
	h.applyRevocation(context.Background(), r)
	h.publishRevocation(r)
}

// RevokeNonMembers closes the connections of those the membership check no longer allows, on every node.
func (h *Hub) RevokeNonMembers(ctx context.Context) {
	r := revocation{Scope: scopeMembers}
	h.applyRevocation(ctx, r)
	h.publishRevocation(r)
}

// applyRevocation closes the matching connections on this node
func (h *Hub) applyRevocation(ctx context.Context, r revocation) {
	switch r.Scope {
	case scopeUser:
		h.DisconnectWhere(func(_ string, userID string) bool { return userID == r.UserID })
	case scopeRoom:
		h.DisconnectWhere(func(roomID string, _ string) bool { return roomID == r.RoomID })
	case scopeAll:
		h.DisconnectWhere(func(string, string) bool { return true })
	case scopeMembers:
		if h.membershipCheck != nil {
			h.DisconnectWhere(func(roomID string, userID string) bool { return !h.membershipCheck(ctx, roomID, userID) })
		}
	}
}

func (h *Hub) publishRevocation(r revocation) {
	data, err := json.Marshal(r)
	if err != nil {
		h.logError("marshal revocation error", err, "")
		return
	}
	h.publish(Envelope{Kind: KindRevoke, Namespace: h.config.Namespace, Room: ControlRoom, Origin: h.nodeID, Data: data})
}

// subscribeControl follows the revocations of other nodes. Only Run may call it.
func (h *Hub) subscribeControl() {
	_, err := h.bus.Subscribe(h.config.Namespace, ControlRoom, func(e Envelope) {
		if e.Origin == h.nodeID || e.Kind != KindRevoke {
			return
		}
		var r revocation
		if err := json.Unmarshal(e.Data, &r); err != nil {
			h.logError("revocation error", err, "")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), revokeTimeout)
		defer cancel()
		h.applyRevocation(ctx, r)
	})
	if err != nil {
		h.logError("subscribe control error", err, "")
	}
}
