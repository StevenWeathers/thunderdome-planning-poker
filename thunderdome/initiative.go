package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// InitiativeTitleMaxLength is the longest initiative title
	InitiativeTitleMaxLength = 200
	// InitiativeDescriptionMaxLength is the longest initiative description
	InitiativeDescriptionMaxLength = 4000
	// InitiativeMaxItems is the most epics and work items one initiative groups
	InitiativeMaxItems = 200
	// InitiativeCandidatesLimit is the most things offered to add to an initiative
	InitiativeCandidatesLimit = 20
	// InitiativeSearchMaxLength is the longest text to find what to add by
	InitiativeSearchMaxLength = 100
)

// How far along an initiative is, said by its owner. Done is also set by hand.
const (
	InitiativeStatusPlanned  = "planned"
	InitiativeStatusOnTrack  = "on_track"
	InitiativeStatusAtRisk   = "at_risk"
	InitiativeStatusOffTrack = "off_track"
	InitiativeStatusDone     = "done"
)

// InitiativeStatuses are the statuses of an initiative
var InitiativeStatuses = []string{
	InitiativeStatusPlanned, InitiativeStatusOnTrack, InitiativeStatusAtRisk, InitiativeStatusOffTrack,
	InitiativeStatusDone,
}

var (
	// ErrInitiativeNotFound is returned when the owner has no such initiative, or item or team on it
	ErrInitiativeNotFound = errors.New("INITIATIVE_NOT_FOUND")
	// ErrInitiativeInvalid is returned when an initiative field is missing, too long or out of order, or its owner
	// can't be used
	ErrInitiativeInvalid = errors.New("INITIATIVE_INVALID")
	// ErrInitiativeItemInvalid is returned when the work to add isn't there, the person can't open it, or it isn't in
	// what the owner has
	ErrInitiativeItemInvalid = errors.New("INITIATIVE_ITEM_INVALID")
	// ErrInitiativeItemsFull is returned when an initiative groups as much work as it may
	ErrInitiativeItemsFull = errors.New("INITIATIVE_ITEMS_FULL")
	// ErrInitiativeTeamInvalid is returned when the team to place work in isn't one of the owner's that the person can
	// open
	ErrInitiativeTeamInvalid = errors.New("INITIATIVE_TEAM_INVALID")
)

// InitiativeScope names what owns an initiative, one of its IDs is set
type InitiativeScope = ObjectiveScope

// Initiative is an effort of a team, department or organization that groups work from several projects
type Initiative struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// OwnerID and OwnerName are the person accountable for it, empty when nobody is
	OwnerID   string `json:"ownerId,omitempty"`
	OwnerName string `json:"ownerName,omitempty"`
	// StartDate and EndDate are YYYY-MM-DD
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Status    string `json:"status"`
	// WorkTotal and WorkDone count the work it groups, all of it whether or not the viewer can open it, an epic
	// standing for the work under it
	WorkTotal int `json:"workTotal"`
	WorkDone  int `json:"workDone"`
	// Progress is the share of that work that is done, 0 to 1
	Progress float64 `json:"progress"`
	// ItemCount counts the epics and work items grouped, whether or not the viewer can open them
	ItemCount int `json:"itemCount"`
	// TeamIDs are the teams it is placed in on the planning board
	TeamIDs []string `json:"teamIds"`
	// the scope that owns it, only the one it has is set. A department's organization is given too, for its page.
	TeamID         string    `json:"teamId,omitempty"`
	DepartmentID   string    `json:"departmentId,omitempty"`
	OrganizationID string    `json:"organizationId,omitempty"`
	ScopeName      string    `json:"scopeName"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// InitiativeItem is an epic or work item an initiative groups
type InitiativeItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Key       string `json:"key,omitempty"`
	ProjectID string `json:"projectId"`
	// Project is the name of the project it belongs to
	Project string `json:"project"`
	// Done and Total count the work behind it: the item itself, or the items under an epic
	Done  int `json:"done"`
	Total int `json:"total"`
	// Points is its story points when a number, 0 otherwise
	Points float64 `json:"points"`
	// TeamID is the team whose column of the planning board it is placed in, empty when in none
	TeamID string `json:"teamId,omitempty"`
}

// InitiativeDetail is an initiative with the work it groups, as far as the viewer can open it
type InitiativeDetail struct {
	Initiative
	Items []InitiativeItem `json:"items"`
	// HiddenCount is how many items grouped the viewer can't open, which is given as a count only
	HiddenCount int `json:"hiddenCount"`
	// Objectives are those the viewer can open whose key results count the initiative
	Objectives []*Objective `json:"objectives"`
}

// InitiativeInput holds the values an initiative is created or replaced with
type InitiativeInput struct {
	Title       string
	Description string
	// OwnerID is the person accountable, empty for nobody
	OwnerID   string
	StartDate string
	EndDate   string
	Status    string
}

// Normalize tidies and validates the input
func (i *InitiativeInput) Normalize() error {
	i.Title = strings.TrimSpace(strings.ToValidUTF8(i.Title, ""))
	i.Description = strings.TrimSpace(strings.ToValidUTF8(i.Description, ""))
	i.Status = strings.TrimSpace(i.Status)
	if i.Status == "" {
		i.Status = InitiativeStatusPlanned
	}
	if i.Title == "" || utf8.RuneCountInString(i.Title) > InitiativeTitleMaxLength ||
		utf8.RuneCountInString(i.Description) > InitiativeDescriptionMaxLength ||
		!slices.Contains(InitiativeStatuses, i.Status) {
		return ErrInitiativeInvalid
	}

	start, err := time.Parse(time.DateOnly, i.StartDate)
	if err != nil {
		return ErrInitiativeInvalid
	}
	end, err := time.Parse(time.DateOnly, i.EndDate)
	if err != nil || end.Before(start) {
		return ErrInitiativeInvalid
	}

	return nil
}

// InitiativeFilter narrows the initiatives listed
type InitiativeFilter struct {
	// PeriodFrom and PeriodTo are YYYY-MM-DD, and list the initiatives whose dates overlap them
	PeriodFrom string
	PeriodTo   string
	OwnerID    string
	Status     string
}

// Normalize tidies and validates the filter
func (f *InitiativeFilter) Normalize() error {
	for _, day := range []string{f.PeriodFrom, f.PeriodTo} {
		if day == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, day); err != nil {
			return ErrInitiativeInvalid
		}
	}
	if f.Status != "" && !slices.Contains(InitiativeStatuses, f.Status) {
		return ErrInitiativeInvalid
	}

	return nil
}

// InitiativeProgress is the share of work that is done, 0 to 1, and 0 when there is none
func InitiativeProgress(done int, total int) float64 {
	if total <= 0 {
		return 0
	}

	return min(1, float64(done)/float64(total))
}

// InitiativePlanCard is an initiative placed in a column of the planning board
type InitiativePlanCard struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// Points are the story points of the work placed in this column, and ItemCount how many items that is
	Points    float64 `json:"points"`
	ItemCount int     `json:"itemCount"`
	Progress  float64 `json:"progress"`
	// the scope that owns it, to link to it
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
}

// InitiativePlanColumn is what a team is planned to take on in the period, set against what it can give
type InitiativePlanColumn struct {
	TeamID string `json:"teamId"`
	Team   string `json:"team"`
	// Capacity is the points its sprints of the period give: the part of each sprint in the period, once each person's
	// allocation, focus, working days, time off and holidays are taken from it
	Capacity float64 `json:"capacity"`
	// Planned is the points of the work placed in the column
	Planned float64 `json:"planned"`
	// Over says more is planned than the team can give, where it has capacity entered
	Over        bool                 `json:"over"`
	Initiatives []InitiativePlanCard `json:"initiatives"`
}

// InitiativePlan is the planning board of a period: a column per team, and the initiatives not yet placed
type InitiativePlan struct {
	PeriodFrom string                  `json:"periodFrom"`
	PeriodTo   string                  `json:"periodTo"`
	Columns    []*InitiativePlanColumn `json:"columns"`
	Unplaced   []*Initiative           `json:"unplaced"`
}
