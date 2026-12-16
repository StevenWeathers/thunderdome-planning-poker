package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemApprovalMaxReviewers is the most people who are asked to sign off a requirement
	ItemApprovalMaxReviewers = 20
	// ItemApprovalCommentMaxLength is the longest comment on a decision, in characters
	ItemApprovalCommentMaxLength = 2000
	// ItemApprovalMaxTolerance is the most characters a save may change a requirement by and leave decisions as they are
	ItemApprovalMaxTolerance = 10000
)

var (
	// ErrItemApprovalInvalid is returned for reviewers, a rule or a decision that can't be used
	ErrItemApprovalInvalid = errors.New("ITEM_APPROVAL_INVALID")
	// ErrItemApprovalUnavailable is returned when sign off is asked of an item that isn't a requirement, or in a
	// project that hasn't turned it on
	ErrItemApprovalUnavailable = errors.New("ITEM_APPROVAL_UNAVAILABLE")
	// ErrItemApprovalNotReviewer is returned when someone who isn't a reviewer of a requirement decides on it
	ErrItemApprovalNotReviewer = errors.New("ITEM_APPROVAL_NOT_REVIEWER")
	// ErrItemApprovalNotRequested is returned when a decision is made on a requirement that sign off hasn't been asked for
	ErrItemApprovalNotRequested = errors.New("ITEM_APPROVAL_NOT_REQUESTED")
	// ErrItemApprovalVersionChanged is returned when a decision is on a version that is no longer the requirement's
	ErrItemApprovalVersionChanged = errors.New("ITEM_APPROVAL_VERSION_CHANGED")
)

// The states of a requirement's sign off. A requirement with no reviewers has none.
const (
	ItemApprovalNone             = ""
	ItemApprovalDraft            = "draft"
	ItemApprovalInReview         = "in_review"
	ItemApprovalApproved         = "approved"
	ItemApprovalChangesRequested = "changes_requested"
)

// ItemApprovalStatuses are the states a requirement's sign off can be listed by
var ItemApprovalStatuses = []string{
	ItemApprovalDraft, ItemApprovalInReview, ItemApprovalApproved, ItemApprovalChangesRequested,
}

// How many reviewers must approve a requirement
const (
	ItemApprovalRuleAll = "all"
	ItemApprovalRuleMin = "min"
)

// What a reviewer decides
const (
	ItemApprovalApprove        = "approved"
	ItemApprovalRequestChanges = "changes_requested"
)

// ItemApprovalReviewer is someone asked to sign off a requirement, and what they decided that still stands
type ItemApprovalReviewer struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// Decision is what they last decided, empty when they haven't
	Decision string `json:"decision"`
	// Stale is whether the requirement was changed since, by enough to need the decision again
	Stale bool `json:"stale"`
}

// ItemApprovalDecision is one decision on a version of a requirement, kept as history
type ItemApprovalDecision struct {
	ID string `json:"id"`
	// UserID is empty when their account is gone
	UserID   string    `json:"userId"`
	Name     string    `json:"name"`
	Version  int       `json:"version"`
	Decision string    `json:"decision"`
	Comment  string    `json:"comment"`
	At       time.Time `json:"createdAt"`
	// Current is whether it still counts, as the requirement hasn't changed by enough since
	Current bool `json:"current"`
}

// ItemApproval is the sign off of a requirement
type ItemApproval struct {
	// Enabled is whether the project asks for sign off of its requirements
	Enabled bool `json:"enabled"`
	// Status is empty for a requirement with no reviewers
	Status string `json:"status"`
	// Rule is all, or min for at least Min of the reviewers
	Rule string `json:"rule"`
	Min  int    `json:"min"`
	// Tolerance is how many characters a save may change the title and description by without taking decisions back,
	// 0 for any
	Tolerance int `json:"tolerance"`
	// Requested is whether the reviewers were asked
	Requested bool `json:"requested"`
	// Changed is whether the requirement shows as changed since it was approved
	Changed bool `json:"changed"`
	// Version is the requirement's, which decisions are made on
	Version   int                     `json:"version"`
	Reviewers []*ItemApprovalReviewer `json:"reviewers"`
	History   []*ItemApprovalDecision `json:"history"`
}

// ItemApprovalSettings is who signs a requirement off and how
type ItemApprovalSettings struct {
	ReviewerIDs []string
	Rule        string
	Min         int
	Tolerance   int
}

// Normalize checks the settings, leaving each reviewer once
func (s *ItemApprovalSettings) Normalize() error {
	if s.Rule == "" {
		s.Rule = ItemApprovalRuleAll
	}
	if s.Rule != ItemApprovalRuleAll && s.Rule != ItemApprovalRuleMin {
		return ErrItemApprovalInvalid
	}
	ids := make([]string, 0, len(s.ReviewerIDs))
	for _, id := range s.ReviewerIDs {
		id = strings.ToLower(id)
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	s.ReviewerIDs = ids
	if len(ids) > ItemApprovalMaxReviewers {
		return ErrItemApprovalInvalid
	}
	if s.Min == 0 {
		s.Min = 1
	}
	if s.Min < 1 || s.Min > ItemApprovalMaxReviewers || s.Tolerance < 0 || s.Tolerance > ItemApprovalMaxTolerance {
		return ErrItemApprovalInvalid
	}
	if s.Rule == ItemApprovalRuleMin && len(ids) > 0 && s.Min > len(ids) {
		return ErrItemApprovalInvalid
	}

	return nil
}

// ItemApprovalDecisionInput is what a reviewer decides
type ItemApprovalDecisionInput struct {
	// Version is the one of the requirement they read, which must still be its
	Version  int
	Decision string
	Comment  string
}

// Normalize checks the decision. Asking for changes needs a reason.
func (d *ItemApprovalDecisionInput) Normalize() error {
	d.Comment = strings.TrimSpace(strings.ToValidUTF8(d.Comment, ""))
	if d.Decision != ItemApprovalApprove && d.Decision != ItemApprovalRequestChanges {
		return ErrItemApprovalInvalid
	}
	if utf8.RuneCountInString(d.Comment) > ItemApprovalCommentMaxLength || d.Version < 1 ||
		(d.Decision == ItemApprovalRequestChanges && d.Comment == "") {
		return ErrItemApprovalInvalid
	}

	return nil
}
