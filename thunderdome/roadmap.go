package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// RoadmapNameMaxLength is the longest roadmap name
	RoadmapNameMaxLength = 100
	// RoadmapDescriptionMaxLength is the longest roadmap description
	RoadmapDescriptionMaxLength = 2000
	// RoadmapMaxItems is the most items and releases one roadmap holds
	RoadmapMaxItems = 500
	// RoadmapUpdateMaxLength is the longest note of a roadmap status update
	RoadmapUpdateMaxLength = 2000
	// RoadmapEventsLimit is the most events listed for a roadmap, and RoadmapEventsKept the most kept
	RoadmapEventsLimit = 50
	RoadmapEventsKept  = 500
	// RoadmapEventSubjectMaxLength is the longest subject of an event
	RoadmapEventSubjectMaxLength = 200
	// RoadmapUpdatesLimit is the most status updates listed for a roadmap
	RoadmapUpdatesLimit = 50
	// RoadmapViewNameMaxLength is the longest name a saved view has, in characters
	RoadmapViewNameMaxLength = 60
	// RoadmapViewMaxPerUser is the most views a person saves of one roadmap
	RoadmapViewMaxPerUser = 50
	// RoadmapViewValueMaxLength is the longest a value of a view is, in characters
	RoadmapViewValueMaxLength = 255
)

// How a roadmap or a project is going, as its latest status update says
const (
	RoadmapHealthOnTrack   = "on_track"
	RoadmapHealthAtRisk    = "at_risk"
	RoadmapHealthOffTrack  = "off_track"
	RoadmapHealthCompleted = "completed"
	RoadmapHealthOnHold    = "on_hold"
	RoadmapHealthCancelled = "cancelled"
)

// ValidHealth reports whether the value is one a status update can give
func ValidHealth(health string) bool {
	switch health {
	case RoadmapHealthOnTrack, RoadmapHealthAtRisk, RoadmapHealthOffTrack, RoadmapHealthCompleted,
		RoadmapHealthOnHold, RoadmapHealthCancelled:
		return true
	}

	return false
}

// What a roadmap item refers to
const (
	RoadmapItemKindItem    = "item"
	RoadmapItemKindRelease = "release"
)

var (
	// ErrRoadmapNotFound is returned when the owner has no such roadmap
	ErrRoadmapNotFound = errors.New("ROADMAP_NOT_FOUND")
	// ErrRoadmapExists is returned when the owner already has a roadmap of that name
	ErrRoadmapExists = errors.New("ROADMAP_EXISTS")
	// ErrRoadmapInvalid is returned when a roadmap field is missing or too long
	ErrRoadmapInvalid = errors.New("ROADMAP_INVALID")
	// ErrRoadmapItemNotFound is returned when the roadmap has no such item
	ErrRoadmapItemNotFound = errors.New("ROADMAP_ITEM_NOT_FOUND")
	// ErrRoadmapItemExists is returned when the roadmap already has the work item or release
	ErrRoadmapItemExists = errors.New("ROADMAP_ITEM_EXISTS")
	// ErrRoadmapItemInvalid is returned when the work item or release is not given, doesn't exist, belongs to a
	// project outside the roadmap's owner, or is in a project the person can't open
	ErrRoadmapItemInvalid = errors.New("ROADMAP_ITEM_INVALID")
	// ErrRoadmapUpdateInvalid is returned when a status update has no valid health, or a note that is too long
	ErrRoadmapUpdateInvalid = errors.New("ROADMAP_UPDATE_INVALID")
	// ErrRoadmapViewNotFound is returned when the person has no such saved view of the roadmap
	ErrRoadmapViewNotFound = errors.New("ROADMAP_VIEW_NOT_FOUND")
	// ErrRoadmapViewInvalid is returned when a name is empty or too long, or the view holds something unknown or nothing
	ErrRoadmapViewInvalid = errors.New("ROADMAP_VIEW_INVALID")
	// ErrRoadmapViewExists is returned when the person already saved a view of that name
	ErrRoadmapViewExists = errors.New("ROADMAP_VIEW_EXISTS")
	// ErrRoadmapViewLimitReached is returned when the person saved as many views of the roadmap as they may
	ErrRoadmapViewLimitReached = errors.New("ROADMAP_VIEW_LIMIT_REACHED")
	// ErrRoadmapFull is returned when the roadmap holds as many items as it can
	ErrRoadmapFull = errors.New("ROADMAP_FULL")
)

// RoadmapScope names what owns a roadmap, one of its IDs is set
type RoadmapScope struct {
	ProjectID      string
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// Roadmap plans work items and releases over time for a project, team, department or organization
type Roadmap struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// the owner, only the one it has is set
	ProjectID      string `json:"projectId,omitempty"`
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	// Health is that of the latest status update, empty when there is none
	Health    string    `json:"health,omitempty"`
	ItemCount int       `json:"itemCount"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// RoadmapInput holds the values a roadmap is created or updated with
type RoadmapInput struct {
	Name        string
	Description string
}

// Normalize tidies and validates the values
func (r *RoadmapInput) Normalize() error {
	r.Name = strings.Join(strings.Fields(strings.ToValidUTF8(r.Name, "")), " ")
	r.Description = strings.TrimSpace(strings.ToValidUTF8(r.Description, ""))
	if r.Name == "" || utf8.RuneCountInString(r.Name) > RoadmapNameMaxLength ||
		utf8.RuneCountInString(r.Description) > RoadmapDescriptionMaxLength {
		return ErrRoadmapInvalid
	}

	return nil
}

// RoadmapItemInput is the work item or release to add to a roadmap, exactly one is set
type RoadmapItemInput struct {
	ItemID    string
	ReleaseID string
}

// Validate checks that exactly one of the work item and the release is given
func (r RoadmapItemInput) Validate() error {
	if (r.ItemID == "") == (r.ReleaseID == "") {
		return ErrRoadmapItemInvalid
	}

	return nil
}

// RoadmapItem is a work item or release on a roadmap. When the viewer can't open its project only the key, title,
// dates and status category are given, and Restricted is set.
type RoadmapItem struct {
	// ID identifies the place on the roadmap, to take it off again
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Position int    `json:"position"`
	// ItemID or ReleaseID, by kind, and the project, are left out when restricted
	ItemID      string `json:"itemId,omitempty"`
	ReleaseID   string `json:"releaseId,omitempty"`
	ProjectID   string `json:"projectId,omitempty"`
	ProjectName string `json:"projectName,omitempty"`
	// ItemKey is empty for a release
	ItemKey string `json:"itemKey"`
	// Title is the work item's title or the release's name
	Title string `json:"title"`
	// StartDate and EndDate are YYYY-MM-DD, empty when not set. A release ends on its target date.
	StartDate string         `json:"startDate"`
	EndDate   string         `json:"endDate"`
	Type      *LookupSummary `json:"type,omitempty"`
	Status    *LookupSummary `json:"status,omitempty"`
	// NotDelivered is set when the work item was closed without being delivered
	NotDelivered bool `json:"notDelivered,omitempty"`
	// StatusCategory is todo, in_progress or done, empty for a release
	StatusCategory string `json:"statusCategory"`
	Archived       bool   `json:"archived"`
	// CanEdit is whether the viewer may change the dates: of a work item, as a project member who is not a viewer, and
	// of a release, as a project admin
	CanEdit bool `json:"canEdit"`
	// Priority and PriorityLevel (lower is more urgent) are of a work item the viewer can open
	Priority      *LookupSummary `json:"priority,omitempty"`
	PriorityLevel int            `json:"priorityLevel,omitempty"`
	// Assignees are the names of those a work item is assigned to, by name
	Assignees []string `json:"assignees,omitempty"`
	// Labels are a work item's, by name
	Labels []string `json:"labels,omitempty"`
	// Progress counts the work items under an epic, or in a release, by status category. It is left out for other
	// work items, and when restricted.
	Progress *ItemProgress `json:"progress,omitempty"`
	// BlockedBy lists the places on this roadmap of the work items that block this one, when the viewer can open both
	BlockedBy []string `json:"blockedBy,omitempty"`
	// ReleasedAt is set once a release is released
	ReleasedAt *time.Time `json:"releasedAt,omitempty"`
	Restricted bool       `json:"restricted"`
}

// RoadmapCandidatesLimit is the most work items, and the most releases, listed as ones to put on a roadmap
const RoadmapCandidatesLimit = 20

// RoadmapUpdateInput is a status update to post on a roadmap
type RoadmapUpdateInput struct {
	Health string
	Body   string
	// RiskIDs are the risks behind an At risk update
	RiskIDs []string
}

// Normalize tidies and validates the values
func (r *RoadmapUpdateInput) Normalize() error {
	risks, err := updateRisks(r.Health == RoadmapHealthAtRisk, r.RiskIDs)
	if err != nil {
		return err
	}
	r.RiskIDs = risks
	r.Body = strings.TrimSpace(strings.ToValidUTF8(r.Body, ""))
	if !ValidHealth(r.Health) {
		return ErrRoadmapUpdateInvalid
	}
	if utf8.RuneCountInString(r.Body) > RoadmapUpdateMaxLength {
		return ErrRoadmapUpdateInvalid
	}

	return nil
}

// RoadmapUpdate is how a roadmap was going when someone posted it
type RoadmapUpdate struct {
	ID         string    `json:"id"`
	Health     string    `json:"health"`
	Body       string    `json:"body"`
	AuthorName string    `json:"authorName"`
	CreatedAt  time.Time `json:"createdAt"`
	// Risks are those named behind an At risk update that the person asking can view
	Risks []*RiskRef `json:"risks,omitempty"`
}

// RoadmapShareTokenLength is the length of a roadmap's share token, 32 random bytes in unpadded base64
const RoadmapShareTokenLength = 43

// SharedRoadmap is a roadmap as anyone with its share link sees it. Every item is given as the key, title, dates and
// status category only, as for a project the viewer can't open, and no one is named.
type SharedRoadmap struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Health and LatestUpdate are those of the latest status update, left out when there is none
	Health       string         `json:"health,omitempty"`
	LatestUpdate *RoadmapUpdate `json:"latestUpdate,omitempty"`
	Items        []*RoadmapItem `json:"items"`
}

// RoadmapViewSettings are what a saved view of a roadmap holds, by the names the roadmap's address gives them
var RoadmapViewSettings = []string{"q", "status", "kind", "projectId", "group", "display"}

// RoadmapSavedView is a person's named view of a roadmap. Only they see it.
type RoadmapSavedView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Settings hold the values that are set
	Settings  map[string]string `json:"settings"`
	CreatedAt time.Time         `json:"createdAt"`
}

// RoadmapSavedViewInput is what a saved view is made of
type RoadmapSavedViewInput struct {
	Name     string            `json:"name"`
	Settings map[string]string `json:"settings"`
}

// Normalize trims the name and drops settings without a value, and checks what is left
func (i *RoadmapSavedViewInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	if i.Name == "" || utf8.RuneCountInString(i.Name) > RoadmapViewNameMaxLength {
		return ErrRoadmapViewInvalid
	}

	settings := make(map[string]string, len(i.Settings))
	for name, value := range i.Settings {
		if !slices.Contains(RoadmapViewSettings, name) {
			return ErrRoadmapViewInvalid
		}
		value = strings.TrimSpace(value)
		if utf8.RuneCountInString(value) > RoadmapViewValueMaxLength {
			return ErrRoadmapViewInvalid
		}
		if value != "" {
			settings[name] = value
		}
	}
	// a view of nothing is the roadmap as it is
	if len(settings) == 0 {
		return ErrRoadmapViewInvalid
	}
	i.Settings = settings

	return nil
}

// The kinds of event on a roadmap
const (
	RoadmapEventCreated       = "created"
	RoadmapEventUpdated       = "updated"
	RoadmapEventItemAdded     = "item_added"
	RoadmapEventItemRemoved   = "item_removed"
	RoadmapEventReordered     = "reordered"
	RoadmapEventHealthUpdated = "health_updated"
	RoadmapEventShared        = "shared"
	RoadmapEventUnshared      = "unshared"
)

// RoadmapEvent is something a person did to a roadmap
type RoadmapEvent struct {
	ID string `json:"id"`
	// Kind is one of the RoadmapEvent constants
	Kind string `json:"kind"`
	// Subject is what it was done to: the name, the key or title of a work item or release, or the health
	Subject   string    `json:"subject"`
	ActorName string    `json:"actorName"`
	CreatedAt time.Time `json:"createdAt"`
}
