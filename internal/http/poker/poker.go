// Package poker provides Poker Game http handlers for Thunderdome
package poker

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
}

type PokerDataSvc interface {
	// UpdateGame updates an existing Planning Poker game
	UpdateGame(pokerID string, name string, pointValuesAllowed []string, autoFinishVoting bool, pointAverageRounding string, hideVoterIdentity bool, joinCode string, facilitatorCode string, teamID string, voteTimer thunderdome.PokerVoteTimer) error
	// GetFacilitatorCode retrieves the facilitator code for a Planning Poker game
	GetFacilitatorCode(pokerID string) (string, error)
	// GetStories retrieves the stories of a Planning Poker game, with only the given user's votes while they are hidden
	GetStories(pokerID string, userID string) []*thunderdome.Story
	// GetGameByID retrieves a Planning Poker game by its ID
	GetGameByID(pokerID string, userID string) (*thunderdome.Poker, error)
	// ConfirmFacilitator confirms a user as a facilitator for a Planning Poker game
	ConfirmFacilitator(pokerID string, userID string) error
	// GetUserActiveStatus retrieves the active status of a user in a Planning Poker game
	GetUserActiveStatus(pokerID string, userID string) error
	// AddUser adds a user to a Planning Poker game
	AddUser(pokerID string, userID string) ([]*thunderdome.PokerUser, error)
	// RetreatUser sets a user as inactive in a Planning Poker game
	RetreatUser(pokerID string, userID string) []*thunderdome.PokerUser
	// AbandonGame sets a user as abandoned in a Planning Poker game
	AbandonGame(pokerID string, userID string) ([]*thunderdome.PokerUser, error)
	// AddFacilitator adds a facilitator to a Planning Poker game
	AddFacilitator(pokerID string, userID string) ([]string, error)
	// RemoveFacilitator removes a facilitator from a Planning Poker game
	RemoveFacilitator(pokerID string, userID string) ([]string, error)
	// ToggleSpectator toggles a user's spectator status in a Planning Poker game
	ToggleSpectator(pokerID string, userID string, spectator bool) ([]*thunderdome.PokerUser, error)
	// ConfirmTeamChange returns an error unless the user may move the game to the team
	ConfirmTeamChange(pokerID string, userID string, teamID string) error
	// DeleteGame deletes a Planning Poker game
	DeleteGame(pokerID string) error
	// CreateStoryboardStory creates a story imported from a storyboard, linked to that one's work item
	CreateStoryboardStory(ctx context.Context, pokerID string, storyboardStoryID string, userID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// CreateStory creates a new story in a Planning Poker game
	// AddImportedStories adds stories of issues the server fetched, recording where each came from
	AddImportedStories(ctx context.Context, pokerID string, userID string, stories []thunderdome.ImportedStory) error
	CreateStory(pokerID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// ActivateStoryVoting activates voting for a story in a Planning Poker game
	ActivateStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// SetVote sets a user's vote for a story, allUsersVoted is only true when the game auto finishes voting
	SetVote(pokerID string, userID string, storyID string, voteValue string) (stories []*thunderdome.Story, allUsersVoted bool, err error)
	// SetVoteComment gives a user's vote on a story a reason, or clears it with an empty one
	SetVoteComment(pokerID string, userID string, storyID string, comment string) ([]*thunderdome.Story, error)
	// SetStoryNotes saves the discussion notes of a story
	SetStoryNotes(pokerID string, storyID string, notes string) ([]*thunderdome.Story, error)
	// SetStoryNeedsInfo marks a story as needing more information, with a note on what is missing
	SetStoryNeedsInfo(pokerID string, storyID string, needsInfo bool, note string) ([]*thunderdome.Story, error)
	// SetFinalRationale saves why a story was given its points
	SetFinalRationale(pokerID string, storyID string, rationale string) ([]*thunderdome.Story, error)
	// RetractVote retracts a user's vote for a story in a Planning Poker game
	RetractVote(pokerID string, userID string, storyID string) ([]*thunderdome.Story, error)
	// EndStoryVoting ends voting for a story in a Planning Poker game
	EndStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// ExtendVoteTime gives live voting on the open story more time
	ExtendVoteTime(pokerID string, storyID string, seconds int) ([]*thunderdome.Story, error)
	// VoteTimeExpired reports whether voting on the story should now finish because its time ran out
	VoteTimeExpired(pokerID string, storyID string) (bool, error)
	// SkipStory skips a story in a Planning Poker game
	SkipStory(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// UpdateStory updates an existing story in a Planning Poker game
	UpdateStory(pokerID string, storyID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// DeleteStory deletes a story from a Planning Poker game
	DeleteStory(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// ArrangeStory sets the position of the story relative to the story it's being placed before
	ArrangeStory(pokerID string, storyID string, beforeStoryID string) ([]*thunderdome.Story, error)
	// FinalizeStory finalizes the points for a story in a Planning Poker game
	FinalizeStory(pokerID string, storyID string, points string) ([]*thunderdome.Story, error)
	// OpenAsyncVoting opens an async Planning Poker game for voting from setup or review
	OpenAsyncVoting(ctx context.Context, pokerID string, deadline *time.Time) error
	// CloseAsyncVoting closes async voting and moves the game to review
	CloseAsyncVoting(ctx context.Context, pokerID string) error
	// UpdateVotingDeadline sets or removes the deadline of an async game that is voting
	UpdateVotingDeadline(ctx context.Context, pokerID string, deadline *time.Time) error
	// SetAffinityPhase moves an affinity game on to sorting or review, or back a step
	SetAffinityPhase(ctx context.Context, pokerID string, phase string) error
	// CheckAffinityMove returns why the user can't move the card now, or else whether the game hides who does
	CheckAffinityMove(ctx context.Context, pokerID string, userID string, storyID string) (hideIdentity bool, err error)
	// MoveAffinityCard puts a card in a column, or back among the unsized with an empty one
	MoveAffinityCard(ctx context.Context, pokerID string, userID string, storyID string, column string) (*thunderdome.AffinityCard, error)
	// ConfirmAffinityEstimates points every story from its column and returns the estimates to send on
	ConfirmAffinityEstimates(ctx context.Context, pokerID string) ([]thunderdome.AffinityEstimate, error)
	// SetAffinityStyle switches a game in setup or sorting between free sorting and turn taking
	SetAffinityStyle(ctx context.Context, pokerID string, style string) (*thunderdome.AffinityTurn, error)
	// PassAffinityTurn gives up the user's turn
	PassAffinityTurn(ctx context.Context, pokerID string, userID string) (*thunderdome.AffinityTurn, error)
	// SkipAffinityTurn moves the turn on for the facilitator
	SkipAffinityTurn(ctx context.Context, pokerID string, userID string) (*thunderdome.AffinityTurn, error)
	// SyncAffinityTurn moves the turn on when its user can no longer take it, nil for a game not sorting in turns
	SyncAffinityTurn(ctx context.Context, pokerID string) (*thunderdome.AffinityTurn, error)
	// StartAffinityVote opens a voting round on one card of an affinity game in review
	StartAffinityVote(ctx context.Context, pokerID string, storyID string) ([]*thunderdome.Story, error)
	// MoveAffinityVoteCard puts the card that was voted on in a column
	MoveAffinityVoteCard(ctx context.Context, pokerID string, storyID string, column string) (*thunderdome.AffinityCard, error)
	// EndGame ends a Planning Poker game with a specified reason
	EndGame(ctx context.Context, pokerID string, endReason string) (string, time.Time, error)
}

type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

type UserDataSvc interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Service provides battle service
type Service struct {
	config                Config
	logger                *otelzap.Logger
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	validateUserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	UserService           UserDataSvc
	AuthService           AuthDataSvc
	PokerService          PokerDataSvc
	hub                   *wshub.Hub
	cards                 *wshub.Claimer
	items                 workItems
	storyboards           storyboardEstimates
	// estimates is set by EnableEstimatePush
	estimates EstimateQueue
}

// New returns a new battle with websocket hub/client and event handlers
func New(
	config Config, logger *otelzap.Logger,
	validateSessionCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	validateUserCookie func(w http.ResponseWriter, r *http.Request) (string, error),
	userService UserDataSvc, authService AuthDataSvc,
	pokerDataService PokerDataSvc,
) *Service {
	s := &Service{
		config:                config,
		logger:                logger,
		validateSessionCookie: validateSessionCookie,
		validateUserCookie:    validateUserCookie,
		UserService:           userService,
		AuthService:           authService,
		PokerService:          pokerDataService,
	}

	leaders := wshub.Facilitation{
		Event: "leaders_updated", WrongCode: errors.New("INCORRECT_LEADER_CODE"),
		Target: func(value string) (string, error) { return value, nil },
		Add:    func(id string, userID string) (any, error) { return s.PokerService.AddFacilitator(id, userID) },
		Remove: func(id string, userID string) (any, error) { return s.PokerService.RemoveFacilitator(id, userID) },
		Code:   s.PokerService.GetFacilitatorCode,
	}

	s.hub = wshub.NewHub(logger, wshub.RoomType{
		Config: config.Room("poker").ReportingEventErrors(),
		Events: map[string]wshub.Handler{
			"vote":             s.UserVote,
			"retract_vote":     s.UserVoteRetract,
			"become_leader":    leaders.PromoteSelf,
			"spectator_toggle": s.UserSpectatorToggle,
			"abandon_battle":   s.Abandon,
			"card_hold":        s.CardHold,
			"card_release":     s.CardRelease,
			"move_card":        s.CardMove,
			"affinity_pass":    s.AffinityPass,
		},
		FacilitatorEvents: map[string]wshub.Handler{
			"jab_warrior":            s.UserNudge,
			"end_voting":             s.StoryVoteEnd,
			"extend_vote_time":       s.VoteTimeExtend,
			"vote_time_ran_out":      s.VoteTimeout,
			"start_async_voting":     s.AsyncVotingStart,
			"end_async_voting":       s.AsyncVotingEnd,
			"update_voting_deadline": s.VotingDeadlineUpdate,
			"affinity_phase":         s.AffinityPhase,
			"affinity_confirm":       s.AffinityConfirm,
			"affinity_style":         s.AffinityStyle,
			"affinity_skip":          s.AffinitySkip,
			"affinity_vote":          s.AffinityVote,
			"affinity_vote_column":   s.AffinityVoteColumn,
			"add_plan":               s.StoryAdd,
			"add_work_items":         s.StoryAddFromWorkItems,
			"revise_plan":            s.StoryRevise,
			"story_notes":            s.StoryNotes,
			"story_rationale":        s.StoryRationale,
			"story_needs_info":       s.StoryNeedsInfo,
			"burn_plan":              s.StoryDelete,
			"story_arrange":          s.StoryArrange,
			"activate_plan":          s.StoryActivate,
			"skip_plan":              s.StorySkip,
			"finalize_plan":          s.StoryFinalize,
			"promote_leader":         leaders.Promote,
			"demote_leader":          leaders.Demote,
			"revise_battle":          s.Revise,
			"end_game":               s.EndGame,
			"concede_battle":         s.Delete,
		},
		ConfirmFacilitator: s.PokerService.ConfirmFacilitator,
		RetreatUser:        s.RetreatUser,
		RequireParticipant: config.RequireParticipant,
	})

	s.cards = s.hub.Claimer(thunderdome.ErrPokerCardHeld, nil)

	go s.hub.Run()

	return s
}

// identity says who is connecting to a game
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
