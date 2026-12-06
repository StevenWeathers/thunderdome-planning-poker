package storyboard

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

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

	// Whether team and organization persona templates and estimation scales require a subscription
	SubscriptionsEnabled bool
}

type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

type StoryboardDataSvc interface {
	EditStoryboard(storyboardID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID *string) error
	GetStoryboardEstimationScales(ctx context.Context, storyboardID string, subscriptionsEnabled bool) ([]*thunderdome.EstimationScale, error)
	GetStoryboardByID(storyboardID string, userID string) (*thunderdome.Storyboard, error)
	ConfirmStoryboardFacilitator(storyboardID string, userID string) error
	AddUserToStoryboard(storyboardID string, userID string) ([]*thunderdome.StoryboardUser, error)
	RetreatStoryboardUser(storyboardID string, userID string) []*thunderdome.StoryboardUser
	GetStoryboardUserActiveStatus(storyboardID string, userID string) error
	AbandonStoryboard(storyboardID string, userID string) ([]*thunderdome.StoryboardUser, error)
	StoryboardFacilitatorAdd(StoryboardId string, userID string) (*thunderdome.Storyboard, error)
	StoryboardFacilitatorRemove(StoryboardId string, userID string) (*thunderdome.Storyboard, error)
	GetStoryboardFacilitatorCode(storyboardID string) (string, error)
	StoryboardReviseColorLegend(storyboardID string, userID string, colorLegend string) (*thunderdome.Storyboard, error)
	DeleteStoryboard(storyboardID string, userID string) error

	AddStoryboardPersona(storyboardID string, userID string, name string, role string, description string) ([]*thunderdome.StoryboardPersona, error)
	UpdateStoryboardPersona(storyboardID string, userID string, personaID string, name string, role string, description string) ([]*thunderdome.StoryboardPersona, error)
	DeleteStoryboardPersona(storyboardID string, userID string, personaID string) ([]*thunderdome.StoryboardPersona, error)
	AddStoryboardPersonasFromTemplate(ctx context.Context, storyboardID string, templateID string, subscriptionsEnabled bool) ([]*thunderdome.StoryboardPersona, error)

	CreateStoryboardGoal(storyboardID string, userID string, goalName string, defaultStoryColor *string) (*thunderdome.StoryboardGoal, error)
	ReviseGoalName(storyboardID string, userID string, goalID string, goalName string, defaultStoryColor *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardGoal(storyboardID string, userID string, goalID string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardGoal(storyboardID string, userID string, goalID string, placeBeforeID string) error
	GetStoryboardGoals(storyboardID string) []*thunderdome.StoryboardGoal

	CreateStoryboardColumn(storyboardID string, goalID string, userID string, columnName string, defaultStoryColor *string) (*thunderdome.StoryboardColumn, error)
	ReviseStoryboardColumn(storyboardID string, userID string, columnID string, columnName string, defaultStoryColor *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardColumn(storyboardID string, userID string, columnID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardColumns(storyboardID string, userID string, columnIDs []string) ([]*thunderdome.StoryboardGoal, error)
	ColumnPersonaAdd(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error)
	ColumnPersonaRemove(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardColumn(storyboardID string, userID string, columnID string, goalID string, placeBeforeID string) error

	CreateStoryboardStory(storyboardID string, goalID string, columnID string, userID string, storyColor *string) (*thunderdome.StoryboardStory, error)
	ReviseStoryName(storyboardID string, userID string, storyID string, storyName string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryContent(storyboardID string, userID string, storyID string, storyContent string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryColor(storyboardID string, userID string, storyID string, storyColor string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryPoints(storyboardID string, userID string, storyID string, points string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryClosed(storyboardID string, userID string, storyID string, closed bool) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryStatus(storyboardID string, userID string, storyID string, status string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryProjectStatus(ctx context.Context, storyboardID string, userID string, storyID string, statusID string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryLink(storyboardID string, userID string, storyID string, link string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardStory(storyboardID string, userID string, storyID string, goalID string, columnID string, placeBefore string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardStory(storyboardID string, userID string, storyID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardStories(storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	BulkReviseStories(ctx context.Context, storyboardID string, userID string, update thunderdome.StoryboardStoryBulkUpdate) ([]*thunderdome.StoryboardGoal, error)
	AddStoryComment(storyboardID string, userID string, storyID string, comment string) ([]*thunderdome.StoryboardGoal, error)
	EditStoryComment(storyboardID string, userID string, commentID string, comment string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryComment(storyboardID string, userID string, commentID string) ([]*thunderdome.StoryboardGoal, error)

	GetStoryboardReleases(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardRelease, error)
	CreateStoryboardRelease(ctx context.Context, storyboardID string, userID string, name string, description string, targetDate string) (*thunderdome.StoryboardRelease, error)
	ReviseStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, name string, description string, targetDate string) ([]*thunderdome.StoryboardRelease, error)
	DeleteStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string) ([]*thunderdome.StoryboardRelease, []*thunderdome.StoryboardGoal, error)
	MoveStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, placeBeforeID string) ([]*thunderdome.StoryboardRelease, error)
	AssignStoryRelease(ctx context.Context, storyboardID string, userID string, storyID string, releaseID string) ([]*thunderdome.StoryboardGoal, error)
}

// Service provides storyboard service
type Service struct {
	config                Config
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	UserService           UserDataSvc
	AuthService           AuthDataSvc
	StoryboardService     StoryboardDataSvc
	hub                   *wshub.Hub
}

// New returns a new storyboard with websocket hub/client and event handlers
func New(
	config Config,
	logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	userService UserDataSvc, authService AuthDataSvc,
	storyboardService StoryboardDataSvc,
) *Service {
	sb := &Service{
		config:                config,
		logger:                logger,
		validateSessionCookie: validateSessionCookie,
		validateUserCookie:    validateUserCookie,
		UserService:           userService,
		AuthService:           authService,
		StoryboardService:     storyboardService,
	}

	sb.hub = wshub.NewHub(logger, wshub.Config{
		AppDomain:          config.AppDomain,
		WebsocketSubdomain: config.WebsocketSubdomain,
		WriteWaitSec:       config.WriteWaitSec,
		PongWaitSec:        config.PongWaitSec,
		PingPeriodSec:      config.PingPeriodSec,
	}, map[string]func(context.Context, string, string, string) (any, []byte, error, bool){
		"add_goal":              sb.AddGoal,
		"revise_goal":           sb.ReviseGoal,
		"delete_goal":           sb.DeleteGoal,
		"move_goal":             sb.MoveGoal,
		"add_column":            sb.AddColumn,
		"revise_column":         sb.ReviseColumn,
		"delete_column":         sb.DeleteColumn,
		"delete_columns":        sb.DeleteColumns,
		"move_column":           sb.MoveColumn,
		"column_persona_add":    sb.ColumnPersonaAdd,
		"column_persona_remove": sb.ColumnPersonaRemove,
		"add_story":             sb.AddStory,
		"update_story_name":     sb.UpdateStoryName,
		"update_story_content":  sb.UpdateStoryContent,
		"update_story_color":    sb.UpdateStoryColor,
		"update_story_points":   sb.UpdateStoryPoints,
		"update_story_closed":   sb.UpdateStoryClosed,
		"update_story_status":   sb.UpdateStoryStatus,
		"update_story_link":     sb.UpdateStoryLink,
		"move_story":            sb.MoveStory,
		"add_story_comment":     sb.AddStoryComment,
		"edit_story_comment":    sb.EditStoryComment,
		"delete_story_comment":  sb.DeleteStoryComment,
		"delete_story":          sb.DeleteStory,
		"delete_stories":        sb.DeleteStories,
		"bulk_update_stories":   sb.BulkUpdateStories,
		"add_release":           sb.AddRelease,
		"revise_release":        sb.ReviseRelease,
		"delete_release":        sb.DeleteRelease,
		"move_release":          sb.MoveRelease,
		"assign_story_release":  sb.AssignStoryRelease,
		"add_persona":           sb.AddPersona,
		"update_persona":        sb.UpdatePersona,
		"delete_persona":        sb.DeletePersona,
		"load_persona_template": sb.LoadPersonaTemplate,
		"facilitator_add":       sb.FacilitatorAdd,
		"facilitator_remove":    sb.FacilitatorRemove,
		"facilitator_self":      sb.FacilitatorSelf,
		"revise_color_legend":   sb.ReviseColorLegend,
		"edit_storyboard":       sb.EditStoryboard,
		"concede_storyboard":    sb.Delete,
		"abandon_storyboard":    sb.Abandon,
	},
		map[string]struct{}{
			"facilitator_add":       {},
			"facilitator_remove":    {},
			"edit_storyboard":       {},
			"concede_storyboard":    {},
			"load_persona_template": {},
			"revise_color_legend":   {},
		},
		sb.StoryboardService.ConfirmStoryboardFacilitator,
		sb.RetreatUser,
	)

	go sb.hub.Run()

	return sb
}

// RequireParticipant limits users the check rejects to watching
func (s *Service) RequireParticipant(confirm func(ctx context.Context, roomID string, userID string) error) {
	s.hub.RequireParticipant(confirm)
}
