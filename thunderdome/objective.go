package thunderdome

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ObjectiveTitleMaxLength is the longest objective or key result title
	ObjectiveTitleMaxLength = 200
	// ObjectiveDescriptionMaxLength is the longest objective description
	ObjectiveDescriptionMaxLength = 4000
	// ObjectiveNoteMaxLength is the longest note of a check-in
	ObjectiveNoteMaxLength = 2000
	// ObjectiveUnitMaxLength is the longest unit of a key result
	ObjectiveUnitMaxLength = 20
	// ObjectiveMaxKeyResults is the most key results an objective has
	ObjectiveMaxKeyResults = 10
	// ObjectiveMaxRelated is the most work items, or releases, one key result counts
	ObjectiveMaxRelated = 200
	// ObjectiveMaxDepth is the most levels an objective may roll up through
	ObjectiveMaxDepth = 6
	// ObjectiveUpdatesLimit is the most check-ins an objective lists
	ObjectiveUpdatesLimit = 50
	// ObjectiveCandidatesLimit is the most things offered to link a key result to
	ObjectiveCandidatesLimit = 20
	// ObjectiveSearchMaxLength is the longest text to find what to link by
	ObjectiveSearchMaxLength = 100
	// ObjectiveMaxValue is the largest number of a key result, which keeps arithmetic on it exact enough
	ObjectiveMaxValue = 1e12
)

// How sure the owner is that an objective will be met
const (
	ObjectiveStatusOnTrack  = "on_track"
	ObjectiveStatusAtRisk   = "at_risk"
	ObjectiveStatusOffTrack = "off_track"
)

// ObjectiveStatuses are the confidence statuses of an objective
var ObjectiveStatuses = []string{ObjectiveStatusOnTrack, ObjectiveStatusAtRisk, ObjectiveStatusOffTrack}

// What period an objective covers
const (
	ObjectivePeriodQuarter = "quarter"
	ObjectivePeriodCustom  = "custom"
)

// What a key result is measured by
const (
	// KeyResultSourceManual is moved by hand between its start and its target
	KeyResultSourceManual = "manual"
	// KeyResultSourceItems is the share of its linked work items that are done
	KeyResultSourceItems = "items"
	// KeyResultSourceEpics is the share of the work items under its linked epics that are done
	KeyResultSourceEpics = "epics"
	// KeyResultSourceReleases is the share of the work items in its linked releases that are done
	KeyResultSourceReleases = "releases"
	// KeyResultSourceInitiatives is the share of the work of its linked initiatives that is done
	KeyResultSourceInitiatives = "initiatives"
)

// KeyResultSources are the ways a key result is measured
var KeyResultSources = []string{
	KeyResultSourceManual, KeyResultSourceItems, KeyResultSourceEpics, KeyResultSourceReleases,
	KeyResultSourceInitiatives,
}

// What a computed key result is linked to
const (
	ObjectiveRelatedItems       = "items"
	ObjectiveRelatedReleases    = "releases"
	ObjectiveRelatedInitiatives = "initiatives"
)

var (
	// ErrObjectiveNotFound is returned when the owner has no such objective or key result
	ErrObjectiveNotFound = errors.New("OBJECTIVE_NOT_FOUND")
	// ErrObjectiveInvalid is returned when an objective field is missing, too long or out of order, or its owner or
	// parent can't be used
	ErrObjectiveInvalid = errors.New("OBJECTIVE_INVALID")
	// ErrObjectiveForbidden is returned when someone who isn't the owner or an admin checks in
	ErrObjectiveForbidden = errors.New("OBJECTIVE_FORBIDDEN")
	// ErrObjectiveRelatedInvalid is returned when what a key result is linked to isn't there, the person can't open it,
	// it isn't in the scope of the objective, or the key result doesn't count that kind of thing
	ErrObjectiveRelatedInvalid = errors.New("OBJECTIVE_RELATED_INVALID")
	// ErrObjectiveRelatedFull is returned when a key result counts as much as it may
	ErrObjectiveRelatedFull = errors.New("OBJECTIVE_RELATED_FULL")
	// ErrObjectiveKeyResultsFull is returned when an objective has as many key results as it may
	ErrObjectiveKeyResultsFull = errors.New("OBJECTIVE_KEY_RESULTS_FULL")
)

// ObjectiveScope names what owns an objective, one of its IDs is set
type ObjectiveScope struct {
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// ObjectiveKeyResult is what an objective is measured by
type ObjectiveKeyResult struct {
	ID          string  `json:"id"`
	ObjectiveID string  `json:"objectiveId"`
	Title       string  `json:"title"`
	Unit        string  `json:"unit"`
	Source      string  `json:"source"`
	StartValue  float64 `json:"startValue"`
	TargetValue float64 `json:"targetValue"`
	// CurrentValue is set by hand for a manual key result, and is the share of work done, in percent, otherwise
	CurrentValue float64 `json:"currentValue"`
	// Progress is how far from the start to the target the value is, 0 to 1
	Progress float64 `json:"progress"`
	// WorkTotal and WorkDone count the work a computed key result is made of, all of it whether or not the viewer can
	// open it
	WorkTotal int `json:"workTotal"`
	WorkDone  int `json:"workDone"`
	Position  int `json:"position"`
}

// ObjectiveRelated is a work item, epic or release a key result counts
type ObjectiveRelated struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Key is the work item's key, and Detail what else is worth saying of the thing, such as its project
	Key       string `json:"key,omitempty"`
	Detail    string `json:"detail,omitempty"`
	ProjectID string `json:"projectId,omitempty"`
	// the scope that owns an initiative, to link to it
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	// Done and Total count the work behind it: the item itself, the items under an epic, or the items in a release
	Done  int `json:"done"`
	Total int `json:"total"`
}

// ObjectiveKeyResultDetail is a key result with the work it counts, as far as the viewer can open it
type ObjectiveKeyResultDetail struct {
	ObjectiveKeyResult
	Linked []ObjectiveRelated `json:"linked"`
	// HiddenCount is how many linked things the viewer can't open, which is given as a count only
	HiddenCount int `json:"hiddenCount"`
}

// Objective is what a team, department or organization is trying to achieve in a period
type Objective struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// OwnerID and OwnerName are the person accountable for it, empty when nobody is
	OwnerID     string `json:"ownerId,omitempty"`
	OwnerName   string `json:"ownerName,omitempty"`
	ParentID    string `json:"parentId,omitempty"`
	ParentTitle string `json:"parentTitle,omitempty"`
	// PeriodStart and PeriodEnd are YYYY-MM-DD
	PeriodKind  string `json:"periodKind"`
	PeriodStart string `json:"periodStart"`
	PeriodEnd   string `json:"periodEnd"`
	Status      string `json:"status"`
	StatusNote  string `json:"statusNote"`
	// Progress is the average of the progress of its key results and of the objectives that roll up to it, 0 to 1
	Progress float64 `json:"progress"`
	// the scope that owns it, only the one it has is set. A department's organization is given too, for its page.
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	// ScopeName is the name of the team, department or organization that owns it
	ScopeName string `json:"scopeName"`
	// KeyResultCount counts its key results, and ChildCount the objectives that roll up to it whether or not the
	// viewer can open them
	KeyResultCount int `json:"keyResultCount"`
	ChildCount     int `json:"childCount"`
	// Context is set on an objective above the ones asked for, that is given to show what they roll up to
	Context   bool      `json:"context"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ObjectiveUpdateValue is the value a key result was given by a check-in
type ObjectiveUpdateValue struct {
	KeyResultID string  `json:"keyResultId"`
	Title       string  `json:"title"`
	Value       float64 `json:"value"`
}

// ObjectiveUpdate is a check-in: how sure the owner was at the time, what they said and how far along it was
type ObjectiveUpdate struct {
	ID         string                 `json:"id"`
	UserID     string                 `json:"userId,omitempty"`
	UserName   string                 `json:"userName,omitempty"`
	Status     string                 `json:"status"`
	Note       string                 `json:"note"`
	Progress   float64                `json:"progress"`
	KeyResults []ObjectiveUpdateValue `json:"keyResults"`
	CreatedAt  time.Time              `json:"createdAt"`
	// Risks are those named behind an At risk update that the person asking can view
	Risks []*RiskRef `json:"risks,omitempty"`
}

// ObjectiveDetail is an objective with its key results, the objectives that roll up to it and its check-ins
type ObjectiveDetail struct {
	Objective
	KeyResults []ObjectiveKeyResultDetail `json:"keyResults"`
	Children   []*Objective               `json:"children"`
	Updates    []ObjectiveUpdate          `json:"updates"`
	// CanCheckIn says the viewer is the owner, or an admin, who may check in
	CanCheckIn bool `json:"canCheckIn"`
}

// ObjectiveInput holds the values an objective is created or replaced with
type ObjectiveInput struct {
	Title       string
	Description string
	// OwnerID is the person accountable, empty for nobody
	OwnerID string
	// ParentID is the objective this one rolls up to, empty for none
	ParentID    string
	PeriodKind  string
	PeriodStart string
	PeriodEnd   string
}

// Normalize tidies and validates the input
func (i *ObjectiveInput) Normalize() error {
	i.Title = strings.TrimSpace(strings.ToValidUTF8(i.Title, ""))
	i.Description = strings.TrimSpace(strings.ToValidUTF8(i.Description, ""))
	i.PeriodKind = strings.TrimSpace(i.PeriodKind)
	if i.PeriodKind == "" {
		i.PeriodKind = ObjectivePeriodQuarter
	}
	if i.Title == "" || utf8.RuneCountInString(i.Title) > ObjectiveTitleMaxLength ||
		utf8.RuneCountInString(i.Description) > ObjectiveDescriptionMaxLength {
		return ErrObjectiveInvalid
	}

	start, err := time.Parse(time.DateOnly, i.PeriodStart)
	if err != nil {
		return ErrObjectiveInvalid
	}
	end, err := time.Parse(time.DateOnly, i.PeriodEnd)
	if err != nil || end.Before(start) {
		return ErrObjectiveInvalid
	}
	switch i.PeriodKind {
	case ObjectivePeriodQuarter:
		if !isQuarter(start, end) {
			return ErrObjectiveInvalid
		}
	case ObjectivePeriodCustom:
	default:
		return ErrObjectiveInvalid
	}

	return nil
}

// isQuarter says whether the dates are the first and last day of one calendar quarter
func isQuarter(start time.Time, end time.Time) bool {
	if start.Day() != 1 || (start.Month()-1)%3 != 0 {
		return false
	}

	return end.Equal(start.AddDate(0, 3, -1))
}

// KeyResultInput holds the values a key result is created or replaced with
type KeyResultInput struct {
	Title string
	Unit  string
	// Source is manual, items, epics or releases, manual when empty
	Source       string
	StartValue   float64
	TargetValue  float64
	CurrentValue float64
}

// Normalize tidies and validates the input
func (i *KeyResultInput) Normalize() error {
	i.Title = strings.TrimSpace(strings.ToValidUTF8(i.Title, ""))
	i.Unit = strings.TrimSpace(strings.ToValidUTF8(i.Unit, ""))
	i.Source = strings.TrimSpace(i.Source)
	if i.Source == "" {
		i.Source = KeyResultSourceManual
	}
	if i.Title == "" || utf8.RuneCountInString(i.Title) > ObjectiveTitleMaxLength ||
		utf8.RuneCountInString(i.Unit) > ObjectiveUnitMaxLength || !slices.Contains(KeyResultSources, i.Source) {
		return ErrObjectiveInvalid
	}
	for _, value := range []float64{i.StartValue, i.TargetValue, i.CurrentValue} {
		if !validObjectiveValue(value) {
			return ErrObjectiveInvalid
		}
	}
	if i.Source != KeyResultSourceManual {
		// computed from the work done, as a percentage
		i.Unit = "%"
		i.StartValue, i.TargetValue, i.CurrentValue = 0, 100, 0
	}

	return nil
}

func validObjectiveValue(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && math.Abs(value) <= ObjectiveMaxValue
}

// ObjectiveCheckInValue is the value a check-in gives a manual key result
type ObjectiveCheckInValue struct {
	KeyResultID string
	Value       float64
}

// ObjectiveCheckIn holds what an owner says when they check in
type ObjectiveCheckIn struct {
	Status string
	Note   string
	// Values are the new values of manual key results of the objective
	Values []ObjectiveCheckInValue
	// RiskIDs are the risks behind an At risk check-in
	RiskIDs []string
}

// Normalize tidies and validates the check-in
func (c *ObjectiveCheckIn) Normalize() error {
	c.Note = strings.TrimSpace(strings.ToValidUTF8(c.Note, ""))
	if !slices.Contains(ObjectiveStatuses, c.Status) || utf8.RuneCountInString(c.Note) > ObjectiveNoteMaxLength ||
		len(c.Values) > ObjectiveMaxKeyResults {
		return ErrObjectiveInvalid
	}
	seen := make([]string, 0, len(c.Values))
	for _, value := range c.Values {
		if value.KeyResultID == "" || slices.Contains(seen, value.KeyResultID) || !validObjectiveValue(value.Value) {
			return ErrObjectiveInvalid
		}
		seen = append(seen, value.KeyResultID)
	}
	risks, err := updateRisks(c.Status == ObjectiveStatusAtRisk, c.RiskIDs)
	c.RiskIDs = risks

	return err
}

// ObjectiveFilter narrows the objectives listed
type ObjectiveFilter struct {
	// PeriodFrom and PeriodTo are YYYY-MM-DD, and list the objectives whose period overlaps them
	PeriodFrom string
	PeriodTo   string
	OwnerID    string
	// TeamID lists the objectives of the team
	TeamID string
	Status string
}

// Normalize tidies and validates the filter
func (f *ObjectiveFilter) Normalize() error {
	for _, day := range []string{f.PeriodFrom, f.PeriodTo} {
		if day == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, day); err != nil {
			return ErrObjectiveInvalid
		}
	}
	if f.Status != "" && !slices.Contains(ObjectiveStatuses, f.Status) {
		return ErrObjectiveInvalid
	}

	return nil
}

// KeyResultProgress is how far a value is from the start to the target, 0 to 1. Targets below the start count down.
func KeyResultProgress(start float64, target float64, current float64) float64 {
	if target == start {
		if current >= target {
			return 1
		}

		return 0
	}

	return math.Min(1, math.Max(0, (current-start)/(target-start)))
}

// ObjectiveProgress is the average of the progress of an objective's key results and of the objectives that roll up to
// it, each counting the same. It is 0 when there are none.
func ObjectiveProgress(keyResults []float64, children []float64) float64 {
	count := len(keyResults) + len(children)
	if count == 0 {
		return 0
	}
	var sum float64
	for _, progress := range keyResults {
		sum += progress
	}
	for _, progress := range children {
		sum += progress
	}

	return sum / float64(count)
}
