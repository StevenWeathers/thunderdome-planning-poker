package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// WikiApprovalMaxReviewers is the most people who are asked to sign off a page
	WikiApprovalMaxReviewers = 20
	// WikiApprovalCommentMaxLength is the longest comment on a decision, in characters
	WikiApprovalCommentMaxLength = 2000
	// WikiApprovalMaxTolerance is the most characters a save may change a page by and leave decisions as they are
	WikiApprovalMaxTolerance = 10000
)

var (
	// ErrWikiApprovalInvalid is returned for reviewers, a rule or a decision that can't be used
	ErrWikiApprovalInvalid = errors.New("WIKI_APPROVAL_INVALID")
	// ErrWikiApprovalNotReviewer is returned when someone who isn't a reviewer of a page decides on it
	ErrWikiApprovalNotReviewer = errors.New("WIKI_APPROVAL_NOT_REVIEWER")
	// ErrWikiApprovalNotRequested is returned when a decision is made on a page that sign off hasn't been asked for
	ErrWikiApprovalNotRequested = errors.New("WIKI_APPROVAL_NOT_REQUESTED")
	// ErrWikiApprovalVersionChanged is returned when a decision is on a version that is no longer the page's
	ErrWikiApprovalVersionChanged = errors.New("WIKI_APPROVAL_VERSION_CHANGED")
	// ErrWikiApprovalOwnPage is returned when the owner of a page, who isn't an admin, approves it themselves
	ErrWikiApprovalOwnPage = errors.New("WIKI_APPROVAL_OWN_PAGE")
)

// The states of a page's sign off. A page with no reviewers has none.
const (
	WikiApprovalNone             = ""
	WikiApprovalDraft            = "draft"
	WikiApprovalInReview         = "in_review"
	WikiApprovalApproved         = "approved"
	WikiApprovalChangesRequested = "changes_requested"
)

// WikiApprovalStatuses are the states a page's sign off can be searched by
var WikiApprovalStatuses = []string{
	WikiApprovalDraft, WikiApprovalInReview, WikiApprovalApproved, WikiApprovalChangesRequested,
}

// How many reviewers must approve a page
const (
	WikiApprovalRuleAll = "all"
	WikiApprovalRuleMin = "min"
)

// What a reviewer decides
const (
	WikiApprovalApprove        = "approved"
	WikiApprovalRequestChanges = "changes_requested"
)

// WikiApprovalReviewer is someone asked to sign off a page, and what they decided that still stands
type WikiApprovalReviewer struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// Decision is what they last decided, empty when they haven't
	Decision string `json:"decision"`
	// Stale is whether the page was changed since, by enough to need the decision again
	Stale bool `json:"stale"`
}

// WikiApprovalDecision is one decision on a version of a page, kept as history
type WikiApprovalDecision struct {
	ID string `json:"id"`
	// UserID is empty when their account is gone
	UserID   string    `json:"userId"`
	Name     string    `json:"name"`
	Version  int       `json:"version"`
	Decision string    `json:"decision"`
	Comment  string    `json:"comment"`
	At       time.Time `json:"createdAt"`
	// Current is whether it still counts, as the page hasn't changed by enough since
	Current bool `json:"current"`
}

// WikiApproval is the sign off of a page
type WikiApproval struct {
	// Status is empty for a page with no reviewers
	Status string `json:"status"`
	// Rule is all, or min for at least Min of the reviewers
	Rule string `json:"rule"`
	Min  int    `json:"min"`
	// Tolerance is how many characters of the text a save may change, since the version decided on, without taking
	// decisions back, 0 for any
	Tolerance int `json:"tolerance"`
	// Requested is whether the reviewers were asked
	Requested bool `json:"requested"`
	// Changed is whether the page shows as changed since it was approved
	Changed bool `json:"changed"`
	// Version is the page's, which decisions are made on
	Version   int                     `json:"version"`
	Reviewers []*WikiApprovalReviewer `json:"reviewers"`
	History   []*WikiApprovalDecision `json:"history"`
}

// WikiApprovalSettings is who signs a page off and how
type WikiApprovalSettings struct {
	ReviewerIDs []string
	Rule        string
	Min         int
	Tolerance   int
}

// Normalize checks the settings, leaving each reviewer once
func (s *WikiApprovalSettings) Normalize() error {
	if s.Rule == "" {
		s.Rule = WikiApprovalRuleAll
	}
	if s.Rule != WikiApprovalRuleAll && s.Rule != WikiApprovalRuleMin {
		return ErrWikiApprovalInvalid
	}
	ids := make([]string, 0, len(s.ReviewerIDs))
	for _, id := range s.ReviewerIDs {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	s.ReviewerIDs = ids
	if len(ids) > WikiApprovalMaxReviewers {
		return ErrWikiApprovalInvalid
	}
	if s.Min == 0 {
		s.Min = 1
	}
	if s.Min < 1 || s.Min > WikiApprovalMaxReviewers || s.Tolerance < 0 || s.Tolerance > WikiApprovalMaxTolerance {
		return ErrWikiApprovalInvalid
	}
	if s.Rule == WikiApprovalRuleMin && len(ids) > 0 && s.Min > len(ids) {
		return ErrWikiApprovalInvalid
	}

	return nil
}

// WikiApprovalDecisionInput is what a reviewer decides
type WikiApprovalDecisionInput struct {
	// Version is the one of the page they read, which must still be its
	Version  int
	Decision string
	Comment  string
}

// Normalize checks the decision. Asking for changes needs a reason.
func (d *WikiApprovalDecisionInput) Normalize() error {
	d.Comment = strings.TrimSpace(strings.ToValidUTF8(d.Comment, ""))
	if d.Decision != WikiApprovalApprove && d.Decision != WikiApprovalRequestChanges {
		return ErrWikiApprovalInvalid
	}
	if utf8.RuneCountInString(d.Comment) > WikiApprovalCommentMaxLength || d.Version < 1 ||
		(d.Decision == WikiApprovalRequestChanges && d.Comment == "") {
		return ErrWikiApprovalInvalid
	}

	return nil
}
