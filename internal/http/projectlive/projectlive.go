// Package projectlive tells the people looking at a project when its work items change, so that their pages read them
// again. Events carry no content, only what changed, and the people told read it through the API as they always do.
package projectlive

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// EventChanged says something in the project changed
const EventChanged = "changed"

// Config holds the websocket settings
type Config struct {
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
		AppDomain:          config.AppDomain,
		WebsocketSubdomain: config.WebsocketSubdomain,
		WriteWaitSec:       config.WriteWaitSec,
		PongWaitSec:        config.PongWaitSec,
		PingPeriodSec:      config.PingPeriodSec,
		// everything is written through the REST API, the socket only tells what changed
		IgnoreClientEvents: true,
	}, map[string]func(context.Context, string, string, string) (any, []byte, error, bool){},
		map[string]struct{}{},
		nil,
		nil,
	)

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

// mayOpen reports whether the user may open the project
func (s *Service) mayOpen(ctx context.Context, user *thunderdome.User, projectID string) bool {
	if user.Type == thunderdome.AdminUserType {
		return true
	}
	member, _, err := s.projectService.IsUserProjectMember(ctx, user.ID, projectID)

	return err == nil && member
}
