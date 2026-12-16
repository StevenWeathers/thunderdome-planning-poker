// Package projectlive tells the people looking at a project when its work items change, so that their pages read them
// again. Events carry no content, only what changed, and the people told read it through the API as they always do.
package projectlive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// EventChanged says something in the project changed
const EventChanged = "changed"

// EventDragging says someone picked up a work item to move it, or let go of it
const EventDragging = "item_dragging"

// Config holds the websocket settings
type Config struct {
	// Cluster shares rooms and claims with other nodes, none keeps them in this process
	Cluster *wshub.Cluster
	// Time allowed to write a message to the peer.
	WriteWaitSec int

	// Time allowed to read the next pong message from the peer.
	PongWaitSec int

	// Send pings to peer with this period. Must be less than pongWait.
	PingPeriodSec int

	// App Domain (for Websocket origin check)
	AppDomain string

	// Websocket Subdomain (for Websocket origin check)
	WebsocketSubdomain string
}

// AuthDataSvc reads who a session belongs to
type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

// UserDataSvc reads guest users
type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// ProjectDataSvc tells who may open a project
type ProjectDataSvc interface {
	IsUserProjectMember(ctx context.Context, userID string, projectID string) (bool, string, error)
}

// Change is what happened to a project's work items
type Change struct {
	// Section is the part of the project that changed, such as items or sprints
	Section string `json:"section"`
	// ItemID is the item changed, empty when it isn't one or when there are many
	ItemID string `json:"itemId,omitempty"`
}

// Service keeps the sockets of people looking at projects
type Service struct {
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	userService           UserDataSvc
	authService           AuthDataSvc
	projectService        ProjectDataSvc
	hub                   *wshub.Hub
	claims                *wshub.Claimer
	// people is who connected, by user ID, so that whoever drags an item can be named and viewers can't hold one
	people sync.Map
}

type person struct {
	name    string
	mayDrag bool
}

// New returns the service and starts its hub
func New(
	config Config,
	logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	userService UserDataSvc, authService AuthDataSvc, projectService ProjectDataSvc,
) *Service {
	s := &Service{
		logger:                logger,
		validateSessionCookie: validateSessionCookie,
		validateUserCookie:    validateUserCookie,
		userService:           userService,
		authService:           authService,
		projectService:        projectService,
	}

	s.hub = wshub.NewHub(logger, wshub.Config{
		Cluster:            config.Cluster,
		AppDomain:          config.AppDomain,
		WebsocketSubdomain: config.WebsocketSubdomain,
		WriteWaitSec:       config.WriteWaitSec,
		PongWaitSec:        config.PongWaitSec,
		PingPeriodSec:      config.PingPeriodSec,
		Namespace:          "projectlive",
		// changes are written through the REST API, the socket tells what changed and who is dragging what
		ReportEventErrors: true,
	}, map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
		"dragging_item": s.DraggingItem,
	},
		map[string]struct{}{},
		nil,
		s.RetreatUser,
	)

	s.claims = s.hub.Claimer(thunderdome.ErrItemLocked, nil)

	s.hub.SetMembershipCheck(func(ctx context.Context, projectID string, userID string) bool {
		member, _, err := s.projectService.IsUserProjectMember(ctx, userID, projectID)
		return err == nil && member
	})

	go s.hub.Run()

	return s
}

// Publish tells everyone looking at the project that something in it changed, and who changed it
func (s *Service) Publish(projectID string, actorID string, change Change) {
	value, err := json.Marshal(change)
	if err != nil {
		s.logger.Error("encode project change error", zap.Error(err), zap.String("project_id", projectID))
		return
	}

	s.hub.Broadcast(wshub.Message{Room: projectID, Data: wshub.CreateSocketEvent(EventChanged, string(value), actorID)})
}

// access reports whether the user may open the project, and whether they may change what is in it. Viewers only watch.
func (s *Service) access(ctx context.Context, user *thunderdome.User, projectID string) (open bool, edit bool) {
	if user.Type == thunderdome.AdminUserType {
		return true, true
	}
	member, role, err := s.projectService.IsUserProjectMember(ctx, user.ID, projectID)
	if err != nil || !member {
		return false, false
	}

	return true, role != thunderdome.EntityViewerUserType
}

func personKey(projectID string, userID string) string {
	return projectID + ":" + userID
}

var errInvalidDrag = errors.New("INVALID_DRAG_EVENT")

// DraggingItem handles a person showing that they are dragging a work item to another place, or that they have let
// go. It is passed on and only remembered in memory as a claim, which others can't move the item under. The move
// itself is saved through the API when it is dropped.
func (s *Service) DraggingItem(_ context.Context, projectID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		ItemID   string `json:"itemId"`
		Dragging bool   `json:"dragging"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if _, err := uuid.Parse(input.ItemID); err != nil {
		return nil, nil, errInvalidDrag, false
	}
	known, _ := s.people.Load(personKey(projectID, userID))
	who, ok := known.(person)
	if !ok || !who.mayDrag {
		return nil, nil, errInvalidDrag, false
	}

	if input.Dragging {
		// clients send it again every few seconds while they hold the item, which keeps the claim alive
		if err := s.claims.Claim(projectID, "", input.ItemID, userID); err != nil {
			return nil, nil, err, false
		}
	} else if !s.claims.Release(projectID, "", input.ItemID, userID) {
		// nothing was held, there is nothing to tell
		return nil, nil, nil, false
	}

	return nil, dragEvent(userID, who.name, input.ItemID, input.Dragging), nil, false
}

func dragEvent(userID string, name string, itemID string, dragging bool) []byte {
	value, _ := json.Marshal(map[string]any{"itemId": itemID, "dragging": dragging, "name": name})

	return wshub.CreateSocketEvent(EventDragging, string(value), userID)
}

// RetreatUser has the hub tell the project that a user left, so clients drop what they were dragging. The hub
// releases their claims once their last connection to the project closes.
func (s *Service) RetreatUser(_ string, _ string) string {
	return ""
}

// CheckItems returns thunderdome.ErrItemLocked when someone other than the user is dragging any of the items
func (s *Service) CheckItems(projectID string, userID string, itemIDs ...string) error {
	for _, id := range itemIDs {
		if err := s.claims.Check(projectID, "", id, userID); err != nil {
			return err
		}
	}

	return nil
}

// ReleaseItems lets go of the items the user held, as they were just dropped, and tells those looking
func (s *Service) ReleaseItems(projectID string, userID string, itemIDs ...string) {
	for _, id := range itemIDs {
		if s.claims.Release(projectID, "", id, userID) {
			s.hub.Broadcast(wshub.Message{Room: projectID, Data: dragEvent(userID, "", id, false)})
		}
	}
}
