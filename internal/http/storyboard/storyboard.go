package storyboard

import (
	"context"
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type Config struct {
	wshub.Transport
	// RequireParticipant limits users the check rejects to watching, nobody is limited when it is nil
	RequireParticipant func(ctx context.Context, roomID string, userID string) error

	// Whether team and organization persona templates and estimation scales require a subscription
	SubscriptionsEnabled bool

	// How many days the events of a storyboard are kept, none are kept when it is zero or less
	HistoryDays int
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

	CreateStoryboardGoal(storyboardID string, userID string, goalName string, defaultStoryColor *string, description string) (*thunderdome.StoryboardGoal, error)
	ReviseGoalName(storyboardID string, userID string, goalID string, goalName string, defaultStoryColor *string, description *string) ([]*thunderdome.StoryboardGoal, error)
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
	CreateStoryboardActivity(ctx context.Context, storyboardID string, name string, columnIDs []string) (*thunderdome.StoryboardActivity, error)
	ReviseStoryboardActivity(ctx context.Context, storyboardID string, activityID string, name string) error
	DeleteStoryboardActivity(ctx context.Context, storyboardID string, activityID string) error
	MoveStoryboardActivity(ctx context.Context, storyboardID string, activityID string, placeBeforeID string) error
	SetStoryboardColumnActivity(ctx context.Context, storyboardID string, columnID string, activityID string) error

	CreateStoryboardStory(storyboardID string, goalID string, columnID string, userID string, storyColor *string, releaseID string) (*thunderdome.StoryboardStory, error)
	ReviseStoryName(storyboardID string, userID string, storyID string, storyName string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryContent(storyboardID string, userID string, storyID string, storyContent string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryColor(storyboardID string, userID string, storyID string, storyColor string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryPoints(storyboardID string, userID string, storyID string, points string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryClosed(storyboardID string, userID string, storyID string, closed bool) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryStatus(storyboardID string, userID string, storyID string, status string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryProjectStatus(ctx context.Context, storyboardID string, userID string, storyID string, statusID string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryLink(storyboardID string, userID string, storyID string, link string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardStory(storyboardID string, userID string, storyID string, goalID string, columnID string, placeBefore string, releaseID *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardStory(storyboardID string, userID string, storyID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardStories(storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	BulkReviseStories(ctx context.Context, storyboardID string, userID string, update thunderdome.StoryboardStoryBulkUpdate) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryAssignee(ctx context.Context, storyboardID string, userID string, storyID string, assigneeID string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryDueDate(ctx context.Context, storyboardID string, userID string, storyID string, dueDate string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryLabels(ctx context.Context, storyboardID string, userID string, storyID string, labelIDs []string) ([]*thunderdome.StoryboardGoal, error)
	GetStoryboardLabels(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardLabel, error)
	CreateStoryboardLabel(ctx context.Context, storyboardID string, userID string, name string, color string) ([]*thunderdome.StoryboardLabel, error)
	ReviseStoryboardLabel(ctx context.Context, storyboardID string, userID string, labelID string, name string, color string) ([]*thunderdome.StoryboardLabel, error)
	DeleteStoryboardLabel(ctx context.Context, storyboardID string, userID string, labelID string) ([]*thunderdome.StoryboardLabel, []*thunderdome.StoryboardGoal, error)
	AddStoryNote(ctx context.Context, storyboardID string, userID string, storyID string, kind string, text string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryNote(ctx context.Context, storyboardID string, userID string, noteID string) ([]*thunderdome.StoryboardGoal, error)
	AddStoryCriterion(ctx context.Context, storyboardID string, userID string, storyID string, text string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryCriterionText(ctx context.Context, storyboardID string, userID string, criterionID string, text string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryCriterionDone(ctx context.Context, storyboardID string, userID string, criterionID string, done bool) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryCriterion(ctx context.Context, storyboardID string, userID string, criterionID string) ([]*thunderdome.StoryboardGoal, error)
	AddStoryDependency(ctx context.Context, storyboardID string, userID string, storyID string, dependsOnID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryDependency(ctx context.Context, storyboardID string, userID string, storyID string, dependsOnID string) ([]*thunderdome.StoryboardGoal, error)
	CanModerateComments(ctx context.Context, storyboardID string, userID string) (bool, error)
	AddStoryComment(storyboardID string, userID string, storyID string, comment string, parentID string) ([]*thunderdome.StoryboardGoal, error)
	EditStoryComment(storyboardID string, userID string, commentID string, comment string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryComment(storyboardID string, userID string, commentID string) ([]*thunderdome.StoryboardGoal, error)
	StoryCommentReactionAdd(storyboardID string, commentID string, userID string, reaction string) ([]*thunderdome.StoryboardGoal, error)
	StoryCommentReactionDelete(storyboardID string, userID string, reactionID string) ([]*thunderdome.StoryboardGoal, error)

	GetStoryboardWorkshop(ctx context.Context, storyboardID string, viewerID string) (*thunderdome.StoryboardWorkshop, error)
	GetStoryboardJourney(ctx context.Context, storyboardID string) (*thunderdome.StoryboardJourney, error)
	TouchStoryboard(ctx context.Context, storyboardID string) error
	RecordStoryboardEvent(ctx context.Context, storyboardID string, userID string, eventType string, storyID string, subject string, detail string) error
	PruneStoryboardEvents(ctx context.Context, storyboardID string, days int) error
	StoryboardStoryName(ctx context.Context, storyboardID string, storyID string) string
	ArchiveStoryboardStories(ctx context.Context, storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	RestoreStoryboardStories(ctx context.Context, storyboardID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	SetStoryboardJourneyEnabled(ctx context.Context, storyboardID string, enabled bool) error
	SetStoryboardStoryTemplate(ctx context.Context, storyboardID string, enabled bool) error
	ReviseStoryboardJourneyCell(ctx context.Context, storyboardID string, cell thunderdome.StoryboardJourneyCell) error
	StartStoryboardTimer(ctx context.Context, storyboardID string, seconds int) error
	StopStoryboardTimer(ctx context.Context, storyboardID string) error
	SetStoryboardEditingPaused(ctx context.Context, storyboardID string, paused bool) error
	SetStoryboardBrainstorm(ctx context.Context, storyboardID string, brainstorm bool) error
	RevealStoryboardStories(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardGoal, error)
	StartStoryboardDotVoting(ctx context.Context, storyboardID string, dots int) error
	RevealStoryboardDots(ctx context.Context, storyboardID string) error
	EndStoryboardDotVoting(ctx context.Context, storyboardID string) error
	ChangeStoryboardDot(ctx context.Context, storyboardID string, userID string, storyID string, add bool) (map[string]int, error)
	StoryHiddenFrom(ctx context.Context, storyboardID string, storyID string, userID string) (bool, error)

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
	states                *roomStates
	claims                *wshub.Claimer
	pruning               pruned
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
		states:                newRoomStates(),
	}

	facilitators := wshub.Facilitation{
		Event: "storyboard_updated", WrongCode: errors.New("INCORRECT_FACILITATOR_CODE"),
		Add: func(id string, userID string) (any, error) {
			return sb.StoryboardService.StoryboardFacilitatorAdd(id, userID)
		},
		Remove: func(id string, userID string) (any, error) {
			return sb.StoryboardService.StoryboardFacilitatorRemove(id, userID)
		},
		Code: sb.StoryboardService.GetStoryboardFacilitatorCode,
	}

	handlers := map[string]eventHandler{
		"add_goal":                      sb.AddGoal,
		"revise_goal":                   sb.ReviseGoal,
		"delete_goal":                   sb.DeleteGoal,
		"move_goal":                     sb.MoveGoal,
		"add_column":                    sb.AddColumn,
		"revise_column":                 sb.ReviseColumn,
		"delete_column":                 sb.DeleteColumn,
		"delete_columns":                sb.DeleteColumns,
		"move_column":                   sb.MoveColumn,
		"add_activity":                  sb.AddActivity,
		"revise_activity":               sb.ReviseActivity,
		"delete_activity":               sb.DeleteActivity,
		"move_activity":                 sb.MoveActivity,
		"set_column_activity":           sb.SetColumnActivity,
		"column_persona_add":            sb.ColumnPersonaAdd,
		"column_persona_remove":         sb.ColumnPersonaRemove,
		"add_story":                     sb.AddStory,
		"update_story_name":             sb.UpdateStoryName,
		"update_story_content":          sb.UpdateStoryContent,
		"update_story_color":            sb.UpdateStoryColor,
		"update_story_points":           sb.UpdateStoryPoints,
		"update_story_closed":           sb.UpdateStoryClosed,
		"update_story_status":           sb.UpdateStoryStatus,
		"update_story_link":             sb.UpdateStoryLink,
		"move_story":                    sb.MoveStory,
		"add_story_comment":             sb.AddStoryComment,
		"edit_story_comment":            sb.EditStoryComment,
		"delete_story_comment":          sb.DeleteStoryComment,
		"story_comment_reaction_add":    sb.StoryCommentReactionAdd,
		"story_comment_reaction_delete": sb.StoryCommentReactionDelete,
		"delete_story":                  sb.DeleteStory,
		"delete_stories":                sb.DeleteStories,
		"bulk_update_stories":           sb.BulkUpdateStories,
		"add_release":                   sb.AddRelease,
		"revise_release":                sb.ReviseRelease,
		"delete_release":                sb.DeleteRelease,
		"move_release":                  sb.MoveRelease,
		"assign_story_release":          sb.AssignStoryRelease,
		"update_story_assignee":         sb.UpdateStoryAssignee,
		"update_story_due_date":         sb.UpdateStoryDueDate,
		"update_story_labels":           sb.UpdateStoryLabels,
		"add_label":                     sb.AddLabel,
		"revise_label":                  sb.ReviseLabel,
		"delete_label":                  sb.DeleteLabel,
		"add_story_note":                sb.AddStoryNote,
		"delete_story_note":             sb.DeleteStoryNote,
		"add_story_criterion":           sb.AddStoryCriterion,
		"edit_story_criterion":          sb.EditStoryCriterion,
		"toggle_story_criterion":        sb.ToggleStoryCriterion,
		"delete_story_criterion":        sb.DeleteStoryCriterion,
		"add_story_dependency":          sb.AddStoryDependency,
		"delete_story_dependency":       sb.DeleteStoryDependency,
		"refresh_stories":               sb.RefreshStories,
		"start_timer":                   sb.StartTimer,
		"stop_timer":                    sb.StopTimer,
		"set_editing_paused":            sb.SetEditingPaused,
		"set_brainstorm":                sb.SetBrainstorm,
		"set_journey_enabled":           sb.SetJourneyEnabled,
		"update_journey_cell":           sb.UpdateJourneyCell,
		"set_story_template":            sb.SetStoryTemplate,
		"archive_stories":               sb.ArchiveStories,
		"restore_stories":               sb.RestoreStories,
		"reveal_stories":                sb.RevealStories,
		"start_dot_voting":              sb.StartDotVoting,
		"reveal_dots":                   sb.RevealDots,
		"end_dot_voting":                sb.EndDotVoting,
		"add_dot":                       sb.AddDot,
		"remove_dot":                    sb.RemoveDot,
		"share_view":                    sb.ShareView,
		"editing_story":                 sb.EditingStory,
		"dragging_story":                sb.DraggingStory,
		"add_persona":                   sb.AddPersona,
		"update_persona":                sb.UpdatePersona,
		"delete_persona":                sb.DeletePersona,
		"load_persona_template":         sb.LoadPersonaTemplate,
		"facilitator_add":               facilitators.Promote,
		"facilitator_remove":            facilitators.Demote,
		"facilitator_self":              facilitators.PromoteSelf,
		"revise_color_legend":           sb.ReviseColorLegend,
		"edit_storyboard":               sb.EditStoryboard,
		"concede_storyboard":            sb.Delete,
		"abandon_storyboard":            sb.Abandon,
	}
	for eventType, handler := range handlers {
		handlers[eventType] = sb.withActivity(eventType, sb.withHistory(eventType, handler))
	}

	sb.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config.Room("storyboard").ReportingEventErrors(),
		Events: handlers,
		FacilitatorOnly: map[string]struct{}{
			"facilitator_add":       {},
			"facilitator_remove":    {},
			"edit_storyboard":       {},
			"concede_storyboard":    {},
			"load_persona_template": {},
			"revise_color_legend":   {},
			"start_timer":           {},
			"stop_timer":            {},
			"set_editing_paused":    {},
			"set_brainstorm":        {},
			"set_journey_enabled":   {},
			"set_story_template":    {},
			"reveal_stories":        {},
			"start_dot_voting":      {},
			"reveal_dots":           {},
			"end_dot_voting":        {},
			"share_view":            {},
		},
		ConfirmFacilitator: sb.StoryboardService.ConfirmStoryboardFacilitator,
		RetreatUser:        sb.RetreatUser,
		RequireParticipant: config.RequireParticipant,
		Redact:             sb.redact,
		Guard:              sb.guardEvent,
		// another node changed the workshop, so what is remembered of it is read again when next needed
		Invalidated: func(roomID string, _ string) { sb.forget(roomID) },
	})

	sb.claims = sb.hub.Claimer(thunderdome.ErrStoryboardStoryLocked, nil)

	go sb.hub.Run()

	return sb
}

// identity says who is connecting
func (s *Service) identity() wshub.Identity {
	return wshub.Identity{
		SessionCookie: s.validateSessionCookie, UserCookie: s.validateUserCookie,
		Sessions: s.AuthService, Guests: s.UserService,
	}
}

// Hub is the room hub, which closes the connections of users who may no longer be there
func (s *Service) Hub() *wshub.Hub {
	return s.hub
}
