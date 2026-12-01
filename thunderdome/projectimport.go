package thunderdome

import (
	"errors"
	"time"
)

// ImportPerson is someone named by a tool being imported from. Its email is only there when the tool shows it, which
// Jira Cloud does not for people who have hidden it.
type ImportPerson struct {
	// ID is the tool's own identifier for the person, such as Jira's account ID
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ImportLink is a link from an imported issue to another
type ImportLink struct {
	// Kind is the tool's name for the type of link, such as "Blocks" or "Duplicate"
	Kind string `json:"kind"`
	// Key is the issue at the other end
	Key string `json:"key"`
	// Outward is set when this issue is the one the kind is said of: it blocks, rather than is blocked by, the other
	Outward bool `json:"outward"`
}

// ImportItem is an issue of another tool in the shape every source is turned into before it becomes a work item
type ImportItem struct {
	// ID stays the same when the issue is moved, Key is what people call it
	ID  string `json:"id"`
	Key string `json:"key"`
	URL string `json:"url"`

	Title string `json:"title"`
	// DescriptionHTML comes from the tool, so it must be sanitized before it is stored or shown. It is kept with the
	// staged issue and never sent to a browser.
	DescriptionHTML string `json:"descriptionHtml"`

	// Type, Status and Priority are the tool's own names
	Type string `json:"type"`
	// IsSubTask is set for a kind of issue that needs a parent
	IsSubTask bool   `json:"isSubTask"`
	Status    string `json:"status"`
	// StatusCategory is ItemCategoryToDo, ItemCategoryInProgress or ItemCategoryDone
	StatusCategory string `json:"statusCategory"`
	Priority       string `json:"priority"`

	Labels      []string `json:"labels"`
	StoryPoints string   `json:"storyPoints"`
	// ParentKey is the epic or parent of a sub-task, empty when there is none
	ParentKey string `json:"parentKey"`

	Assignee *ImportPerson `json:"assignee"`
	Reporter *ImportPerson `json:"reporter"`
	Links    []ImportLink  `json:"links"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ImportPage is one page of the issues of a container, with an empty NextCursor on the last
type ImportPage struct {
	Items      []ImportItem `json:"items"`
	NextCursor string       `json:"nextCursor"`
}

// ImportMaxItems is the most issues one import reads, a larger project is imported in parts
const ImportMaxItems = 10000

// where an import has got to
const (
	ImportStateScanning  = "scanning"
	ImportStateReady     = "ready"
	ImportStateRunning   = "running"
	ImportStateDone      = "done"
	ImportStateFailed    = "failed"
	ImportStateCancelled = "cancelled"
)

// why an import failed, which the interface words
const (
	ImportReasonFailed       = "FAILED"
	ImportReasonUnauthorized = "CONNECTION_UNAUTHORIZED"
	ImportReasonUnavailable  = "CONNECTION_UNAVAILABLE"
	ImportReasonSubscription = "REQUIRES_SUBSCRIBED_USER"
)

var (
	// ErrImportNotFound is returned when the project has no such import
	ErrImportNotFound = errors.New("IMPORT_NOT_FOUND")
	// ErrImportActive is returned when the project already has an import that hasn't finished or been cancelled
	ErrImportActive = errors.New("IMPORT_ACTIVE")
	// ErrImportState is returned when asking for something the import's state doesn't allow
	ErrImportState = errors.New("IMPORT_STATE_INVALID")
)

// ImportCount is how many issues have one of the tool's own names for a type, status or priority
type ImportCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	// IsSubTask is set for a type that needs a parent
	IsSubTask bool `json:"isSubTask,omitempty"`
	// Category is the category of a status
	Category string `json:"category,omitempty"`
}

// ImportPersonCount is how many issues a person is named on
type ImportPersonCount struct {
	ImportPerson
	Count int `json:"count"`
}

// the things an import changes or leaves out to fit, said before it runs
const (
	ImportFindingTitleCut      = "TITLE_CUT"
	ImportFindingPointsDropped = "STORY_POINTS_DROPPED"
	ImportFindingLabelsDropped = "LABELS_DROPPED"
	ImportFindingLabelCut      = "LABEL_CUT"
	ImportFindingParentMissing = "PARENT_NOT_IN_IMPORT"
	ImportFindingTooDeep       = "HIERARCHY_TOO_DEEP"
	ImportFindingLinkConverted = "LINK_CONVERTED"
	ImportFindingLinkMissing   = "LINK_NOT_IN_IMPORT"
)

// ImportFinding counts the issues something is true of
type ImportFinding struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

// ImportSummary is what a scan found, from which the person chooses how to import
type ImportSummary struct {
	Total int `json:"total"`
	// Truncated is set when the project has more issues than ImportMaxItems
	Truncated  bool                `json:"truncated"`
	Types      []ImportCount       `json:"types"`
	Statuses   []ImportCount       `json:"statuses"`
	Priorities []ImportCount       `json:"priorities"`
	People     []ImportPersonCount `json:"people"`
	Findings   []ImportFinding     `json:"findings"`
}

// ProjectImport is a project's import of another tool's issues, from reading them to writing them as work items
type ProjectImport struct {
	ID           string         `json:"id"`
	ProjectID    string         `json:"projectId"`
	UserID       string         `json:"userId"`
	ConnectionID string         `json:"connectionId"`
	Provider     string         `json:"provider"`
	BaseURL      string         `json:"baseUrl"`
	ContainerKey string         `json:"containerKey"`
	State        string         `json:"state"`
	Reason       string         `json:"reason"`
	Scanned      int            `json:"scanned"`
	Summary      *ImportSummary `json:"summary"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	// Cursor is where the scan goes on from
	Cursor   string `json:"-"`
	Attempts int    `json:"-"`
}
