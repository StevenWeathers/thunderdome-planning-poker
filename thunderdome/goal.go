package thunderdome

import (
	"errors"
	"slices"
)

// Who besides a person and those they report to can see a goal of theirs
const (
	GoalVisibleToLeads        = "leads"
	GoalVisibleToTeam         = "team"
	GoalVisibleToOrganization = "organization"
)

var goalVisibilities = []string{GoalVisibleToLeads, GoalVisibleToTeam, GoalVisibleToOrganization}

// GoalMaximum is the most personal goals someone keeps in one organization
const GoalMaximum = 100

var (
	// ErrGoalNotFound is no such goal, or one the person asking can't see
	ErrGoalNotFound = errors.New("GOAL_NOT_FOUND")
	// ErrGoalInvalid is a goal or key result that can't be saved as given
	ErrGoalInvalid = errors.New("GOAL_INVALID")
	// ErrGoalUnavailable is an organization the person can't keep goals in
	ErrGoalUnavailable = errors.New("GOAL_UNAVAILABLE")
	// ErrGoalFull is more goals or key results than are allowed
	ErrGoalFull = errors.New("GOAL_FULL")
	// ErrGoalRollUp is an objective a goal can't newly roll up to
	ErrGoalRollUp = errors.New("GOAL_ROLL_UP_UNAVAILABLE")
)

// Goal is a person's own objective in an organization
type Goal struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	UserID         string `json:"userId"`
	UserName       string `json:"userName"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	// ObjectiveID and ObjectiveTitle are what it rolls up to, empty where the reader can't open that
	ObjectiveID    string `json:"objectiveId"`
	ObjectiveTitle string `json:"objectiveTitle"`
	PeriodKind     string `json:"periodKind"`
	PeriodStart    string `json:"periodStart"`
	PeriodEnd      string `json:"periodEnd"`
	Status         string `json:"status"`
	StatusNote     string `json:"statusNote"`
	Visibility     string `json:"visibility"`
	// Progress is the average of its key results, 0 to 1
	Progress float64 `json:"progress"`
	// CanEdit is true for the person whose goal it is
	CanEdit bool `json:"canEdit"`
}

// GoalDetail is a goal with what it is measured by and its check-ins, the latest first
type GoalDetail struct {
	Goal
	KeyResults []*ObjectiveKeyResult `json:"keyResults"`
	Updates    []ObjectiveUpdate     `json:"updates"`
}

// GoalOrganization is an organization the person can keep goals in
type GoalOrganization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// CanWrite is false for someone who only looks on, who still sees the goals they have
	CanWrite bool `json:"canWrite"`
}

// GoalObjective is an objective a goal can roll up to
type GoalObjective struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	ScopeName string `json:"scopeName"`
	// TeamID is set for a team's objective, whose own subscription then counts
	TeamID string `json:"teamId,omitempty"`
}

// GoalInput holds the values a goal is created or replaced with
type GoalInput struct {
	ObjectiveInput
	// ObjectiveID is the objective it rolls up to, empty for none
	ObjectiveID string
	Visibility  string
}

// Normalize tidies and validates the input
func (i *GoalInput) Normalize() error {
	if i.Visibility == "" {
		i.Visibility = GoalVisibleToLeads
	}
	if err := i.ObjectiveInput.Normalize(); err != nil || !slices.Contains(goalVisibilities, i.Visibility) {
		return ErrGoalInvalid
	}

	return nil
}
