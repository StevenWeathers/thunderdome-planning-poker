package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
)

var (
	// ErrWikiDecisionInvalid is returned for a status, date or replaced record that can't be used
	ErrWikiDecisionInvalid = errors.New("WIKI_DECISION_INVALID")
	// ErrWikiDecisionNeedsApproval is returned when a record that has reviewers is accepted before they approve it
	ErrWikiDecisionNeedsApproval = errors.New("WIKI_DECISION_NEEDS_APPROVAL")
)

// WikiDecisionMaxRows is the most records the decision log shows
const WikiDecisionMaxRows = 500

// The statuses of a decision record
const (
	WikiDecisionProposed   = "proposed"
	WikiDecisionAccepted   = "accepted"
	WikiDecisionRejected   = "rejected"
	WikiDecisionDeprecated = "deprecated"
	WikiDecisionSuperseded = "superseded"
)

// WikiDecisionStatuses are the statuses of a decision record, in the order a record goes through them
var WikiDecisionStatuses = []string{
	WikiDecisionProposed, WikiDecisionAccepted, WikiDecisionRejected, WikiDecisionDeprecated, WikiDecisionSuperseded,
}

// WikiDecisionLink names a decision record to link to
type WikiDecisionLink struct {
	PageID string `json:"pageId"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// WikiDecision is what makes a page a decision record
type WikiDecision struct {
	// Number counts the records of the wiki, and isn't reused
	Number int    `json:"number"`
	Status string `json:"status"`
	// DecidedOn is the day it was decided, as YYYY-MM-DD, empty for none
	DecidedOn string `json:"decidedOn"`
	// Supersedes is the record this one replaces, when the reader can open it
	Supersedes *WikiDecisionLink `json:"supersedes"`
	// SupersededBy are the records that replace this one which the reader can open, the latest first
	SupersededBy []*WikiDecisionLink `json:"supersededBy"`
}

// WikiDecisionInput is a change to a decision record
type WikiDecisionInput struct {
	Status string
	// DecidedOn is YYYY-MM-DD, empty to set it when the record is accepted or rejected
	DecidedOn string
	// SupersedesID is the page of the record this one replaces, empty for none
	SupersedesID string
}

// Normalize checks the input
func (d *WikiDecisionInput) Normalize() error {
	d.Status = strings.ToLower(strings.TrimSpace(d.Status))
	d.DecidedOn = strings.TrimSpace(d.DecidedOn)
	d.SupersedesID = strings.TrimSpace(d.SupersedesID)
	if d.Status == "" {
		d.Status = WikiDecisionProposed
	}
	if !slices.Contains(WikiDecisionStatuses, d.Status) {
		return ErrWikiDecisionInvalid
	}
	if d.DecidedOn != "" {
		if _, err := time.Parse(time.DateOnly, d.DecidedOn); err != nil {
			return ErrWikiDecisionInvalid
		}
	}

	return nil
}

// WikiDecisionQuery says which records the decision log lists
type WikiDecisionQuery struct {
	// Status is one of WikiDecisionStatuses, empty for any
	Status string
	// Label is a wiki label's name, matched ignoring case
	Label string
}

// WikiDecisionRow is a record as the decision log shows it
type WikiDecisionRow struct {
	PageID string `json:"pageId"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	Icon   string `json:"icon"`
	Status string `json:"status"`
	// Date is the day it was decided, or when it was made until it is, as YYYY-MM-DD
	Date string `json:"date"`
	// OwnerName is empty when the page's owner has no account
	OwnerName string   `json:"ownerName"`
	Labels    []string `json:"labels"`
	// SupersededByNumber is the number of the latest record that replaces it, 0 for none
	SupersededByNumber int `json:"supersededByNumber"`
}
