package thunderdome

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// RetroMaxPhaseExtensionMin is the most time a facilitator can add to a retro phase at once
const RetroMaxPhaseExtensionMin = 59

// RetroMaxPhaseTimeLimitMin is the longest a retro phase can be timed for
const RetroMaxPhaseTimeLimitMin = 59

var (
	// ErrRetroPhaseNotTimed is returned when adding time to a phase without a running time limit
	ErrRetroPhaseNotTimed = errors.New("RETRO_PHASE_NOT_TIMED")
	// ErrRetroInvalidPhaseExtension is returned when the added time is out of range
	ErrRetroInvalidPhaseExtension = errors.New("INVALID_RETRO_PHASE_EXTENSION")
	// ErrRetroInvalidPhase is returned when a phase change names a phase the retro doesn't have
	ErrRetroInvalidPhase = errors.New("INVALID_RETRO_PHASE")
	// ErrRetroPhaseAlreadyChanged is returned when an automatic advance finds the retro already moved on
	ErrRetroPhaseAlreadyChanged = errors.New("RETRO_PHASE_ALREADY_CHANGED")
	// ErrRetroItemLocked is returned when someone else is in the middle of moving the item
	ErrRetroItemLocked = errors.New("RETRO_ITEM_LOCKED")
	// ErrRetroGroupLocked is returned when someone else is in the middle of renaming the group
	ErrRetroGroupLocked = errors.New("RETRO_GROUP_LOCKED")
	// ErrRetroItemNotAllowed is returned when the user may not edit or delete the retro item in the current phase
	ErrRetroItemNotAllowed = errors.New("RETRO_ITEM_NOT_ALLOWED")
	// ErrRetroGroupNotDiscussable is returned when the group is not one of the retro's or the retro is not discussing
	ErrRetroGroupNotDiscussable = errors.New("RETRO_GROUP_NOT_DISCUSSABLE")
	// ErrRetroActionDueDateInvalid is returned when an action item's due date is not a YYYY-MM-DD date
	ErrRetroActionDueDateInvalid = errors.New("RETRO_ACTION_DUE_DATE_INVALID")
	// ErrRetroActionGroupInvalid is returned when an action item names a group that is not one of the retro's
	ErrRetroActionGroupInvalid = errors.New("RETRO_ACTION_GROUP_INVALID")
	// ErrRetroRotiInvalid is returned when a ROTI score is outside the scale
	ErrRetroRotiInvalid = errors.New("RETRO_ROTI_INVALID")
	// ErrRetroIcebreakerInvalid is returned when an icebreaker question is not one of the bank
	ErrRetroIcebreakerInvalid = errors.New("RETRO_ICEBREAKER_INVALID")
	// ErrRetroGroupInvalid is returned when grouping names a group that is not one of the retro's, or has nothing to do
	ErrRetroGroupInvalid = errors.New("RETRO_GROUP_INVALID")
	// ErrRetroPhaseLocked is returned when an action is refused because the retro is not in the phase it belongs to
	ErrRetroPhaseLocked = errors.New("RETRO_PHASE_LOCKED")
	// ErrRetroItemInvalid is returned when a retro item has no content
	ErrRetroItemInvalid = errors.New("RETRO_ITEM_INVALID")
	// ErrRetroInvalidPhaseTimeLimit is returned when a phase time limit is out of range
	ErrRetroInvalidPhaseTimeLimit = errors.New("INVALID_RETRO_PHASE_TIME_LIMIT")
	// ErrRetroVoteLimitExceeded is returned when a vote would go over the retro's vote limit
	ErrRetroVoteLimitExceeded = errors.New("RETRO_VOTE_LIMIT_EXCEEDED")
	// ErrRetroVoteAlreadyCast is returned when voting twice for a group without cumulative voting
	ErrRetroVoteAlreadyCast = errors.New("RETRO_VOTE_ALREADY_CAST")
	// ErrRetroVotePhaseNotActive is returned when voting outside the vote phase
	ErrRetroVotePhaseNotActive = errors.New("RETRO_VOTE_PHASE_NOT_ACTIVE")
	// ErrRetroVoteUnauthorized is returned when a user who isn't an active participant tries to vote
	ErrRetroVoteUnauthorized = errors.New("RETRO_VOTE_UNAUTHORIZED")
)

// RetroPhases are the phases of a retro in the order it normally moves through them
var RetroPhases = []string{"intro", "brainstorm", "group", "vote", "discuss", "action", "completed"}

// PhaseBefore is the phase a retro is in before the phase, which differs for retros that skip the discussion
func PhaseBefore(phase string, discussion bool) string {
	idx := slices.Index(RetroPhases, phase)
	if idx < 1 {
		return ""
	}
	if phase == "action" && !discussion {
		return "vote"
	}

	return RetroPhases[idx-1]
}

// IsRetroPhase reports whether phase is one of the retro phases
func IsRetroPhase(phase string) bool {
	return slices.Contains(RetroPhases, phase)
}

// Color is a color legend
type Color struct {
	Color  string `json:"color"`
	Legend string `json:"legend"`
}

// RetroUser aka user
type RetroUser struct {
	// MemberDisabled is set while the person is disabled where the session belongs
	MemberDisabled bool   `json:"memberDisabled,omitempty"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Active         bool   `json:"active"`
	Avatar         string `json:"avatar"`
	GravatarHash   string `json:"gravatarHash"`
	PictureURL     string `json:"pictureUrl"`
}

// Retro A story mapping board
type Retro struct {
	ID           string         `json:"id" db:"id"`
	OwnerID      string         `json:"ownerId" db:"owner_id"`
	Name         string         `json:"name" db:"name"`
	TemplateID   string         `json:"template_id" db:"template_id"`
	Users        []*RetroUser   `json:"users"`
	Groups       []*RetroGroup  `json:"groups"`
	Items        []*RetroItem   `json:"items"`
	ActionItems  []*RetroAction `json:"actionItems"`
	Votes        []*RetroVote   `json:"votes"`
	TagOptions   []string       `json:"tagOptions"`
	ReadyUsers   []string       `json:"readyUsers"`
	Facilitators []string       `json:"facilitators"`
	Phase        string         `json:"phase" db:"phase"`
	// PhaseTimeLimitMin is the brainstorm limit, kept for integrations that read it before PhaseTimeLimits existed
	PhaseTimeLimitMin     int              `json:"phase_time_limit_min"`
	PhaseTimeLimits       RetroPhaseLimits `json:"phaseTimeLimits"`
	PhaseTimeStart        time.Time        `json:"phase_time_start" db:"phase_time_start"`
	PhaseAutoAdvance      bool             `json:"phase_auto_advance" db:"phase_auto_advance"`
	JoinCode              string           `json:"joinCode" db:"join_code"`
	FacilitatorCode       string           `json:"facilitatorCode" db:"facilitator_code"`
	MaxVotes              int              `json:"maxVotes" db:"max_votes"`
	BrainstormVisibility  string           `json:"brainstormVisibility" db:"brainstorm_visibility"`
	AllowCumulativeVoting bool             `json:"allowCumulativeVoting" db:"allow_cumulative_voting"`
	HideVotesDuringVoting bool             `json:"hideVotesDuringVoting" db:"hide_votes_during_voting"`
	DiscussionPhase       bool             `json:"discussionPhase" db:"discussion_phase"`
	// FocusGroupID is the group everyone looks at while discussing, empty when none is
	FocusGroupID   string        `json:"focusGroupId" db:"focus_group_id"`
	AnonymousItems bool          `json:"anonymousItems" db:"anonymous_items"`
	Template       RetroTemplate `json:"template"`
	TeamID         string        `json:"teamId" db:"team_id"`
	TeamName       string        `json:"teamName"`
	// SprintID and SprintName are only told in a project's list of retros, whose readers have access to the project
	SprintID   string `json:"sprintId,omitempty"`
	SprintName string `json:"sprintName,omitempty"`
	// Roti is how worthwhile the team found the retro, shown once it is completed
	Roti        RetroRoti `json:"roti"`
	CreatedDate string    `json:"createdDate" db:"created_date"`
	UpdatedDate string    `json:"updatedDate" db:"updated_date"`
	// CanModerateComments is sent only to the person joining, telling them they may edit and delete anyone's
	// comments
	CanModerateComments bool `json:"canModerateComments,omitempty"`
}

// RetroItem can be a pro (went well/worked), con (needs improvement), or a question
type RetroItem struct {
	ID        string               `json:"id" db:"id"`
	UserID    string               `json:"userId" db:"user_id"`
	GroupID   string               `json:"groupId" db:"group_id"`
	Content   string               `json:"content" db:"content"`
	Type      string               `json:"type" db:"type"`
	Tags      []string             `json:"tags" db:"tags"`
	Comments  []*RetroItemComment  `json:"comments"`
	Reactions []*RetroItemReaction `json:"reactions"`
}

// RetroGroupMove is how the groups stand after a card was moved to another. A group is made when a card is moved
// to a new one, and one left without cards is removed, in which case GroupsChanged is set.
type RetroGroupMove struct {
	Item          RetroItem
	Groups        []*RetroGroup
	GroupsChanged bool
}

// RetroGroup is a grouping of retro items
type RetroGroup struct {
	ID   string `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	// Discussed is whether the team has talked it through in the discussion phase
	Discussed bool `json:"discussed" db:"discussed"`
}

// RetroAction is an action the team can take based on retro feedback
type RetroAction struct {
	RetroID string `json:"retroId,omitempty"`
	// SprintReviewID and FeedbackID are set instead of RetroID for an action item made in a Sprint Review
	SprintReviewID string `json:"sprintReviewId,omitempty"`
	FeedbackID     string `json:"feedbackId,omitempty"`
	TeamID         string `json:"teamId,omitempty"`
	TeamName       string `json:"teamName,omitempty"`
	ID             string `json:"id" db:"id"`
	Content        string `json:"content" db:"content"`
	Completed      bool   `json:"completed" db:"completed"`
	// DueDate is a YYYY-MM-DD date, empty when the action has none
	DueDate string `json:"dueDate"`
	// GroupID and GroupName are the group of feedback the action came out of, empty when it came from none
	GroupID   string                `json:"groupId"`
	GroupName string                `json:"groupName"`
	Comments  []*RetroActionComment `json:"comments"`
	Assignees []*User               `json:"assignees"`
}

// RetroActionComment A retro action comment by a user
type RetroActionComment struct {
	ID          string                        `json:"id"`
	ActionID    string                        `json:"action_id"`
	ParentID    *string                       `json:"parent_id"`
	UserID      string                        `json:"user_id"`
	Comment     string                        `json:"comment"`
	CreateDate  string                        `json:"created_date"`
	UpdatedDate string                        `json:"updated_date"`
	Reactions   []*RetroActionCommentReaction `json:"reactions"`
}

// RetroActionCommentReaction A user's emoji reaction to a retro action comment
type RetroActionCommentReaction struct {
	ID          string `json:"id"`
	CommentID   string `json:"comment_id"`
	UserID      string `json:"user_id"`
	Reaction    string `json:"reaction"`
	CreateDate  string `json:"created_date"`
	UpdatedDate string `json:"updated_date"`
}

// RetroItemComment A retro item comment by a user
type RetroItemComment struct {
	ID          string                      `json:"id"`
	ItemID      string                      `json:"item_id"`
	ParentID    *string                     `json:"parent_id"`
	UserID      string                      `json:"user_id"`
	Comment     string                      `json:"comment"`
	CreateDate  string                      `json:"created_date"`
	UpdatedDate string                      `json:"updated_date"`
	Reactions   []*RetroItemCommentReaction `json:"reactions"`
}

// RetroItemCommentReaction A user's emoji reaction to a retro item comment
type RetroItemCommentReaction struct {
	ID          string `json:"id"`
	CommentID   string `json:"comment_id"`
	UserID      string `json:"user_id"`
	Reaction    string `json:"reaction"`
	CreateDate  string `json:"created_date"`
	UpdatedDate string `json:"updated_date"`
}

type RetroItemReaction struct {
	ID          string `json:"id"`
	ItemID      string `json:"item_id"`
	UserID      string `json:"user_id"`
	Reaction    string `json:"reaction"`
	CreateDate  string `json:"created_date"`
	UpdatedDate string `json:"updated_date"`
}

// RetroVote is a users vote toward a retro item group
type RetroVote struct {
	UserID  string `json:"userId" db:"user_id"`
	GroupID string `json:"groupId" db:"group_id"`
	Count   int    `json:"count" db:"vote_count"`
}

// RetroSettings represents the settings for a retro session
type RetroSettings struct {
	ID                   string  `json:"id"`
	OrganizationID       *string `json:"organizationId"`
	DepartmentID         *string `json:"departmentId"`
	TeamID               *string `json:"teamId"`
	MaxVotes             int16   `json:"maxVotes"`
	AllowMultipleVotes   bool    `json:"allowMultipleVotes"`
	BrainstormVisibility string  `json:"brainstormVisibility"`
	// PhaseTimeLimit is the brainstorm limit, kept for integrations that read it before PhaseTimeLimits existed
	PhaseTimeLimit        int16            `json:"phaseTimeLimit"`
	PhaseTimeLimits       RetroPhaseLimits `json:"phaseTimeLimits"`
	PhaseAutoAdvance      bool             `json:"phaseAutoAdvance"`
	AllowCumulativeVoting bool             `json:"allowCumulativeVoting"`
	AnonymousItems        bool             `json:"anonymousItems"`
	DiscussionPhase       bool             `json:"discussionPhase"`
	SkipPrimeDirective    bool             `json:"skipPrimeDirective"`
	TemplateID            *string          `json:"templateId"`
	JoinCode              string           `json:"joinCode"`
	FacilitatorCode       string           `json:"facilitatorCode"`
	CreatedAt             time.Time        `json:"createdAt"`
	UpdatedAt             time.Time        `json:"updatedAt"`
}

// RetroFlowSettings are the per phase time limits and cumulative voting, set when a retro is created or edited
type RetroFlowSettings struct {
	PhaseLimits RetroPhaseLimits
	// AllowCumulativeVoting only applies when editing a retro and is left as is when nil
	AllowCumulativeVoting *bool
	// AnonymousItems is left as is when nil when editing, a retro is created anonymous unless it says otherwise
	AnonymousItems *bool
	// DiscussionPhase is left as is when nil when editing, a retro is created with one unless it says otherwise
	DiscussionPhase *bool
}

// RetroPhaseLimits is the minutes each timed phase may take, 0 is untimed. It is stored as one JSON column.
type RetroPhaseLimits struct {
	Brainstorm int `json:"brainstorm" validate:"min=0,max=59"`
	Group      int `json:"group" validate:"min=0,max=59"`
	Vote       int `json:"vote" validate:"min=0,max=59"`
	// Discuss is the minutes given to each group in the discussion
	Discuss int `json:"discuss" validate:"min=0,max=59"`
	Action  int `json:"action" validate:"min=0,max=59"`
}

// ForPhase is the minutes the phase may take, 0 when it is untimed
func (l RetroPhaseLimits) ForPhase(phase string) int {
	switch phase {
	case "brainstorm":
		return l.Brainstorm
	case "group":
		return l.Group
	case "vote":
		return l.Vote
	case "discuss":
		return l.Discuss
	case "action":
		return l.Action
	}

	return 0
}

// Valid reports whether every limit is within what a phase can be timed for
func (l RetroPhaseLimits) Valid() bool {
	for _, limit := range []int{l.Brainstorm, l.Group, l.Vote, l.Discuss, l.Action} {
		if limit < 0 || limit > RetroMaxPhaseTimeLimitMin {
			return false
		}
	}

	return true
}

// Value stores the limits as JSON
func (l RetroPhaseLimits) Value() (driver.Value, error) {
	b, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}

	return string(b), nil
}

// Scan reads the limits from JSON, a missing column leaves every phase untimed
func (l *RetroPhaseLimits) Scan(src any) error {
	*l = RetroPhaseLimits{}
	switch v := src.(type) {
	case nil:
		return nil
	case []byte:
		return json.Unmarshal(v, l)
	case string:
		return json.Unmarshal([]byte(v), l)
	}

	return fmt.Errorf("retro phase limits: unsupported type %T", src)
}

// LimitsOrLegacy picks the limits a request sent. Integrations written before the limits were an object only know
// the brainstorm minutes, so when the object is left out those become the brainstorm limit.
func LimitsOrLegacy(limits *RetroPhaseLimits, legacyBrainstormMin int) RetroPhaseLimits {
	if limits != nil {
		return *limits
	}

	return RetroPhaseLimits{Brainstorm: legacyBrainstormMin}
}

// limitsScanner hands the scanned limits to whichever struct holds them
type limitsScanner func(RetroPhaseLimits)

// Scan implements sql.Scanner
func (f limitsScanner) Scan(src any) error {
	var l RetroPhaseLimits
	if err := l.Scan(src); err != nil {
		return err
	}
	f(l)

	return nil
}

// LimitsDest is where a query scans the phase_time_limits column of the settings
func (s *RetroSettings) LimitsDest() sql.Scanner {
	return limitsScanner(func(l RetroPhaseLimits) {
		s.PhaseTimeLimits = l
		s.PhaseTimeLimit = int16(l.Brainstorm)
	})
}

// LimitsDest is where a query scans the phase_time_limits column of the retro
func (r *Retro) LimitsDest() sql.Scanner {
	return limitsScanner(func(l RetroPhaseLimits) {
		r.PhaseTimeLimits = l
		r.PhaseTimeLimitMin = l.Brainstorm
	})
}

// PhaseTimeLimit is the minutes the current phase may take, 0 when untimed
func (r *Retro) PhaseTimeLimit() int {
	return r.PhaseTimeLimits.ForPhase(r.Phase)
}

// RetroPhaseGuard is what the server needs to know to allow a retro action
type RetroPhaseGuard struct {
	Phase         string
	IsFacilitator bool
}

// Anonymous is whether the settings make items anonymous, which a new retro is unless it says otherwise
func (f RetroFlowSettings) Anonymous() bool {
	return f.AnonymousItems == nil || *f.AnonymousItems
}

// Discussion is whether the settings give the retro a discussion phase, which a new retro has unless it says otherwise
func (f RetroFlowSettings) Discussion() bool {
	return f.DiscussionPhase == nil || *f.DiscussionPhase
}

// RetroActionDueDateLayout is how an action item's due date is written
const RetroActionDueDateLayout = "2006-01-02"

// ParseRetroActionDueDate trims a due date and checks it is a real YYYY-MM-DD date, empty meaning no due date
func ParseRetroActionDueDate(dueDate string) (string, error) {
	dueDate = strings.TrimSpace(dueDate)
	if dueDate == "" {
		return "", nil
	}
	parsed, err := time.Parse(RetroActionDueDateLayout, dueDate)
	if err != nil {
		return "", ErrRetroActionDueDateInvalid
	}

	return parsed.Format(RetroActionDueDateLayout), nil
}

// The ROTI (return on time invested) scale, a score of 1 means the time was not worth it and 5 means very much so
const (
	RetroRotiMinScore = 1
	RetroRotiMaxScore = 5
)

// RetroRoti is what the team scored the retro. Scores are not tied to people: Counts holds how many gave each score
// from 1 up, and Mine the score of the person it is sent to, 0 when they gave none.
type RetroRoti struct {
	Counts []int `json:"counts"`
	Mine   int   `json:"mine"`
}

// RetroIcebreakerCount is how many icebreaker questions the interface has, in its translations as retroIcebreaker0 on
const RetroIcebreakerCount = 24
