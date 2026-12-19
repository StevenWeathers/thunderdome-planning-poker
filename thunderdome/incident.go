package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// IncidentEventMaxPerItem is the most notes the timeline of an incident has
	IncidentEventMaxPerItem = 200
	// IncidentEventNoteMaxLength is the longest note of a timeline, in characters
	IncidentEventNoteMaxLength = 1000
	// IncidentMaxServices is the most services an incident affects
	IncidentMaxServices = 20
	// IncidentMaxRunbooks is the most runbooks an incident lists as used
	IncidentMaxRunbooks = 20
	// IncidentActionMaxPerItem is the most work items a postmortem makes for one incident
	IncidentActionMaxPerItem = 50
	// IncidentReportMaxDays is the longest stretch the incident report covers
	IncidentReportMaxDays = 730
	// IncidentReportDefaultDays is the stretch the incident report covers unless it is asked for another
	IncidentReportDefaultDays = 90
	// IncidentReportListLimit is the most incidents the report lists
	IncidentReportListLimit = 500
	// IncidentRepeatMinimum is how many incidents in the stretch make a service one that repeats
	IncidentRepeatMinimum = 2
)

// How bad an incident is, sev1 being the worst
const (
	IncidentSeverity1 = "sev1"
	IncidentSeverity2 = "sev2"
	IncidentSeverity3 = "sev3"
	IncidentSeverity4 = "sev4"
)

// IncidentSeverities are the severities an incident may have, the worst first
var IncidentSeverities = []string{IncidentSeverity1, IncidentSeverity2, IncidentSeverity3, IncidentSeverity4}

// IncidentDefaultSeverity is the severity of an incident until it is set
const IncidentDefaultSeverity = IncidentSeverity3

var (
	// ErrIncidentNotFound is returned when the item isn't an incident
	ErrIncidentNotFound = errors.New("INCIDENT_NOT_FOUND")
	// ErrIncidentInvalid is returned when an incident has a severity that isn't one of the choices, times out of order,
	// or a lead who isn't in the project, or affects services that can't be named
	ErrIncidentInvalid = errors.New("INCIDENT_INVALID")
	// ErrIncidentEventNotFound is returned when the incident has no such note
	ErrIncidentEventNotFound = errors.New("INCIDENT_EVENT_NOT_FOUND")
	// ErrIncidentEventInvalid is returned when a note has no text, text that is too long, or no time
	ErrIncidentEventInvalid = errors.New("INCIDENT_EVENT_INVALID")
	// ErrIncidentLimitReached is returned when an incident has as many notes, services or action items as it may
	ErrIncidentLimitReached = errors.New("INCIDENT_LIMIT_REACHED")
	// ErrIncidentRunbookInvalid is returned when a page named as a runbook used isn't a runbook the viewer can read
	ErrIncidentRunbookInvalid = errors.New("INCIDENT_RUNBOOK_INVALID")
	// ErrIncidentPostmortemInvalid is returned when the page named as the postmortem isn't a page of the project's wiki
	ErrIncidentPostmortemInvalid = errors.New("INCIDENT_POSTMORTEM_INVALID")
)

// IncidentService is a service an incident affects
type IncidentService struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Lifecycle string `json:"lifecycle"`
}

// IncidentPostmortem is the wiki page a postmortem is written in
type IncidentPostmortem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// IncidentRunbook is a runbook, a wiki page, that was used to respond to an incident
type IncidentRunbook struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Severity is the worst incident the runbook is for, empty for any
	Severity string `json:"severity"`
	// LastTestedOn is the day it was last followed through, as YYYY-MM-DD, empty for never
	LastTestedOn string `json:"lastTestedOn"`
	// Verification is unverified, verified, expiring or expired, as the page's is, which says whether to trust it
	Verification string `json:"verification"`
	// WikiOwner is the address the page's wiki is at, such as /projects/{id} or /team/{id}
	WikiOwner string `json:"wikiOwner"`
	// ForServices is whether it is for a service the incident affects, which is how the runbooks offered are ordered
	ForServices bool `json:"forServices"`
}

// Incident is what an incident work item holds besides the item itself
type Incident struct {
	ItemID string `json:"itemId"`
	// Severity is sev1 to sev4, sev1 being the worst
	Severity string `json:"severity"`
	// StartedAt is when the disruption began and DetectedAt when it was noticed
	StartedAt  time.Time `json:"startedAt"`
	DetectedAt time.Time `json:"detectedAt"`
	// ResolvedAt is empty while the incident is open. It is set when the item moves to a status that is done.
	ResolvedAt *time.Time `json:"resolvedAt"`
	// LeadID is who leads the response, nil when nobody does or their account is gone
	LeadID   *string `json:"leadId"`
	LeadName string  `json:"leadName"`
	// LeadDisabled is set while they are disabled where the project belongs
	LeadDisabled bool `json:"leadDisabled,omitempty"`
	// Services are the services of the catalog the incident affects
	Services []IncidentService `json:"services"`
	// Runbooks are the runbooks used to respond to the incident, those the viewer can read
	Runbooks []IncidentRunbook `json:"runbooks"`
	// Postmortem is the page the postmortem is written in, nil before it is made
	Postmortem *IncidentPostmortem `json:"postmortem"`
	// TimeToDetect is the seconds from the start to the detection, and TimeToResolve those from the detection to the
	// resolution, nil while the incident is open
	TimeToDetectSeconds  int64  `json:"timeToDetectSeconds"`
	TimeToResolveSeconds *int64 `json:"timeToResolveSeconds"`
}

// IncidentInput changes some of an incident's fields, the nil ones stay as they are
type IncidentInput struct {
	Severity   *string    `json:"severity"`
	StartedAt  *time.Time `json:"startedAt"`
	DetectedAt *time.Time `json:"detectedAt"`
	// ResolvedAt is set to resolve the incident at that time, ClearResolvedAt to reopen it
	ResolvedAt      *time.Time `json:"resolvedAt"`
	ClearResolvedAt bool       `json:"clearResolvedAt"`
	// LeadID is the lead, an empty one removing them
	LeadID *string `json:"leadId"`
	// ServiceIDs replaces the services the incident affects when it is not nil
	ServiceIDs *[]string `json:"serviceIds"`
	// PostmortemPageID is the page of the project's wiki the postmortem is written in, an empty one unlinking it
	PostmortemPageID *string `json:"postmortemPageId"`
	// RunbookIDs replaces the runbooks, wiki pages, that were used when it is not nil
	RunbookIDs *[]string `json:"runbookIds"`
}

// Normalize checks what the input holds that doesn't depend on the incident
func (i *IncidentInput) Normalize() error {
	if i.Severity != nil && !slices.Contains(IncidentSeverities, *i.Severity) {
		return ErrIncidentInvalid
	}
	if i.ServiceIDs != nil {
		if len(*i.ServiceIDs) > IncidentMaxServices {
			return ErrIncidentLimitReached
		}
		seen := make(map[string]bool, len(*i.ServiceIDs))
		for _, id := range *i.ServiceIDs {
			if seen[id] {
				return ErrIncidentInvalid
			}
			seen[id] = true
		}
	}
	if i.RunbookIDs != nil {
		if len(*i.RunbookIDs) > IncidentMaxRunbooks {
			return ErrIncidentLimitReached
		}
		seen := make(map[string]bool, len(*i.RunbookIDs))
		for _, id := range *i.RunbookIDs {
			if seen[id] {
				return ErrIncidentInvalid
			}
			seen[id] = true
		}
	}
	if i.ResolvedAt != nil && i.ClearResolvedAt {
		return ErrIncidentInvalid
	}

	return nil
}

// CheckIncidentTimes makes sure the disruption began before it was noticed, which came before it was resolved
func CheckIncidentTimes(startedAt time.Time, detectedAt time.Time, resolvedAt *time.Time) error {
	if startedAt.After(detectedAt) {
		return ErrIncidentInvalid
	}
	if resolvedAt != nil && resolvedAt.Before(detectedAt) {
		return ErrIncidentInvalid
	}

	return nil
}

// IncidentEvent is a note on the timeline of an incident, at the time it happened
type IncidentEvent struct {
	ID         string    `json:"id"`
	ItemID     string    `json:"itemId"`
	OccurredAt time.Time `json:"occurredAt"`
	Note       string    `json:"note"`
	// CreatedBy is who wrote it, nil when their account is gone, and CreatedByName their name
	CreatedBy     *string   `json:"createdBy"`
	CreatedByName string    `json:"createdByName"`
	CreatedAt     time.Time `json:"createdAt"`
}

// IncidentEventInput is what a note is written with
type IncidentEventInput struct {
	// OccurredAt is when it happened
	OccurredAt time.Time `json:"occurredAt"`
	Note       string    `json:"note"`
}

// NormalizeIncidentEventNote tidies a note and checks its length
func NormalizeIncidentEventNote(note string) (string, error) {
	note = strings.TrimSpace(strings.ToValidUTF8(note, ""))
	if note == "" || utf8.RuneCountInString(note) > IncidentEventNoteMaxLength {
		return "", ErrIncidentEventInvalid
	}

	return note, nil
}

// Normalize tidies the note and checks it has a time
func (e *IncidentEventInput) Normalize() error {
	note, err := NormalizeIncidentEventNote(e.Note)
	if err != nil {
		return err
	}
	e.Note = note
	if e.OccurredAt.IsZero() {
		return ErrIncidentEventInvalid
	}

	return nil
}

// IncidentEventPatch changes a note, the nil fields stay as they are
type IncidentEventPatch struct {
	OccurredAt *time.Time
	Note       *string
}

// IncidentActionInput is a work item to make from the postmortem of an incident
type IncidentActionInput struct {
	Title string `json:"title"`
}

// IncidentAction is a work item made from the postmortem of an incident
type IncidentAction struct {
	Item LinkedItem `json:"item"`
}

// IncidentReportSeverity is the incidents of a severity in the stretch the report covers
type IncidentReportSeverity struct {
	Severity string `json:"severity"`
	Count    int    `json:"count"`
	// MeanTimeToResolveSeconds is nil when none of them is resolved
	MeanTimeToResolveSeconds *int64 `json:"meanTimeToResolveSeconds"`
}

// IncidentReportMonth is the incidents detected in a month, as YYYY-MM
type IncidentReportMonth struct {
	Month                    string `json:"month"`
	Count                    int    `json:"count"`
	MeanTimeToResolveSeconds *int64 `json:"meanTimeToResolveSeconds"`
}

// IncidentReportService is a service that has had incidents more than once in the stretch
type IncidentReportService struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// IncidentSummary is an incident as the report lists it
type IncidentSummary struct {
	LinkedItem
	Severity   string     `json:"severity"`
	DetectedAt time.Time  `json:"detectedAt"`
	ResolvedAt *time.Time `json:"resolvedAt"`
	// TimeToResolveSeconds is nil while the incident is open
	TimeToResolveSeconds *int64 `json:"timeToResolveSeconds"`
	HasPostmortem        bool   `json:"hasPostmortem"`
}

// IncidentReport is how many incidents a project had in a stretch, how bad, how long they took to resolve, and which
// services had them again and again
type IncidentReport struct {
	Days     int `json:"days"`
	Total    int `json:"total"`
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	// MeanTimeToDetectSeconds and MeanTimeToResolveSeconds are nil when no incident is resolved
	MeanTimeToDetectSeconds  *int64                    `json:"meanTimeToDetectSeconds"`
	MeanTimeToResolveSeconds *int64                    `json:"meanTimeToResolveSeconds"`
	BySeverity               []*IncidentReportSeverity `json:"bySeverity"`
	ByMonth                  []*IncidentReportMonth    `json:"byMonth"`
	RepeatServices           []*IncidentReportService  `json:"repeatServices"`
	Incidents                []*IncidentSummary        `json:"incidents"`
	// IncidentsTruncated is set when there are more incidents than are listed
	IncidentsTruncated bool `json:"incidentsTruncated"`
}
