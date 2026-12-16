package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrWikiRunbookInvalid is returned for a severity, date or service that a runbook can't have
	ErrWikiRunbookInvalid = errors.New("WIKI_RUNBOOK_INVALID")
	// ErrWikiRunbookLimitReached is returned when a runbook is for as many services as it may be
	ErrWikiRunbookLimitReached = errors.New("WIKI_RUNBOOK_LIMIT_REACHED")
)

const (
	// WikiRunbookMaxRows is the most runbooks the list shows
	WikiRunbookMaxRows = 500
	// WikiRunbookMaxServices is the most services a runbook is for
	WikiRunbookMaxServices = 20
	// WikiRunbookMaxIncidents is the most incidents a runbook lists as having used it
	WikiRunbookMaxIncidents = 20
	// WikiRunbookDefaultUntestedDays is how long a runbook may go untested before the report lists it
	WikiRunbookDefaultUntestedDays = 90
	// WikiRunbookMaxUntestedDays is the longest stretch the report of untested runbooks can be asked for
	WikiRunbookMaxUntestedDays = 3650
)

// WikiRunbookServiceFilterNone is the service filter that lists the runbooks that are for no service
const WikiRunbookServiceFilterNone = "none"

// WikiRunbookService is a service of the catalog that a runbook is for
type WikiRunbookService struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Lifecycle string `json:"lifecycle"`
	// Path is the address of the service in the app, which depends on whose catalog it is in
	Path string `json:"path"`
}

// WikiRunbookIncident is an incident that a runbook was used in
type WikiRunbookIncident struct {
	ItemID    string `json:"itemId"`
	ProjectID string `json:"projectId"`
	Key       string `json:"key"`
	Title     string `json:"title"`
	Severity  string `json:"severity"`
}

// WikiRunbook is what makes a page a runbook
type WikiRunbook struct {
	// Severity is the worst incident it is meant for, sev1 to sev4, or empty for any
	Severity string `json:"severity"`
	// LastTestedOn is the day someone last followed it through, as YYYY-MM-DD, empty for never
	LastTestedOn string `json:"lastTestedOn"`
	// Services are the services of the catalog it is for, those the reader can see
	Services []WikiRunbookService `json:"services"`
	// Incidents are those that used it, the latest first, of the projects the reader can open
	Incidents []WikiRunbookIncident `json:"incidents"`
}

// WikiRunbookInput is a change to a runbook
type WikiRunbookInput struct {
	Severity string
	// LastTestedOn is YYYY-MM-DD, or empty for never
	LastTestedOn string
	// ServiceIDs replaces the services it is for when it is not nil
	ServiceIDs *[]string
}

// Normalize checks the input
func (r *WikiRunbookInput) Normalize() error {
	r.Severity = strings.ToLower(strings.TrimSpace(r.Severity))
	r.LastTestedOn = strings.TrimSpace(r.LastTestedOn)
	if r.Severity != "" && !slices.Contains(IncidentSeverities, r.Severity) {
		return ErrWikiRunbookInvalid
	}
	if r.LastTestedOn != "" {
		day, err := time.Parse(time.DateOnly, r.LastTestedOn)
		if err != nil {
			return ErrWikiRunbookInvalid
		}
		// a test can't have happened in the future, whatever the time zone is
		if day.After(time.Now().UTC().AddDate(0, 0, 2)) {
			return ErrWikiRunbookInvalid
		}
	}
	if r.ServiceIDs != nil {
		if len(*r.ServiceIDs) > WikiRunbookMaxServices {
			return ErrWikiRunbookLimitReached
		}
		seen := make(map[string]bool, len(*r.ServiceIDs))
		for _, id := range *r.ServiceIDs {
			if _, err := uuid.Parse(id); err != nil {
				return ErrWikiRunbookInvalid
			}
			if seen[id] {
				return ErrWikiRunbookInvalid
			}
			seen[id] = true
		}
	}

	return nil
}

// WikiRunbookQuery says which runbooks the list shows
type WikiRunbookQuery struct {
	// ServiceID is a service of the catalog, or WikiRunbookServiceFilterNone, empty for any
	ServiceID string
	// Label is a wiki label's name, matched ignoring case
	Label string
	// Severity is sev1 to sev4, empty for any
	Severity string
	// UntestedDays lists only runbooks not tested in that many days, or never, 0 for all of them
	UntestedDays int
}

// Normalize checks the query
func (q *WikiRunbookQuery) Normalize() error {
	q.ServiceID = strings.TrimSpace(q.ServiceID)
	q.Severity = strings.ToLower(strings.TrimSpace(q.Severity))
	if q.Severity != "" && !slices.Contains(IncidentSeverities, q.Severity) {
		return ErrWikiRunbookInvalid
	}
	if q.ServiceID != "" && q.ServiceID != WikiRunbookServiceFilterNone {
		if _, err := uuid.Parse(q.ServiceID); err != nil {
			return ErrWikiRunbookInvalid
		}
	}
	if q.UntestedDays < 0 || q.UntestedDays > WikiRunbookMaxUntestedDays {
		return ErrWikiRunbookInvalid
	}

	return nil
}

// WikiRunbookRow is a runbook as the list shows it
type WikiRunbookRow struct {
	PageID string `json:"pageId"`
	Title  string `json:"title"`
	Icon   string `json:"icon"`
	// Severity is empty for a runbook that is for any
	Severity string `json:"severity"`
	// LastTestedOn is YYYY-MM-DD, empty for never
	LastTestedOn string `json:"lastTestedOn"`
	// TestedDays is how many days ago it was tested, -1 for never
	TestedDays int `json:"testedDays"`
	// Verification is unverified, verified, expiring or expired, as the page's is
	Verification  string `json:"verification"`
	VerifiedUntil string `json:"verifiedUntil"`
	// OwnerName is empty when the page's owner has no account
	OwnerName string               `json:"ownerName"`
	Labels    []string             `json:"labels"`
	Services  []WikiRunbookService `json:"services"`
}
