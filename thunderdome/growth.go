package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	GrowthActionTitleMaxLength = 200
	GrowthActionNoteMaxLength  = 2000
	// GrowthActionsLimit is the most actions a person's plan in an organization holds, done ones included
	GrowthActionsLimit = 200
)

var (
	ErrGrowthNotFound = errors.New("GROWTH_NOT_FOUND")
	ErrGrowthInvalid  = errors.New("GROWTH_INVALID")
	ErrGrowthReadOnly = errors.New("GROWTH_READ_ONLY")
	ErrGrowthFull     = errors.New("GROWTH_PLAN_FULL")
)

// GrowthOrganization is an organization the person has a growth plan in. CanWrite is false for someone who only looks on.
type GrowthOrganization struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CanWrite bool   `json:"canWrite"`
}

// GrowthPerson is someone whose growth the reader can see
type GrowthPerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GrowthCompetency is a competency with where the person stands
type GrowthCompetency struct {
	Competency
	// Self is their own rating, 0 where not rated
	Self int `json:"self"`
	// Ratings are those of the people who may review them, one each
	Ratings []*GrowthRating `json:"ratings"`
}

// GrowthRating is someone else's rating of the person
type GrowthRating struct {
	// RaterName is empty once their account is deleted
	RaterName string `json:"raterName"`
	Level     int    `json:"level"`
	// Mine is the reader's own
	Mine bool `json:"mine"`
}

// GrowthAction is something on a growth plan
type GrowthAction struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Note           string `json:"note"`
	CompetencyID   string `json:"competencyId"`
	CompetencyName string `json:"competencyName"`
	// SkillID is the catalog skill the action points at, empty without one or while profiles are off
	SkillID   string `json:"skillId"`
	SkillName string `json:"skillName"`
	// Mentors offer to mentor that skill
	Mentors []*SkillMentor `json:"mentors"`
	// DueDate is YYYY-MM-DD, empty without one
	DueDate string `json:"dueDate"`
	// DoneDate is YYYY-MM-DD, empty while open
	DoneDate  string `json:"doneDate"`
	CanDelete bool   `json:"canDelete"`
}

// GrowthProfile is a person's growth as one reader sees it
type GrowthProfile struct {
	UserID   string `json:"userId"`
	UserName string `json:"userName"`
	Own      bool   `json:"own"`
	// CanWrite adds to the plan, and CanRate gives a rating: one's own, or the lead's
	CanWrite     bool                `json:"canWrite"`
	CanRate      bool                `json:"canRate"`
	Competencies []*GrowthCompetency `json:"competencies"`
	Roles        []*CompetencyRole   `json:"roles"`
	Actions      []*GrowthAction     `json:"actions"`
	// Skills are those an action can point at, for those who can add one
	Skills []*SkillChoice `json:"skills"`
}

// GrowthActionInput is an action to add to a plan
type GrowthActionInput struct {
	Title        string
	Note         string
	CompetencyID string
	SkillID      string
	DueDate      string
}

// Normalize trims the input and checks it
func (a *GrowthActionInput) Normalize() error {
	clean := func(s string) string {
		return strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), ""))
	}
	a.Title, a.Note = clean(a.Title), clean(a.Note)
	if a.Title == "" || utf8.RuneCountInString(a.Title) > GrowthActionTitleMaxLength ||
		utf8.RuneCountInString(a.Note) > GrowthActionNoteMaxLength {
		return ErrGrowthInvalid
	}
	if a.CompetencyID != "" && uuid.Validate(a.CompetencyID) != nil {
		return ErrGrowthInvalid
	}
	if a.SkillID != "" && uuid.Validate(a.SkillID) != nil {
		return ErrGrowthInvalid
	}
	if a.DueDate != "" {
		if _, err := time.Parse(time.DateOnly, a.DueDate); err != nil {
			return ErrGrowthInvalid
		}
	}

	return nil
}
