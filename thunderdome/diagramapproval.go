package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// The limits of the sign off of a diagram version
const (
	DiagramApproversMax        = 20
	DiagramApprovalNoteMaxSize = 2000
)

// What an approver of a diagram version decides
const (
	DiagramApprove        = "approved"
	DiagramRequestChanges = "changes_requested"
)

var (
	// ErrDiagramApprovalInvalid is returned for approvers or a decision that can't be used
	ErrDiagramApprovalInvalid = errors.New("DIAGRAM_APPROVAL_INVALID")
	// ErrDiagramApproverNotFound is returned when the person wasn't asked to approve the version
	ErrDiagramApproverNotFound = errors.New("DIAGRAM_APPROVER_NOT_FOUND")
	// ErrDiagramApprovalForbidden is returned when someone who isn't an admin removes an approver who has decided
	ErrDiagramApprovalForbidden = errors.New("DIAGRAM_APPROVAL_FORBIDDEN")
)

// DiagramApproval is the sign off of a version
type DiagramApproval struct {
	// Min is how many of those asked must approve, 0 for all of them. Anyone asking for changes holds it back anyway.
	Min       int                `json:"min"`
	Approvers []*DiagramApprover `json:"approvers"`
}

// DiagramApprover is a person asked to approve a version of a diagram
type DiagramApprover struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// Decision is empty until they make one
	Decision  string     `json:"decision"`
	Note      string     `json:"note"`
	DecidedAt *time.Time `json:"decidedAt,omitempty"`
}

// NormalizeDiagramDecision checks a decision and trims its note. Asking for changes needs one.
func NormalizeDiagramDecision(decision string, note string) (string, error) {
	note = strings.TrimSpace(strings.ToValidUTF8(note, ""))
	if (decision != DiagramApprove && decision != DiagramRequestChanges) ||
		utf8.RuneCountInString(note) > DiagramApprovalNoteMaxSize ||
		(decision == DiagramRequestChanges && note == "") {
		return "", ErrDiagramApprovalInvalid
	}

	return note, nil
}
