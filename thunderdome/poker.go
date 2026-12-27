package thunderdome

import (
	"errors"
	"time"
)

// ErrPokerVoteRejected is returned when voting isn't open on the story or the value isn't allowed by the game
var ErrPokerVoteRejected = errors.New("VOTE_REJECTED")

// ErrPokerPhaseInvalid is returned when an action isn't available in the game's voting mode or phase
var ErrPokerPhaseInvalid = errors.New("INVALID_VOTING_PHASE")

// ErrPokerDeadlineInvalid is returned when a voting deadline isn't in the future
var ErrPokerDeadlineInvalid = errors.New("INVALID_VOTING_DEADLINE")

// Limits of the live voting timer
const (
	PokerMaxVoteTimeLimitSec     = 3600
	PokerMaxVoteTimeExtensionSec = 600
)

var (
	// ErrPokerVoteTimeInvalid is returned when a vote time limit or extension is out of range
	ErrPokerVoteTimeInvalid = errors.New("INVALID_VOTE_TIME")
	// ErrPokerVoteNotTimed is returned when the story has no vote timer running
	ErrPokerVoteNotTimed = errors.New("VOTE_NOT_TIMED")
)

// PokerVoteTimer limits how long live voting on each story takes
type PokerVoteTimer struct {
	// VoteTimeLimitSec is 0 when voting isn't timed
	VoteTimeLimitSec int `json:"voteTimeLimitSec"`
	// VoteTimeAutoEnd finishes voting when time runs out, otherwise the facilitator decides
	VoteTimeAutoEnd bool `json:"voteTimeAutoEnd"`
}

// Poker voting modes, in sync games the facilitator opens one story at a time, in async games
// participants vote on every story at their own pace, in affinity games the team sorts every story into size columns
const (
	PokerVotingModeSync     = "sync"
	PokerVotingModeAsync    = "async"
	PokerVotingModeAffinity = "affinity"
)

// Phases of an Affinity Estimation game, which the facilitator moves on
const (
	PokerAffinityPhaseSetup     = "setup"
	PokerAffinityPhaseSorting   = "sorting"
	PokerAffinityPhaseReview    = "review"
	PokerAffinityPhaseConfirmed = "confirmed"
)

// PokerAffinityUnsureColumn is the column for stories the team can't size, every game has it
const PokerAffinityUnsureColumn = "?"

// PokerAffinityContestMoves is how many disagreeing moves make a card contested
const PokerAffinityContestMoves = 2

// PokerAffinityStyleFree lets everyone move cards at once, PokerAffinityStyleTurns one person at a time
const (
	PokerAffinityStyleFree  = "free"
	PokerAffinityStyleTurns = "turns"
)

var (
	// ErrPokerColumnInvalid is returned when a card is moved to a column the game doesn't have
	ErrPokerColumnInvalid = errors.New("INVALID_COLUMN")
	// ErrPokerCardHeld is returned when someone else is moving the card
	ErrPokerCardHeld = errors.New("CARD_HELD")
	// ErrPokerSpectatorMove is returned when someone only watching tries to move a card
	ErrPokerSpectatorMove = errors.New("SPECTATOR_CANNOT_MOVE")
	// ErrPokerFacilitatorMove is returned when only the facilitator may move cards
	ErrPokerFacilitatorMove = errors.New("ONLY_FACILITATOR_CAN_MOVE")
	// ErrPokerNotYourTurn is returned for a move or pass out of turn
	ErrPokerNotYourTurn = errors.New("NOT_YOUR_TURN")
	// ErrPokerVoteOpen is returned for what waits until the vote on a card is done
	ErrPokerVoteOpen = errors.New("VOTE_OPEN")
)

// AffinityCard is where a card is after a move
type AffinityCard struct {
	StoryID string `json:"planId"`
	// Column is the size the card is in, empty while unsized
	Column    string `json:"column"`
	Contested bool   `json:"contested"`
	// MovedBy is empty when the game hides voter identity
	MovedBy string `json:"-"`
	// Turn is who is next when the move used a turn
	Turn *AffinityTurn `json:"turn,omitempty"`
}

// AffinityTurn is how an Affinity Estimation game is being sorted
type AffinityTurn struct {
	Style string `json:"style"`
	// UserID is whose turn it is, empty when sorting is free or nobody can take one
	UserID string `json:"userId"`
	// AllPassed is set once everyone able to take a turn has passed since a card last moved
	AllPassed bool `json:"allPassed"`
	// Seq grows with every change, so one arriving after a newer one can be dropped
	Seq int64 `json:"seq"`
}

// AffinityEstimate is a story's points as confirmed from its column
type AffinityEstimate struct {
	StoryID string
	Points  string
}

// Phases of an async Planning Poker game
const (
	PokerAsyncPhaseSetup  = "setup"
	PokerAsyncPhaseVoting = "voting"
	PokerAsyncPhaseReview = "review"
)

// PokerUser aka user
type PokerUser struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"rank"`
	Avatar       string `json:"avatar"`
	Active       bool   `json:"active"`
	Abandoned    bool   `json:"abandoned"`
	Spectator    bool   `json:"spectator"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
}

// Poker aka arena
type Poker struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Users                []*PokerUser `json:"users"`
	Stories              []*Story     `json:"plans"`
	VotingLocked         bool         `json:"votingLocked"`
	ActiveStoryID        string       `json:"activePlanId"`
	PointValuesAllowed   []string     `json:"pointValuesAllowed"`
	AutoFinishVoting     bool         `json:"autoFinishVoting"`
	Facilitators         []string     `json:"leaders"`
	PointAverageRounding string       `json:"pointAverageRounding"`
	HideVoterIdentity    bool         `json:"hideVoterIdentity"`
	VotingMode           string       `json:"votingMode"`
	AsyncPhase           *string      `json:"asyncPhase,omitempty"`
	AffinityPhase        *string      `json:"affinityPhase,omitempty"`
	// AffinityConfirmed is set once an affinity game's estimates have been confirmed, even when reopened since
	AffinityConfirmed bool `json:"affinityConfirmed,omitempty"`
	// AffinityTurn is set for affinity games
	AffinityTurn      *AffinityTurn    `json:"affinityTurn,omitempty"`
	VotingDeadline    *time.Time       `json:"votingDeadline,omitempty"`
	JoinCode          string           `json:"joinCode"`
	FacilitatorCode   string           `json:"leaderCode,omitempty"`
	TeamID            string           `json:"teamId"`
	TeamName          string           `json:"teamName"`
	EstimationScaleID string           `json:"estimationScaleId"`
	EstimationScale   *EstimationScale `json:"estimationScale,omitempty"`
	EndTime           *time.Time       `json:"endTime"`
	EndReason         *string          `json:"endReason,omitempty"`
	CreatedDate       time.Time        `json:"createdDate"`
	UpdatedDate       time.Time        `json:"updatedDate"`
	PokerVoteTimer
}

// Vote structure
type Vote struct {
	UserID    string `json:"warriorId"`
	VoteValue string `json:"vote"`
	// Comment is the voter's reason, kept from others until the votes are revealed
	Comment string `json:"comment,omitempty"`
}

// StoryRound is an earlier round of voting on a story, kept when voting restarts
type StoryRound struct {
	Round         int       `json:"round"`
	Votes         []*Vote   `json:"votes"`
	VoteStartTime time.Time `json:"voteStartTime"`
	VoteEndTime   time.Time `json:"voteEndTime"`
}

// Story aka Story structure
type Story struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Type               string    `json:"type"`
	ReferenceID        string    `json:"referenceId"`
	Link               string    `json:"link"`
	Description        string    `json:"description"`
	AcceptanceCriteria string    `json:"acceptanceCriteria"`
	Priority           int32     `json:"priority"`
	Votes              []*Vote   `json:"votes"`
	Points             string    `json:"points"`
	Active             bool      `json:"active"`
	Skipped            bool      `json:"skipped"`
	VoteStartTime      time.Time `json:"voteStartTime"`
	VoteEndTime        time.Time `json:"voteEndTime"`
	Position           int32     `json:"position"`
	// VoteTimeExtensionSec is the time added to the vote timer since voting started
	VoteTimeExtensionSec int `json:"voteTimeExtensionSec"`
	// PreviousRounds holds the rounds replaced by a revote, oldest first; the current round is Votes
	PreviousRounds []*StoryRound `json:"previousRounds"`
	// Notes are the facilitator's rich text notes on the discussion
	Notes string `json:"notes"`
	// FinalRationale is why the story was given its points
	FinalRationale string `json:"finalRationale"`
	// NeedsInfo marks a story the team can't point yet for want of information
	NeedsInfo bool `json:"needsInfo"`
	// NeedsInfoNote says what is missing
	NeedsInfoNote string `json:"needsInfoNote"`
	// AffinityColumn is the size column the story is in, empty while unsized
	AffinityColumn string `json:"affinityColumn"`
	// Contested marks a story the team kept moving between columns
	Contested bool `json:"contested"`
}

type EstimationScale struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ScaleType      string    `json:"scaleType"`
	Values         []string  `json:"values"`
	CreatedBy      string    `json:"createdBy"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	IsPublic       bool      `json:"isPublic"`
	OrganizationID string    `json:"organizationId"`
	TeamID         string    `json:"teamId"`
	DefaultScale   bool      `json:"defaultScale"`
}

// PokerSettings represents the default settings for a poker session creation
type PokerSettings struct {
	ID                   string    `json:"ID"`
	OrganizationID       *string   `json:"organizationId"`
	DepartmentID         *string   `json:"departmentId"`
	TeamID               *string   `json:"teamId"`
	AutoFinishVoting     bool      `json:"autoFinishVoting"`
	PointAverageRounding string    `json:"pointAverageRounding"`
	HideVoterIdentity    bool      `json:"hideVoterIdentity"`
	VotingMode           string    `json:"votingMode"`
	AffinitySortStyle    string    `json:"affinitySortStyle"`
	EstimationScaleID    *string   `json:"estimationScaleId"`
	JoinCode             string    `json:"joinCode"`
	FacilitatorCode      string    `json:"facilitatorCode"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
	PokerVoteTimer
}

type PokerEndGameEvent struct {
	PokerID   string    `json:"pokerId"`
	EndReason string    `json:"endReason"`
	EndTime   time.Time `json:"endTime"`
}

const (
	// PokerVoteCommentMaxLength is the most characters of a reason given with a vote
	PokerVoteCommentMaxLength = 280
	// PokerFinalRationaleMaxLength is the most characters of the reason a story was given its points
	PokerFinalRationaleMaxLength = 500
	// PokerNeedsInfoNoteMaxLength is the most characters of the note on what a story is missing
	PokerNeedsInfoNoteMaxLength = 140
	// PokerStoryNotesMaxLength is the most characters of a story's discussion notes, as stored
	PokerStoryNotesMaxLength = 20000
)

// ErrPokerTextTooLong is for a reason or notes over their limit
var ErrPokerTextTooLong = errors.New("POKER_TEXT_TOO_LONG")
