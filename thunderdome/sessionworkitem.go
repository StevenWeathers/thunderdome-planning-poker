package thunderdome

import "errors"

var (
	// ErrSessionRecordNotFound is returned when a retro action item or storyboard story isn't in the session named
	ErrSessionRecordNotFound = errors.New("SESSION_RECORD_NOT_FOUND")
	// ErrSessionWorkItemExists is returned when a record has a work item made from it already
	ErrSessionWorkItemExists = errors.New("SESSION_WORK_ITEM_EXISTS")
	// ErrSessionWorkItemNotFound is returned when a record has no work item made from it
	ErrSessionWorkItemNotFound = errors.New("SESSION_WORK_ITEM_NOT_FOUND")
)

// SessionWorkItem is a work item made from a record of a session: a retro's action item or a storyboard's story. The
// item is as the viewer may see it, only its key when they can't open its project.
type SessionWorkItem struct {
	RecordID string     `json:"recordId"`
	Item     LinkedItem `json:"item"`
}

// SessionWorkItemInput says where a record's work item is made
type SessionWorkItemInput struct {
	ProjectID string `json:"projectId"`
	// TechDebt flags the new work item as tech debt
	TechDebt bool `json:"techDebt"`
}
