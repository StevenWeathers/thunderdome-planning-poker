// Package diagramlive lets people work on a diagram together. A change is saved and then passed on to everyone who has
// the diagram open, with the revision it left the diagram at, so that each applies them in the same order. Where people
// are pointing is passed on and never kept.
package diagramlive

import (
	"context"
	"encoding/json"
	"errors"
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
	// EventOps carries changes to the diagram
	EventOps = "ops"
	// EventPresence says where someone is pointing and what they have selected
	EventPresence = "presence"
	// EventLaser carries the trail of someone's laser pointer
	EventLaser = "laser"
	// EventReload says the diagram was changed some other way and is to be read again
	EventReload = "reload"
	// EventComments says the diagram's comments changed and are to be read again
	EventComments = "comments"
	// presenceMaxBytes is the most one person's pointing and selection can be
	presenceMaxBytes = 32 * 1024
)

var errNotAllowed = errors.New("DIAGRAM_EDIT_REFUSED")

// Config holds the websocket settings
type Config struct {
	wshub.Transport
}

// UserDataSvc reads who is connecting
type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// DiagramDataSvc changes diagrams
type DiagramDataSvc interface {
	ApplyDiagramOps(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
		ops []thunderdome.DiagramOp) (int, error)
}

// Access is who the route lets look at a diagram and draw on it
type Access struct {
	Read  func(http.HandlerFunc) http.HandlerFunc
	Write func(http.HandlerFunc) http.HandlerFunc
	// Exists reports whether the diagram the request names is one of the owner it names
	Exists func(r *http.Request) bool
}

// Service keeps the sockets of people with diagrams open
type Service struct {
	logger   *otelzap.Logger
	users    UserDataSvc
	diagrams DiagramDataSvc
	hub      *wshub.Hub

	mu sync.Mutex
	// people is who connected here, by diagram and user
	people map[seat]person
}

type seat struct{ diagram, user string }

type person struct {
	name  string
	scope thunderdome.DiagramScope
	// member and draws ask the route's checks again whether they may still look, and draw
	member func() bool
	draws  func() bool
}

// New returns the service and starts its hub
func New(config Config, logger *otelzap.Logger, users UserDataSvc, diagrams DiagramDataSvc) *Service {
	s := &Service{logger: logger, users: users, diagrams: diagrams, people: make(map[seat]person)}

	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config.Room("diagramlive").ReportingEventErrors(),
		Events: map[string]wshub.Handler{EventOps: s.Ops, EventPresence: s.Presence, EventLaser: s.Laser},
		// the hub tells the others that someone left
		RetreatUser: func(string, string) string { return "" },
		Membership: func(_ context.Context, diagramID string, userID string) bool {
			who, ok := s.person(diagramID, userID)

			return ok && who.member()
		},
	})

	go s.hub.Run()

	return s
}

func (s *Service) person(diagramID string, userID string) (person, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	who, ok := s.people[seat{diagramID, userID}]

	return who, ok
}

// check runs a request past a route's check. It gives the request as the check passed it on, or nil and the status
// it was refused with.
func check(guard func(http.HandlerFunc) http.HandlerFunc, r *http.Request, method string) (*http.Request, int) {
	var through *http.Request
	probe := r.Clone(context.WithoutCancel(r.Context()))
	probe.Method = method
	refusal := httptest.NewRecorder()
	guard(func(_ http.ResponseWriter, passed *http.Request) { through = passed })(refusal, probe)

	return through, refusal.Code
}

// ownerOf is the owner the path names, the narrowest of those in it
func ownerOf(r *http.Request) thunderdome.DiagramScope {
	switch {
	case r.PathValue("projectId") != "":
		return thunderdome.DiagramScope{ProjectID: r.PathValue("projectId")}
	case r.PathValue("teamId") != "":
		return thunderdome.DiagramScope{TeamID: r.PathValue("teamId")}
	case r.PathValue("departmentId") != "":
		return thunderdome.DiagramScope{DepartmentID: r.PathValue("departmentId")}
	default:
		return thunderdome.DiagramScope{OrganizationID: r.PathValue("orgId")}
	}
}

// Ops saves changes someone made and passes them on
func (s *Service) Ops(ctx context.Context, diagramID string, userID string, value string) (any, []byte, error, bool) {
	var input struct {
		ClientID string                  `json:"clientId"`
		Seq      int                     `json:"seq"`
		Ops      []thunderdome.DiagramOp `json:"ops"`
	}
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	// who may draw is asked each time, as a role can change and a project be archived while the diagram is open
	who, ok := s.person(diagramID, userID)
	if !ok || !who.draws() {
		return nil, nil, errNotAllowed, false
	}

	revision, err := s.diagrams.ApplyDiagramOps(ctx, who.scope, diagramID, userID, input.Ops)
	if err != nil {
		return nil, nil, err, false
	}
	encoded, err := json.Marshal(map[string]any{
		"revision": revision, "clientId": input.ClientID, "seq": input.Seq, "ops": input.Ops,
	})
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent(EventOps, string(encoded), userID), nil, false
}

// Presence passes on where someone is pointing and what they have selected, under their own name
func (s *Service) Presence(_ context.Context, diagramID string, userID string, value string) (any, []byte, error, bool) {
	if len(value) > presenceMaxBytes {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	input := make(map[string]any)
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	who, ok := s.person(diagramID, userID)
	if !ok {
		return nil, nil, errNotAllowed, false
	}
	input["name"] = who.name
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent(EventPresence, string(encoded), userID), nil, false
}

// Laser passes on the trail of a laser pointer, which those who only look may use to point too. None of it is kept.
func (s *Service) Laser(_ context.Context, _ string, userID string, value string) (any, []byte, error, bool) {
	if len(value) > presenceMaxBytes {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	input := make(map[string]any)
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, wshub.CreateSocketEvent(EventLaser, string(encoded), userID), nil, false
}

// Reload tells those with the diagram open to read it again, or that it is gone
func (s *Service) Reload(diagramID string) {
	s.hub.Broadcast(wshub.Message{Room: diagramID, Data: wshub.CreateSocketEvent(EventReload, "", "")})
}

// Commented tells those with the diagram open to read its comments again
func (s *Service) Commented(diagramID string) {
	s.hub.Broadcast(wshub.Message{Room: diagramID, Data: wshub.CreateSocketEvent(EventComments, "", "")})
}

// Close ends the connections of those with the diagram open, on every node. They connect again, and are let in only to
// where the diagram now is.
func (s *Service) Close(diagramID string) {
	s.hub.RevokeRoom(diagramID)
}

// ServeWs handles websocket requests from the peer, letting in those the route's checks do
func (s *Service) ServeWs(access Access) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// as it arrived, to be asked about again
		arrived := r.Clone(context.WithoutCancel(r.Context()))
		s.hub.WebSocketHandler("diagramId", func(_ http.ResponseWriter, _ *http.Request, c *wshub.Connection,
			diagramID string) *wshub.AuthError {
			// asked after the upgrade, so that the browser is told why it was refused
			passed, status := check(access.Read, arrived, http.MethodGet)
			if passed == nil {
				if status == http.StatusUnauthorized {
					return &wshub.AuthError{Code: 4001, Message: "unauthorized"}
				}

				return &wshub.AuthError{Code: 4005, Message: "PROJECT_MEMBERSHIP_REQUIRED"}
			}
			// the diagram must be the owner's, or membership of one owner would open another's
			if !access.Exists(passed) {
				return &wshub.AuthError{Code: 4004, Message: thunderdome.ErrDiagramNotFound.Error()}
			}
			ctx := r.Context()
			userID, _ := passed.Context().Value(web.ContextKeyUserID).(string)
			user, err := s.users.GetUserByID(ctx, userID)
			if err != nil {
				return &wshub.AuthError{Code: 4005, Message: "INVALID_USER"}
			}

			s.mu.Lock()
			s.people[seat{diagramID, userID}] = person{
				name:  user.Name,
				scope: ownerOf(arrived),
				member: func() bool {
					through, _ := check(access.Read, arrived, http.MethodGet)

					return through != nil
				},
				draws: func() bool {
					through, _ := check(access.Write, arrived, http.MethodPost)

					return through != nil
				},
			}
			s.mu.Unlock()

			sub := s.hub.NewSubscriber(c.Ws, userID, diagramID)

			_ = sub.Conn.Write(websocket.TextMessage, wshub.CreateSocketEvent("init", "", userID))

			go sub.WritePump()
			go sub.ReadPump(ctx, s.hub)

			return nil
		})(w, r)
	}
}

// Hub is the room hub, which closes the connections of users who may no longer be there
func (s *Service) Hub() *wshub.Hub {
	return s.hub
}
