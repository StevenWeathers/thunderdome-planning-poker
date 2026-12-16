package projectlive

import (
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ServeWs handles websocket requests from the peer
func (s *Service) ServeWs() http.HandlerFunc {
	return s.hub.UserHandler("projectId", s.identity(), func(w http.ResponseWriter, r *http.Request, c *wshub.Connection, roomID string, user *thunderdome.User) *wshub.AuthError {
		ctx := r.Context()

		open, edit := s.access(ctx, user, roomID)
		if !open {
			return &wshub.AuthError{Code: 4005, Message: "PROJECT_MEMBERSHIP_REQUIRED"}
		}
		s.people.Store(personKey(roomID, user.ID), person{name: user.Name, mayDrag: edit})

		sub := s.hub.NewSubscriber(c.Ws, user.ID, roomID)

		_ = sub.Conn.Write(websocket.TextMessage, wshub.CreateSocketEvent("init", "", user.ID))

		go sub.WritePump()
		go sub.ReadPump(ctx, s.hub)

		return nil
	})
}
