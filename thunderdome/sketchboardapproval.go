package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// The limits of the sign off of a sketchboard version
const (
	SketchboardApproversMax        = 20
	SketchboardApprovalNoteMaxSize = 2000
)

// What an approver of a sketchboard version decides
const (
	SketchboardApprove        = "approved"
	SketchboardRequestChanges = "changes_requested"
)

var (
	// ErrSketchboardApprovalInvalid is returned for approvers or a decision that can't be used
	ErrSketchboardApprovalInvalid = errors.New("SKETCHBOARD_APPROVAL_INVALID")
	// ErrSketchboardApproverNotFound is returned when the person wasn't asked to approve the version
	ErrSketchboardApproverNotFound = errors.New("SKETCHBOARD_APPROVER_NOT_FOUND")
	// ErrSketchboardApprovalForbidden is returned when someone who isn't an admin removes an approver who has decided
	ErrSketchboardApprovalForbidden = errors.New("SKETCHBOARD_APPROVAL_FORBIDDEN")
)

// SketchboardApproval is the sign off of a version
type SketchboardApproval struct {
	// Min is how many of those asked must approve, 0 for all of them. Anyone asking for changes holds it back anyway.
	Min       int                    `json:"min"`
	Approvers []*SketchboardApprover `json:"approvers"`
}

// SketchboardApprover is a person asked to approve a version of a sketchboard
type SketchboardApprover struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// Decision is empty until they make one
	Decision  string     `json:"decision"`
	Note      string     `json:"note"`
	DecidedAt *time.Time `json:"decidedAt,omitempty"`
}

// NormalizeSketchboardDecision checks a decision and trims its note. Asking for changes needs one.
func NormalizeSketchboardDecision(decision string, note string) (string, error) {
	note = strings.TrimSpace(strings.ToValidUTF8(note, ""))
	if (decision != SketchboardApprove && decision != SketchboardRequestChanges) ||
		utf8.RuneCountInString(note) > SketchboardApprovalNoteMaxSize ||
		(decision == SketchboardRequestChanges && note == "") {
		return "", ErrSketchboardApprovalInvalid
	}

	return note, nil
}
