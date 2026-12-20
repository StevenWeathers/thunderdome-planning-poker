package checkin

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type Config struct {
	wshub.Transport
}

type CheckinDataSvc interface {
	CheckinList(ctx context.Context, teamID string, date string) ([]*thunderdome.TeamCheckin, error)
	CheckinCreate(ctx context.Context, teamID string, userID string, checkinDate string, yesterday string, today string, blockers string, discuss string, goalsMet bool, workItems *thunderdome.CheckinWorkItemRefs) error
	CheckinUpdate(ctx context.Context, teamID string, userID string, checkinID string, yesterday string, today string, blockers string, discuss string, goalsMet bool, workItems *thunderdome.CheckinWorkItemRefs) error
	CheckinDelete(ctx context.Context, teamID string, userID string, checkinID string) error
	CheckinComment(ctx context.Context, teamID string, checkinID string, userID string, comment string, parentID string) error
	CheckinCommentReactionAdd(ctx context.Context, teamID string, commentID string, userID string, reaction string) error
	CheckinCommentReactionDelete(ctx context.Context, teamID string, userID string, reactionID string) error
	CheckinCommentEdit(ctx context.Context, teamID string, userID string, commentID string, comment string) error
	CheckinCommentDelete(ctx context.Context, teamID string, userID string, commentID string) error
	CheckinHelpOffer(ctx context.Context, teamID string, checkinID string, userID string) error
	CheckinHelpWithdraw(ctx context.Context, teamID string, checkinID string, userID string) error
	CheckinLastByUser(ctx context.Context, teamID string, userID string, date string) (*thunderdome.TeamCheckin, error)
	KudoList(ctx context.Context, teamID string, date string) ([]*thunderdome.TeamKudo, error)
	KudoGet(ctx context.Context, teamID string, kudoID string) (*thunderdome.TeamKudo, error)
	KudoCreate(ctx context.Context, teamID string, userID string, targetUserID string, kudosDate string, comment string) (*thunderdome.TeamKudo, error)
	KudoUpdate(ctx context.Context, teamID string, userID string, kudoID string, targetUserID string, kudosDate string, comment string) (*thunderdome.TeamKudo, error)
	KudoDelete(ctx context.Context, teamID string, userID string, kudoID string) error
	ParkingLotCreate(ctx context.Context, teamID string, userID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error)
	ParkingLotUpdate(ctx context.Context, teamID string, userID string, itemID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error)
	ParkingLotSetStatus(ctx context.Context, teamID string, userID string, itemID string, status string, resolution string) (*thunderdome.ParkingLotItem, error)
	ParkingLotDelete(ctx context.Context, teamID string, userID string, itemID string) error
	StandupStart(ctx context.Context, teamID string, date string, userIDs []string, timerSeconds int) error
	StandupStep(ctx context.Context, teamID string, position int) error
	StandupEnd(ctx context.Context, teamID string) error
}

type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

type TeamDataSvc interface {
	TeamUserRoleByUserID(ctx context.Context, userID string, teamID string) (string, error)
	TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error)
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
}

type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Service provides retro service
type Service struct {
	config                Config
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	UserService           UserDataSvc
	AuthService           AuthDataSvc
	CheckinService        CheckinDataSvc
	TeamService           TeamDataSvc
	hub                   *wshub.Hub
}

// New returns a new retro with websocket hub/client and event handlers
func New(
	config Config,
	logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	userService UserDataSvc, authService AuthDataSvc,
	checkinService CheckinDataSvc, teamService TeamDataSvc,
) *Service {
	s := &Service{
		config:                config,
		logger:                logger,
		validateSessionCookie: validateSessionCookie,
		validateUserCookie:    validateUserCookie,
		UserService:           userService,
		AuthService:           authService,
		CheckinService:        checkinService,
		TeamService:           teamService,
	}

	// check-ins and kudos are written through the REST API, which holds the subscription and date checks
	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config.Room("checkin").IgnoringClientEvents(),
		Events: map[string]wshub.Handler{
			"checkin_create":          s.CheckinCreate,
			"checkin_update":          s.CheckinUpdate,
			"checkin_delete":          s.CheckinDelete,
			"kudo_create":             s.KudoCreate,
			"kudo_update":             s.KudoUpdate,
			"kudo_delete":             s.KudoDelete,
			"parking_lot_create":      s.ParkingLotCreate,
			"parking_lot_update":      s.ParkingLotUpdate,
			"parking_lot_status":      s.ParkingLotStatus,
			"parking_lot_delete":      s.ParkingLotDelete,
			"standup_start":           s.StandupStart,
			"standup_step":            s.StandupStep,
			"standup_end":             s.StandupEnd,
			"help_offer":              s.HelpOffer,
			"help_withdraw":           s.HelpWithdraw,
			"comment_create":          s.CommentCreate,
			"comment_update":          s.CommentUpdate,
			"comment_delete":          s.CommentDelete,
			"comment_reaction_add":    s.CommentReactionAdd,
			"comment_reaction_delete": s.CommentReactionDelete,
		},
		Membership: func(ctx context.Context, teamID string, userID string) bool {
			_, err := s.TeamService.TeamUserRoleByUserID(ctx, userID, teamID)
			return err == nil
		},
	})

	go s.hub.Run()

	return s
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
