// Package diagramlive lets people work on a diagram together. A change is saved and then passed on to everyone who has
// the diagram open, with the revision it left the diagram at, so that each applies them in the same order. Where people
// are pointing is passed on and never kept.
package diagramlive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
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

// AuthDataSvc reads who a session belongs to
type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

// UserDataSvc reads guest users
type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// ProjectDataSvc tells who may open and change a project
type ProjectDataSvc interface {
	IsUserProjectMember(ctx context.Context, userID string, projectID string) (bool, string, error)
	IsProjectArchived(ctx context.Context, projectID string) (bool, error)
}

// DiagramDataSvc reads and changes diagrams
type DiagramDataSvc interface {
	GetDiagram(ctx context.Context, projectID string, diagramID string) (*thunderdome.Diagram, error)
	ApplyDiagramOps(ctx context.Context, projectID string, diagramID string, userID string,
		ops []thunderdome.DiagramOp) (int, error)
}

// Service keeps the sockets of people with diagrams open
type Service struct {
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	userService           UserDataSvc
	authService           AuthDataSvc
	projectService        ProjectDataSvc
	diagramService        DiagramDataSvc
	hub                   *wshub.Hub
	// projects is the project of each diagram opened here, by diagram ID
	projects sync.Map
	// people is who connected, by user ID
	people sync.Map
}

type person struct {
	name     string
	appAdmin bool
}

// New returns the service and starts its hub
func New(
	config Config,
	logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	userService UserDataSvc, authService AuthDataSvc, projectService ProjectDataSvc, diagramService DiagramDataSvc,
) *Service {
	s := &Service{
		logger:                logger,
		validateSessionCookie: validateSessionCookie,
		validateUserCookie:    validateUserCookie,
		userService:           userService,
		authService:           authService,
		projectService:        projectService,
		diagramService:        diagramService,
	}

	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config.Room("diagramlive").ReportingEventErrors(),
		Events: map[string]wshub.Handler{EventOps: s.Ops, EventPresence: s.Presence, EventLaser: s.Laser},
		// the hub tells the others that someone left
		RetreatUser: func(string, string) string { return "" },
		Membership: func(ctx context.Context, diagramID string, userID string) bool {
			projectID, ok := s.projects.Load(diagramID)
			if !ok {
				return false
			}
			member, _, err := s.projectService.IsUserProjectMember(ctx, userID, projectID.(string))

			return err == nil && member
		},
	})

	go s.hub.Run()

	return s
}

// access reports whether the user may open the project, and whether they may change what is in it. Viewers only watch.
func (s *Service) access(ctx context.Context, userID string, appAdmin bool, projectID string) (open bool, edit bool) {
	userType := thunderdome.RegisteredUserType
	if appAdmin {
		userType = thunderdome.AdminUserType
	}
	standing, err := access.ProjectStandingOf(ctx, s.projectService, userID, userType, projectID)
	if err != nil {
		return false, false
	}

	return standing.Open, standing.Edit
}

// Ops saves changes someone made and passes them on. Who may make them is checked each time, as a role can change and a
// project be archived while the diagram is open.
func (s *Service) Ops(ctx context.Context, diagramID string, userID string, value string) (any, []byte, error, bool) {
	var input struct {
		ClientID string                  `json:"clientId"`
		Seq      int                     `json:"seq"`
		Ops      []thunderdome.DiagramOp `json:"ops"`
	}
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	known, ok := s.projects.Load(diagramID)
	who, found := s.people.Load(userID)
	if !ok || !found {
		return nil, nil, errNotAllowed, false
	}
	projectID := known.(string)
	if _, edit := s.access(ctx, userID, who.(person).appAdmin, projectID); !edit {
		return nil, nil, errNotAllowed, false
	}
	if archived, err := s.projectService.IsProjectArchived(ctx, projectID); err != nil || archived {
		return nil, nil, errNotAllowed, false
	}

	revision, err := s.diagramService.ApplyDiagramOps(ctx, projectID, diagramID, userID, input.Ops)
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
func (s *Service) Presence(_ context.Context, _ string, userID string, value string) (any, []byte, error, bool) {
	if len(value) > presenceMaxBytes {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	input := make(map[string]any)
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return nil, nil, thunderdome.ErrDiagramInvalid, false
	}
	who, ok := s.people.Load(userID)
	if !ok {
		return nil, nil, errNotAllowed, false
	}
	input["name"] = who.(person).name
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
	s.projects.Delete(diagramID)
	s.hub.RevokeRoom(diagramID)
}

// ServeWs handles websocket requests from the peer
func (s *Service) ServeWs() http.HandlerFunc {
	identity := wshub.Identity{
		SessionCookie: s.validateSessionCookie, UserCookie: s.validateUserCookie,
		Sessions: s.authService, Guests: s.userService,
	}

	return s.hub.UserHandler("diagramId", identity, func(w http.ResponseWriter, r *http.Request, c *wshub.Connection,
		diagramID string, user *thunderdome.User) *wshub.AuthError {
		ctx := r.Context()
		projectID := r.PathValue("projectId")
		appAdmin := user.Type == thunderdome.AdminUserType

		if open, _ := s.access(ctx, user.ID, appAdmin, projectID); !open {
			return &wshub.AuthError{Code: 4005, Message: "PROJECT_MEMBERSHIP_REQUIRED"}
		}
		// the diagram must be the project's, or membership of one project would open another's
		if _, err := s.diagramService.GetDiagram(ctx, projectID, diagramID); err != nil {
			return &wshub.AuthError{Code: 4004, Message: thunderdome.ErrDiagramNotFound.Error()}
		}
		s.projects.Store(diagramID, projectID)
		s.people.Store(user.ID, person{name: user.Name, appAdmin: appAdmin})

		sub := s.hub.NewSubscriber(c.Ws, user.ID, diagramID)

		_ = sub.Conn.Write(websocket.TextMessage, wshub.CreateSocketEvent("init", "", user.ID))

		go sub.WritePump()
		go sub.ReadPump(ctx, s.hub)

		return nil
	})
}

// Hub is the room hub, which closes the connections of users who may no longer be there
func (s *Service) Hub() *wshub.Hub {
	return s.hub
}
