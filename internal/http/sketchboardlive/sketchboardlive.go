// Package sketchboardlive lets people work on a sketchboard together. Changes are saved through the REST API, which
// decides who may make them, and are then passed on to everyone with the board open. Over the socket go only where
// people are and what they are changing, neither of which is kept.
package sketchboardlive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// EventChanges carries what a save did to the elements
	EventChanges = "changes"
	// EventPresence says where someone is, what they have selected and what they are in the middle of drawing
	EventPresence = "presence"
	EventLaser    = "laser"
	// EventLock says which elements someone is changing, so that no one else does at the same time
	EventLock = "lock"
	// EventComments says the comments are to be read again
	EventComments = "comments"
	// EventGone says the sketchboard was deleted
	EventGone = "gone"

	// messageMaxBytes is the most a client may send at once
	messageMaxBytes = 64 * 1024
	// maxLocks is the most elements one message can lock, more than are changed at once by hand
	maxLocks = 500
	lockKind = "element"
)

// UserDataSvc reads the names of those who connect
type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Access is how a route checks who may look at and draw on a sketchboard, the same checks its REST routes have
type Access struct {
	Read  func(http.HandlerFunc) http.HandlerFunc
	Write func(http.HandlerFunc) http.HandlerFunc
	// Exists reports whether the sketchboard the request names is one of the owner it names
	Exists func(r *http.Request) bool
}

// Service keeps the sockets of people with sketchboards open
type Service struct {
	logger *otelzap.Logger
	users  UserDataSvc
	hub    *wshub.Hub
	locks  *wshub.Claimer

	mu sync.Mutex
	// people is who connected here, by sketchboard and user
	people map[seat]person
}

type seat struct{ board, user string }

type person struct {
	name string
	// draws is false for those who only look
	draws bool
	// member asks the route's checks again whether they may still look
	member func() bool
}

// New returns the service and starts its hub
func New(transport wshub.Transport, logger *otelzap.Logger, users UserDataSvc) *Service {
	s := &Service{logger: logger, users: users, people: make(map[seat]person)}

	config := transport.Room("sketchboardlive")
	config.MaxMessageBytes = messageMaxBytes
	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config,
		Events: map[string]wshub.Handler{EventPresence: s.presence, EventLock: s.lock, EventLaser: s.laser},
		// the hub tells the others that someone left
		RetreatUser: func(string, string) string { return "" },
		Membership: func(_ context.Context, boardID string, userID string) bool {
			who, ok := s.person(boardID, userID)

			return ok && who.member()
		},
	})
	s.locks = s.hub.Claimer(thunderdome.ErrSketchboardElementLocked, nil)

	go s.hub.Run()

	return s
}

func (s *Service) person(boardID string, userID string) (person, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	who, ok := s.people[seat{boardID, userID}]

	return who, ok
}

// allowed runs a request past a route's check and reports whether it got through
func allowed(check func(http.HandlerFunc) http.HandlerFunc, r *http.Request, method string) bool {
	through := false
	probe := r.Clone(context.WithoutCancel(r.Context()))
	probe.Method = method
	check(func(http.ResponseWriter, *http.Request) { through = true })(httptest.NewRecorder(), probe)

	return through
}

// ServeWs handles websocket requests from the peer, letting in those the route's checks do
func (s *Service) ServeWs(access Access) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// as it arrived, to be asked about again
		arrived := r.Clone(context.WithoutCancel(r.Context()))
		access.Read(func(w http.ResponseWriter, r *http.Request) {
			s.hub.WebSocketHandler("sketchboardId", func(_ http.ResponseWriter, _ *http.Request, c *wshub.Connection,
				boardID string) *wshub.AuthError {
				ctx := r.Context()
				userID, _ := ctx.Value(web.ContextKeyUserID).(string)
				// the sketchboard must be the owner's, or membership of one owner would open another's
				if !access.Exists(r) {
					return &wshub.AuthError{Code: 4004, Message: thunderdome.ErrSketchboardNotFound.Error()}
				}
				user, err := s.users.GetUserByID(ctx, userID)
				if err != nil {
					return &wshub.AuthError{Code: 4005, Message: "INVALID_USER"}
				}

				s.mu.Lock()
				s.people[seat{boardID, userID}] = person{
					name:   user.Name,
					draws:  allowed(access.Write, arrived, http.MethodPatch),
					member: func() bool { return allowed(access.Read, arrived, http.MethodGet) },
				}
				s.mu.Unlock()

				sub := s.hub.NewSubscriber(c.Ws, userID, boardID)

				_ = sub.Conn.Write(websocket.TextMessage, wshub.CreateSocketEvent("init", "", userID))

				go sub.WritePump()
				go sub.ReadPump(ctx, s.hub)

				return nil
			})(w, r)
		})(w, r)
	}
}

func encode(eventType string, value any, userID string) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	return wshub.CreateSocketEvent(eventType, string(encoded), userID), nil
}

// presence passes on where someone is, under their own name
func (s *Service) presence(_ context.Context, boardID string, userID string, value string) (any, []byte, error, bool) {
	input := make(map[string]any)
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrSketchboardInvalid, false
	}
	who, ok := s.person(boardID, userID)
	if !ok {
		return nil, nil, thunderdome.ErrSketchboardInvalid, false
	}
	input["name"] = who.name
	// only those who draw have something being drawn
	if !who.draws {
		delete(input, "draft")
		delete(input, "stroke")
	}
	msg, err := encode(EventPresence, input, userID)

	return nil, msg, err, false
}

// laser passes on the trail of a laser pointer, which those who only look may use to point too
func (s *Service) laser(_ context.Context, boardID string, userID string, value string) (any, []byte, error, bool) {
	input := make(map[string]any)
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrSketchboardInvalid, false
	}
	msg, err := encode(EventLaser, input, userID)

	return nil, msg, err, false
}

// lock takes and frees elements for someone changing them, and tells everyone which they got
func (s *Service) lock(_ context.Context, boardID string, userID string, value string) (any, []byte, error, bool) {
	var input struct {
		ClientID string   `json:"clientId"`
		Claim    []string `json:"claim"`
		Release  []string `json:"release"`
	}
	if err := json.Unmarshal([]byte(value), &input); err != nil ||
		len(input.Claim) > maxLocks || len(input.Release) > maxLocks || len(input.ClientID) > 32 {
		return nil, nil, thunderdome.ErrSketchboardInvalid, false
	}
	who, ok := s.person(boardID, userID)
	if !ok || !who.draws {
		return nil, nil, thunderdome.ErrSketchboardInvalid, false
	}

	granted, denied, released := []string{}, []string{}, []string{}
	for _, id := range input.Release {
		if thunderdome.ValidSketchID(id) && s.locks.Release(boardID, lockKind, id, userID) {
			released = append(released, id)
		}
	}
	for _, id := range input.Claim {
		if !thunderdome.ValidSketchID(id) {
			continue
		}
		if s.locks.Claim(boardID, lockKind, id, userID) == nil {
			granted = append(granted, id)
		} else {
			denied = append(denied, id)
		}
	}
	msg, err := encode(EventLock, map[string]any{
		"clientId": input.ClientID, "name": who.name, "granted": granted, "denied": denied, "released": released,
	}, userID)

	return nil, msg, err, false
}

// Held are those of the elements that someone other than the user is changing
func (s *Service) Held(boardID string, userID string, ids []string) []string {
	held := []string{}
	for _, id := range ids {
		if s.locks.Check(boardID, lockKind, id, userID) != nil {
			held = append(held, id)
		}
	}

	return held
}

func (s *Service) broadcast(boardID string, eventType string, value any) {
	msg, err := encode(eventType, value, "")
	if err != nil {
		s.logger.Error("encode sketchboard event error: " + err.Error())
		return
	}
	s.hub.Broadcast(wshub.Message{Room: boardID, Data: msg})
}

// Changed tells those with the sketchboard open what was saved
func (s *Service) Changed(boardID string, revision int, change thunderdome.SketchboardChange) {
	s.broadcast(boardID, EventChanges, map[string]any{
		"revision": revision, "clientId": change.ClientID, "upsert": change.Upsert, "remove": change.Remove,
	})
}

// Recolored tells those with the sketchboard open the color its canvas now has
func (s *Service) Recolored(boardID string, revision int, background string, clientID string) {
	s.broadcast(boardID, EventChanges, map[string]any{
		"revision": revision, "clientId": clientID, "background": background,
	})
}

// Commented tells those with the sketchboard open to read its comments again
func (s *Service) Commented(boardID string) {
	s.broadcast(boardID, EventComments, struct{}{})
}

// Deleted tells those with the sketchboard open that it is gone
func (s *Service) Deleted(boardID string) {
	s.broadcast(boardID, EventGone, struct{}{})
}

// Hub is the room hub, which closes the connections of users who may no longer be there
func (s *Service) Hub() *wshub.Hub {
	return s.hub
}
