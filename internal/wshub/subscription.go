package wshub

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Subscription represents a subscription to a room.
type Subscription struct {
	Conn   Connection
	RoomID string
	UserID string
	// Watcher is set for viewers, who never joined the room's participants so don't leave them either
	Watcher *thunderdome.Watcher
}

// WritePump pumps messages from the Hub to the websocket connection.
func (s *Subscription) WritePump() {
	ticker := time.NewTicker(s.Conn.PingPeriod)
	defer func() {
		ticker.Stop()
		_ = s.Conn.Ws.Close()
	}()
	for {
		select {
		case message, ok := <-s.Conn.send:
			if !ok {
				_ = s.Conn.Write(websocket.CloseMessage, []byte{})
				return
			}
			if err := s.Conn.Write(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			if err := s.Conn.Write(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ReadPump pumps messages from the websocket connection to the Hub.
func (s *Subscription) ReadPump(
	ctx context.Context,
	hub *Hub,
) {
	ctx = context.WithoutCancel(ctx)
	forceClosed := false
	defer func() {
		var UpdatedUsers string
		// a user with another tab open, here or on another node, hasn't left. Checked while this connection is still
		// registered, so the room is still followed on the bus.
		retreat := hub.retreatUser != nil && s.Watcher == nil && hub.HasLeft(*s)
		if retreat {
			UpdatedUsers = hub.retreatUser(s.RoomID, s.UserID)
		}

		if forceClosed {
			cm := websocket.FormatCloseMessage(4002, "abandoned")
			if err := s.Conn.Ws.WriteControl(websocket.CloseMessage, cm, time.Now().Add(s.Conn.WriteWait)); err != nil {
				hub.logger.Ctx(ctx).Error("abandon error", zap.Error(err),
					zap.String("room_id", s.RoomID), zap.String("session_user_id", s.UserID))
			}
		}
		_ = s.Conn.Ws.Close() // close connection, don't care about error in attempting to close unclosed connection

		hub.Unregister(*s)

		if retreat {
			userLeaveEvent := CreateSocketEvent("user_left", UpdatedUsers, s.UserID)
			// other nodes may still have the room when this one no longer does
			hub.Broadcast(Message{Data: userLeaveEvent, Room: s.RoomID})
		}
	}()

	s.Conn.Ws.SetReadLimit(hub.messageLimit())
	_ = s.Conn.Ws.SetReadDeadline(time.Now().Add(s.Conn.PongWait))
	s.Conn.Ws.SetPongHandler(func(string) error {
		_ = s.Conn.Ws.SetReadDeadline(time.Now().Add(s.Conn.PongWait))
		return nil
	})

	// Read messages from the websocket connection.
	for {
		var badEvent bool
		var eventErr error
		_, msg, err := s.Conn.Ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(
				err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure,
			) {
				hub.logger.Ctx(ctx).Error("unexpected close error", zap.Error(err),
					zap.String("room_id", s.RoomID), zap.String("session_user_id", s.UserID))
			}
			break
		}

		keyVal := make(map[string]string)
		err = json.Unmarshal(msg, &keyVal)
		if err != nil {
			badEvent = true
			hub.logger.Error("unexpected room event json error", zap.Error(err),
				zap.String("room_id", s.RoomID), zap.String("session_user_id", s.UserID))
		}

		eventType := keyVal["type"]
		eventValue := keyVal["value"]

		// confirm leader for any operation that requires it (if the room requires)
		if hub.confirmFacilitator != nil {
			if _, ok := hub.facilitatorOnlyOperations[eventType]; ok && !badEvent {
				err := hub.confirmFacilitator(s.RoomID, s.UserID)
				if err != nil {
					badEvent = true
				}
			}
		}

		// find event handler and execute otherwise invalid event
		handler, known := hub.eventHandlers[eventType]
		known = known && !hub.config.IgnoreClientEvents
		if !known {
			// never relay client frames verbatim, other clients trust them as server events
			badEvent = true
		}
		// viewers can only watch, their events are dropped
		if known && !badEvent && hub.ConfirmParticipant(ctx, s.RoomID, s.UserID) != nil {
			badEvent = true
		}
		if known && !badEvent && hub.eventGuard != nil && hub.eventGuard(ctx, s.RoomID, s.UserID, eventType) != nil {
			badEvent = true
		}
		if known && !badEvent {
			_, msg, eventErr, forceClosed = handler(ctx, s.RoomID, s.UserID, eventValue)
			if eventErr != nil {
				badEvent = true

				// don't log forceClosed events e.g. Abandon
				if !forceClosed {
					hub.logger.Ctx(ctx).Error("close error", zap.Error(eventErr),
						zap.String("room_id", s.RoomID), zap.String("session_user_id", s.UserID),
						zap.String("room_event_type", eventType))
					if hub.config.ReportEventErrors {
						hub.sendEventError(s, eventType, eventErr)
					}
				}
			}
		}

		// a handler with nothing to tell anyone returns no message
		if !badEvent && len(msg) > 0 {
			hub.Broadcast(Message{Data: msg, Room: s.RoomID})
		}

		if forceClosed {
			break
		}
	}
}

// messageLimit is the largest message a client of the hub may send
func (h *Hub) messageLimit() int64 {
	if h.config.MaxMessageBytes > 0 {
		return h.config.MaxMessageBytes
	}

	return maxMessageSize
}
