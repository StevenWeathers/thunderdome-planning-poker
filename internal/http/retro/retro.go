package retro

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type Config struct {
	wshub.Transport
	// RequireParticipant limits users the check rejects to watching, nobody is limited when it is nil
	RequireParticipant func(ctx context.Context, roomID string, userID string) error

	// Whether team and organization features require a subscription
	SubscriptionsEnabled bool
}

type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, UserID string) (*thunderdome.User, error)
}

type RetroDataSvc interface {
	EditRetro(retroID string, retroName string, joinCode string, facilitatorCode string, maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, hideVotesDuringVoting bool, flow thunderdome.RetroFlowSettings) error
	RetroGetByID(retroID string, userID string) (*thunderdome.Retro, error)
	RetroConfirmFacilitator(retroID string, userID string) error
	RetroGetUsers(retroID string) []*thunderdome.RetroUser
	RetroGetCompletedEmailUsers(ctx context.Context, retroID string) ([]*thunderdome.RetroUser, error)
	RetroAddUser(retroID string, userID string) ([]*thunderdome.RetroUser, error)
	RetroFacilitatorAdd(retroID string, userID string) ([]string, error)
	RetroFacilitatorRemove(retroID string, userID string) ([]string, error)
	RetroRetreatUser(retroID string, userID string) []*thunderdome.RetroUser
	RetroAbandon(retroID string, userID string) ([]*thunderdome.RetroUser, error)
	RetroAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error)
	RetroAutoAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error)
	RetroExtendPhaseTime(ctx context.Context, retroID string, minutes int) (time.Time, error)
	RetroFocusGroup(ctx context.Context, retroID string, groupID string) (time.Time, error)
	RetroGroupDiscussed(ctx context.Context, retroID string, groupID string, discussed bool) error
	GetRetroPhaseGuard(ctx context.Context, retroID string, userID string) (thunderdome.RetroPhaseGuard, error)
	GetRetroView(ctx context.Context, retroID string) (thunderdome.RetroView, error)
	RetroDelete(retroID string) error
	GetRetroUserActiveStatus(retroID string, userID string) error
	GetRetroFacilitatorCode(retroID string) (string, error)
	MarkUserReady(retroID string, userID string) ([]string, error)
	UnmarkUserReady(retroID string, userID string) ([]string, error)

	CreateRetroAction(retroID string, userID string, content string, dueDate string, groupID string, assigneeIDs []string) ([]*thunderdome.RetroAction, error)
	UpdateRetroAction(retroID string, actionID string, content string, completed bool, dueDate *string) (Actions []*thunderdome.RetroAction, DeleteError error)
	DeleteRetroAction(retroID string, userID string, actionID string) ([]*thunderdome.RetroAction, error)
	GetRetroActions(retroID string) []*thunderdome.RetroAction
	RetroActionAssigneeAdd(retroID string, actionID string, userID string) ([]*thunderdome.RetroAction, error)
	RetroActionAssigneeDelete(retroID string, actionID string, userID string) ([]*thunderdome.RetroAction, error)

	CreateRetroItem(retroID string, userID string, itemType string, content string) ([]*thunderdome.RetroItem, error)
	RetroSubmitRoti(ctx context.Context, retroID string, userID string, score int) error
	GetRetroRoti(ctx context.Context, retroID string, userID string) (thunderdome.RetroRoti, error)
	GroupRetroItem(retroID string, itemId string, groupId string) (thunderdome.RetroGroupMove, error)
	RetroMergeGroups(retroID string, fromGroupID string, intoGroupID string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error)
	RetroUngroup(retroID string, groupID string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error)
	DeleteRetroItem(retroID string, userID string, itemType string, itemID string) ([]*thunderdome.RetroItem, error)
	DeleteRetroItemAsFacilitator(retroID string, itemID string) ([]*thunderdome.RetroItem, error)
	UpdateRetroItem(retroID string, itemID string, userID string, anyAuthor bool, content string) ([]*thunderdome.RetroItem, error)
	GroupNameChange(retroID string, groupID string, name string) (thunderdome.RetroGroup, error)
	GroupUserVote(retroID string, groupID string, userID string) ([]*thunderdome.RetroVote, error)
	GroupUserSubtractVote(retroID string, groupID string, userID string) ([]*thunderdome.RetroVote, error)
	CanModerateComments(ctx context.Context, retroID string, userID string) (bool, error)
	ItemCommentAdd(retroID string, itemID string, userID string, comment string, parentID string) ([]*thunderdome.RetroItem, error)
	ItemCommentEdit(retroID string, userID string, commentID string, comment string) ([]*thunderdome.RetroItem, error)
	ItemCommentDelete(retroID string, userID string, commentID string) ([]*thunderdome.RetroItem, error)
	ItemCommentReactionAdd(retroID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroItem, error)
	ItemCommentReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error)
	ItemReactionAdd(retroID string, itemID string, userID string, reaction string) ([]*thunderdome.RetroItem, error)
	ItemReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error)
	ItemTagAdd(retroID string, itemID string, tag string) ([]*thunderdome.RetroItem, error)
	ItemTagRemove(retroID string, itemID string, tag string) ([]*thunderdome.RetroItem, error)
	GetRetroTagOptions(ctx context.Context, retroID string, subscriptionsEnabled bool) ([]string, error)
}

type RetroTemplateDataSvc interface {
	// GetTemplateByID retrieves a specific template by its ID
	GetTemplateByID(ctx context.Context, templateID string) (*thunderdome.RetroTemplate, error)
}

type EmailService interface {
	// SendRetroOverview sends the retro overview (items, action items) email to attendees
	SendRetroOverview(retro *thunderdome.Retro, template *thunderdome.RetroTemplate, userName string, userEmail string) error
}

// Service provides retro service
type Service struct {
	config                Config
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	UserService           UserDataSvc
	AuthService           AuthDataSvc
	RetroService          RetroDataSvc
	TemplateService       RetroTemplateDataSvc
	EmailService          EmailService
	hub                   *wshub.Hub
	claims                *wshub.Claimer
	views                 views
}

// New returns a new retro with websocket hub/client and event handlers
func New(
	config Config,
	logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	userService UserDataSvc, authService AuthDataSvc,
	retroService RetroDataSvc, templateService RetroTemplateDataSvc,
	emailService EmailService,
) *Service {
	s := &Service{
		config:                config,
		logger:                logger,
		validateSessionCookie: validateSessionCookie,
		validateUserCookie:    validateUserCookie,
		UserService:           userService,
		AuthService:           authService,
		RetroService:          retroService,
		TemplateService:       templateService,
		EmailService:          emailService,
	}

	facilitators := wshub.Facilitation{
		Event: "facilitators_updated", WrongCode: errors.New("INCORRECT_FACILITATOR_CODE"),
		Add:    func(id string, userID string) (any, error) { return s.RetroService.RetroFacilitatorAdd(id, userID) },
		Remove: func(id string, userID string) (any, error) { return s.RetroService.RetroFacilitatorRemove(id, userID) },
		Code:   s.RetroService.GetRetroFacilitatorCode,
	}

	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config.Room("retro").ReportingEventErrors(),
		Events: map[string]wshub.Handler{
			"create_item":                  s.CreateItem,
			"update_item":                  s.UpdateItem,
			"user_ready":                   s.UserMarkReady,
			"user_unready":                 s.UserUnMarkReady,
			"group_item":                   s.GroupItem,
			"merge_groups":                 s.MergeGroups,
			"ungroup":                      s.Ungroup,
			"item_drag_start":              s.ItemDragStart,
			"item_drag_end":                s.ItemDragEnd,
			"group_edit_start":             s.GroupEditStart,
			"group_edit_end":               s.GroupEditEnd,
			"group_name_change":            s.GroupNameChange,
			"group_vote":                   s.GroupUserVote,
			"group_vote_subtract":          s.GroupUserSubtractVote,
			"delete_item":                  s.DeleteItem,
			"item_comment_add":             s.ItemCommentAdd,
			"item_comment_edit":            s.ItemCommentEdit,
			"item_comment_delete":          s.ItemCommentDelete,
			"item_comment_reaction_add":    s.ItemCommentReactionAdd,
			"item_comment_reaction_delete": s.ItemCommentReactionDelete,
			"item_reaction_add":            s.ItemReactionAdd,
			"item_reaction_delete":         s.ItemReactionDelete,
			"item_tag_add":                 s.ItemTagAdd,
			"item_tag_remove":              s.ItemTagRemove,
			"create_action":                s.CreateAction,
			"update_action":                s.UpdateAction,
			"delete_action":                s.DeleteAction,
			"action_assignee_add":          s.ActionAddAssignee,
			"action_assignee_remove":       s.ActionRemoveAssignee,
			"actions_refresh":              s.ActionsRefresh,
			"advance_phase":                s.AdvancePhase,
			"phase_time_ran_out":           s.PhaseTimeout,
			"phase_time_extend":            s.PhaseTimeExtend,
			"focus_group":                  s.FocusGroup,
			"roti_submit":                  s.SubmitRoti,
			"icebreaker_show":              s.ShowIcebreaker,
			"group_discussed":              s.GroupDiscussed,
			"phase_all_ready":              s.PhaseAllReady,
			"add_facilitator":              facilitators.Promote,
			"remove_facilitator":           facilitators.Demote,
			"self_facilitator":             facilitators.PromoteSelf,
			"edit_retro":                   s.EditRetro,
			"concede_retro":                s.Delete,
			"abandon_retro":                s.Abandon,
		},
		FacilitatorOnly:    facilitatorOnlyEvents(),
		ConfirmFacilitator: s.RetroService.RetroConfirmFacilitator,
		RetreatUser:        s.RetreatUser,
		RequireParticipant: config.RequireParticipant,
		Redact:             s.redact,
		// another node changed what the retro is shown as, so what is remembered of it is read again when next needed
		Invalidated: func(roomID string, _ string) { s.views.forget(roomID) },
	})

	s.claims = s.hub.Claimer(retroLocked, retroLockedKinds)

	go s.hub.Run()

	return s
}

// facilitatorOnlyEvents are the events only a facilitator of the retro may send
func facilitatorOnlyEvents() map[string]struct{} {
	return map[string]struct{}{
		"advance_phase":      {},
		"add_facilitator":    {},
		"remove_facilitator": {},
		"edit_retro":         {},
		"concede_retro":      {},
		"phase_time_ran_out": {},
		"phase_time_extend":  {},
		"focus_group":        {},
		"merge_groups":       {},
		"ungroup":            {},
		"group_discussed":    {},
		"icebreaker_show":    {},
		"phase_all_ready":    {},
		"item_tag_add":       {},
		"item_tag_remove":    {},
	}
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

// a retro claims both cards, while they are dragged, and groups, while they are renamed
const (
	claimItem  = "item"
	claimGroup = "group"
)

// a refused claim is told as the card or group being held
var (
	retroLocked      = thunderdome.ErrRetroItemLocked
	retroLockedKinds = map[string]error{claimGroup: thunderdome.ErrRetroGroupLocked}
)
