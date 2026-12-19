package wshub

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Game is what a game with rooms people join, and may need a join code to, says about its rooms. The room is whatever
// the game reads when someone connects, handed on to tell them of it.
type Game[R any] struct {
	// Name is the game's name in the logs and, with _id, the field of the room's ID
	Name string
	// NotFound is what a connection to a room that doesn't exist is closed with, code 4004
	NotFound string
	// DuplicateError is the error ActiveStatus gives for a user who is already connected, closed with code 4003
	DuplicateError string
	// JoinCodeEvent is the type of the event a client sends the join code in
	JoinCodeEvent string
	// Open reads the room for the user, and gives its join code, empty when it has none. An error means it isn't found.
	Open func(roomID string, user *thunderdome.User) (room R, joinCode string, err error)
	// ActiveStatus returns sql.ErrNoRows for a user who has not joined the room before, the duplicate error for one
	// connected already, and nil for one who may carry on
	ActiveStatus func(roomID string, userID string) error
	// Enter adds a user who is not just watching, and gives the value of the init event they are told and of the
	// user_joined event the room is told. The second is empty for someone watching.
	Enter func(ctx context.Context, room R, roomID string, user *thunderdome.User, watching bool) (init string, joined string)
}

// JoinHandler serves the websocket of a game's rooms: it knows who is connecting, finds the room, refuses a user who is
// already connected, asks for the join code of a room that has one, and then tells them the room and the others they
// joined. The close codes are 4001 unauthorized, 4003 duplicate session, 4004 not found and 4005 internal error.
func JoinHandler[R any](h *Hub, roomIDVar string, identity Identity, game Game[R]) http.HandlerFunc {
	idField := game.Name + "_id"

	return h.UserHandler(roomIDVar, identity, func(
		_ http.ResponseWriter, r *http.Request, c *Connection, roomID string, user *thunderdome.User,
	) *AuthError {
		ctx := r.Context()

		room, joinCode, err := game.Open(roomID, user)
		if err != nil {
			return &AuthError{Code: 4004, Message: game.NotFound}
		}

		// those disabled where the room belongs aren't asked for its join code, nor let in if they had joined before
		// viewers carry on, to watch
		if err := h.ConfirmParticipant(ctx, roomID, user.ID); errors.Is(err, thunderdome.ErrMemberDisabled) {
			return &AuthError{Code: 4004, Message: game.NotFound}
		} else if err != nil && !errors.Is(err, thunderdome.ErrViewerReadOnly) {
			return &AuthError{Code: 4005, Message: "internal error"}
		}

		userErr := game.ActiveStatus(roomID, user.ID)
		allowed := userErr == nil || (errors.Is(userErr, sql.ErrNoRows) && joinCode == "")
		if userErr != nil && !errors.Is(userErr, sql.ErrNoRows) {
			if userErr.Error() == game.DuplicateError {
				return &AuthError{Code: 4003, Message: "duplicate session"}
			}
			h.logger.Ctx(ctx).Error("error finding user", zap.Error(userErr),
				zap.String(idField, roomID), zap.String("session_user_id", user.ID))

			return &AuthError{Code: 4005, Message: "internal error"}
		} else if joinCode != "" && userErr != nil {
			allowed = askJoinCode(ctx, h, c, game, idField, roomID, user.ID, joinCode)
		}
		if !allowed {
			c.Close()
			return nil
		}

		watching, watchErr := h.IsWatching(ctx, roomID, user.ID)
		if watchErr != nil {
			return &AuthError{Code: 4005, Message: "internal error"}
		}
		var sub Subscription
		if watching {
			sub = h.NewWatcher(c.Ws, user, roomID)
		} else {
			sub = h.NewSubscriber(c.Ws, user.ID, roomID)
		}

		initValue, joinedValue := game.Enter(ctx, room, roomID, user, watching)
		_ = sub.Conn.Write(websocket.TextMessage, CreateSocketEvent("init", initValue, user.ID))
		if watching {
			_ = sub.Conn.Write(websocket.TextMessage, CreateSocketEvent("view_only", "", user.ID))
		} else {
			h.Broadcast(Message{Data: CreateSocketEvent("user_joined", joinedValue, user.ID), Room: roomID})
		}

		go sub.WritePump()
		go sub.ReadPump(ctx, h)

		return nil
	})
}

// askJoinCode asks the connection for the room's join code until it gives it, and reports whether it did before the
// connection ended
func askJoinCode[R any](ctx context.Context, h *Hub, c *Connection, game Game[R], idField string, roomID string,
	userID string, joinCode string,
) bool {
	// ReadPump isn't reading yet, so the wait for the code needs its own limits
	c.Ws.SetReadLimit(h.messageLimit())
	stop := c.keepAlive()
	defer stop()

	_ = c.Write(websocket.TextMessage, CreateSocketEvent("join_code_required", "", userID))

	for {
		_, msg, err := c.Ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure) {
				h.logger.Ctx(ctx).Error("unexpected close error", zap.Error(err),
					zap.String(idField, roomID), zap.String("session_user_id", userID))
			}

			return false
		}

		keyVal := make(map[string]string)
		if err = json.Unmarshal(msg, &keyVal); err != nil {
			h.logger.Error("unexpected message error", zap.Error(err),
				zap.String(idField, roomID), zap.String("session_user_id", userID))
		}

		if keyVal["type"] == game.JoinCodeEvent && keyVal["value"] == joinCode {
			return true
		} else if keyVal["type"] == game.JoinCodeEvent {
			_ = c.Write(websocket.TextMessage, CreateSocketEvent("join_code_incorrect", "", userID))
		}
	}
}
