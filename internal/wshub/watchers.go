package wshub

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/gorilla/websocket"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// NewWatcher subscribes a viewer to the room. They are announced to the room by name, apart from its participants,
// and don't leave the participants when they go as they never joined them.
func (h *Hub) NewWatcher(ws *websocket.Conn, user *thunderdome.User, roomID string) Subscription {
	sub := Subscription{
		Conn:   h.NewConnection(ws),
		RoomID: roomID,
		UserID: user.ID,
		Watcher: &thunderdome.Watcher{
			ID:           user.ID,
			Name:         user.Name,
			Avatar:       user.Avatar,
			GravatarHash: user.GravatarHash,
			PictureURL:   user.Picture,
		},
	}

	h.Register(sub)

	return sub
}

// uniqueWatchers lists each viewer once however many tabs they have open, by name
func uniqueWatchers(watchers []thunderdome.Watcher) []thunderdome.Watcher {
	slices.SortFunc(watchers, func(a, b thunderdome.Watcher) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})

	return slices.CompactFunc(watchers, func(a, b thunderdome.Watcher) bool { return a.ID == b.ID })
}

// allWatchers lists who is watching the room on every node. Only Run may call it.
func (h *Hub) allWatchers(roomID string) []thunderdome.Watcher {
	watchers := h.localPresence(roomID).Watchers
	for _, p := range h.remote[roomID] {
		watchers = append(watchers, p.Watchers...)
	}

	return uniqueWatchers(watchers)
}

// hasWatchers reports whether anyone is watching the room. Only Run may call it.
func (h *Hub) hasWatchers(roomID string) bool {
	for conn := range h.rooms[roomID] {
		if _, ok := h.watchers[conn]; ok {
			return true
		}
	}
	for _, p := range h.remote[roomID] {
		if len(p.Watchers) > 0 {
			return true
		}
	}

	return false
}

// watchersEvent lists who is watching the room, once each however many tabs they have open or nodes they are on. Only
// Run may call it.
func (h *Hub) watchersEvent(roomID string) []byte {
	list, err := json.Marshal(h.allWatchers(roomID))
	if err != nil {
		h.logError("marshal watchers error", err, roomID)
		return nil
	}

	return CreateSocketEvent("watchers_updated", string(list), "")
}
