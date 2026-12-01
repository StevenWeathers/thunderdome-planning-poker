package wshub

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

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

// watchersEvent lists who is watching the room, once each however many tabs they have open. Only Run may call it.
func (h *Hub) watchersEvent(roomID string) []byte {
	watchers := make([]thunderdome.Watcher, 0)
	for conn := range h.rooms[roomID] {
		if watcher, ok := h.watchers[conn]; ok {
			watchers = append(watchers, watcher)
		}
	}
	slices.SortFunc(watchers, func(a, b thunderdome.Watcher) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	watchers = slices.CompactFunc(watchers, func(a, b thunderdome.Watcher) bool { return a.ID == b.ID })

	list, err := json.Marshal(watchers)
	if err != nil {
		h.logger.Error("marshal watchers error", zap.Error(err), zap.String("room_id", roomID))
		return nil
	}

	return CreateSocketEvent("watchers_updated", string(list), "")
}
