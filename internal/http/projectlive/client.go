package projectlive

import (
	"context"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var unauthorized = wshub.AuthError{Code: 4001, Message: "unauthorized"}

// ServeWs handles websocket requests from the peer
func (s *Service) ServeWs() http.HandlerFunc {
	return s.hub.WebSocketHandler("projectId", func(w http.ResponseWriter, r *http.Request, c *wshub.Connection, roomID string) *wshub.AuthError {
		ctx := r.Context()
		var user *thunderdome.User

		sessionID, cookieErr := s.validateSessionCookie(w, r)
		if cookieErr != nil && cookieErr.Error() != "COOKIE_NOT_FOUND" {
			return &unauthorized
		}

		if sessionID != "" {
			var err error
			if user, err = s.authService.GetSessionUserByID(ctx, sessionID); err != nil {
				return &unauthorized
			}
		} else {
			userID, err := s.validateUserCookie(w, r)
			if err != nil {
				return &unauthorized
			}
			if user, err = s.userService.GetGuestUserByID(ctx, userID); err != nil {
				return &unauthorized
			}
		}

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

// DisconnectUser closes the user's open connections, used once the user may no longer sign in
func (s *Service) DisconnectUser(userID string) {
	s.hub.DisconnectWhere(func(_ string, connectedUserID string) bool {
		return connectedUserID == userID
	})
}

// DisconnectNonMembers closes connections of users who can no longer open the project they are connected to
func (s *Service) DisconnectNonMembers(ctx context.Context) {
	s.hub.DisconnectWhere(func(projectID string, userID string) bool {
		member, _, err := s.projectService.IsUserProjectMember(ctx, userID, projectID)
		return err != nil || !member
	})
}
