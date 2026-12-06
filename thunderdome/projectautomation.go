package thunderdome

import "errors"

const (
	// AutomationArchiveDaysMax is the most days done work can wait before it is archived
	AutomationArchiveDaysMax = 365
	// AutomationArchiveBatch is the most work items the automation archives in a project at a time
	AutomationArchiveBatch = 500
)

// ErrAutomationInvalid is returned when the days to archive after are out of range, or the default assignee is
// someone who can't be assigned to the project's work
var ErrAutomationInvalid = errors.New("AUTOMATION_INVALID")

// ProjectAutomation are the things a project does on its own, each off until it is set
type ProjectAutomation struct {
	// ArchiveDoneAfterDays archives work that has been done this many days, with the work under it. Nil is off.
	ArchiveDoneAfterDays *int `json:"archiveDoneAfterDays"`
	// CloseParentWhenDone gives an item the first done status its workflow allows once everything under it is done
	CloseParentWhenDone bool `json:"closeParentWhenDone"`
	// DefaultAssigneeID is who a new work item is assigned to when nobody is named, empty for nobody
	DefaultAssigneeID string `json:"defaultAssigneeId"`
}

// Normalize checks what doesn't depend on the database
func (a *ProjectAutomation) Normalize() error {
	if a.ArchiveDoneAfterDays != nil && (*a.ArchiveDoneAfterDays < 1 || *a.ArchiveDoneAfterDays > AutomationArchiveDaysMax) {
		return ErrAutomationInvalid
	}

	return nil
}
