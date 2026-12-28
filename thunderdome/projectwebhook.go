package thunderdome

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
)

// The events a project can tell an outside endpoint of
const (
	WebhookEventItemCreated       = "item.created"
	WebhookEventItemUpdated       = "item.updated"
	WebhookEventItemStatusChanged = "item.status_changed"
	WebhookEventItemDeleted       = "item.deleted"
	WebhookEventItemCommented     = "item.commented"
	// the sign off of a requirement, asked of its reviewers and decided by one
	WebhookEventItemApprovalRequested = "item.approval_requested"
	WebhookEventItemApprovalDecided   = "item.approval_decided"
	WebhookEventSprintStarted         = "sprint.started"
	WebhookEventSprintCompleted       = "sprint.completed"
	WebhookEventReleaseReleased       = "release.released"
	// the first time the notes of a release are published
	WebhookEventReleaseNotesPublished = "release.notes_published"
	// a test run is started and closed, and results are recorded in it
	WebhookEventTestRunCreated     = "test.run_created"
	WebhookEventTestRunClosed      = "test.run_closed"
	WebhookEventTestResultRecorded = "test.result_recorded"
	WebhookEventWikiPageCreated    = "wiki.page_created"
	WebhookEventWikiPageUpdated    = "wiki.page_updated"
	WebhookEventWikiPageMoved      = "wiki.page_moved"
	WebhookEventWikiPageDeleted    = "wiki.page_deleted"
	WebhookEventWikiPageRestored   = "wiki.page_restored"
	// the sign off of a wiki page, asked of its reviewers and decided by one
	WebhookEventWikiApprovalRequested = "wiki.approval_requested"
	WebhookEventWikiApprovalDecided   = "wiki.approval_decided"
	// WebhookEventPing is sent to try an endpoint, it can't be chosen
	WebhookEventPing = "ping"
)

// WebhookEvents are the events an endpoint can choose
var WebhookEvents = []string{
	WebhookEventItemCreated, WebhookEventItemUpdated, WebhookEventItemStatusChanged, WebhookEventItemDeleted,
	WebhookEventItemCommented, WebhookEventItemApprovalRequested, WebhookEventItemApprovalDecided,
	WebhookEventSprintStarted, WebhookEventSprintCompleted, WebhookEventReleaseReleased,
	WebhookEventReleaseNotesPublished, WebhookEventTestRunCreated, WebhookEventTestRunClosed,
	WebhookEventTestResultRecorded, WebhookEventWikiPageCreated, WebhookEventWikiPageUpdated, WebhookEventWikiPageMoved, WebhookEventWikiPageDeleted,
	WebhookEventWikiPageRestored, WebhookEventWikiApprovalRequested, WebhookEventWikiApprovalDecided,
}

// Limits of a project's outbound webhooks
const (
	MaxProjectWebhooks  = 10
	MaxWebhookURLLength = 2048
)

// Why an endpoint was turned off by the sender
const (
	WebhookDisabledGone    = "gone"
	WebhookDisabledFailing = "failing"
)

var (
	// ErrWebhookNotFound is returned when the project has no such outbound webhook
	ErrWebhookNotFound = errors.New("OUTBOUND_WEBHOOK_NOT_FOUND")
	// ErrWebhookInvalid is returned when an outbound webhook has no valid address or events
	ErrWebhookInvalid = errors.New("OUTBOUND_WEBHOOK_INVALID")
	// ErrWebhookLimitReached is returned when a project has as many outbound webhooks as it can
	ErrWebhookLimitReached = errors.New("OUTBOUND_WEBHOOK_LIMIT_REACHED")
	// ErrWebhookDeliveryNotFound is returned when an outbound webhook has no such delivery
	ErrWebhookDeliveryNotFound = errors.New("OUTBOUND_WEBHOOK_DELIVERY_NOT_FOUND")
)

// ProjectWebhook is an address that a project, or the team, department or organization of a wiki, tells of what
// happens in it. Of the owner IDs only the owner's is set.
type ProjectWebhook struct {
	ID             string   `json:"id"`
	ProjectID      string   `json:"projectId,omitempty"`
	TeamID         string   `json:"teamId,omitempty"`
	DepartmentID   string   `json:"departmentId,omitempty"`
	OrganizationID string   `json:"organizationId,omitempty"`
	URL            string   `json:"url"`
	Events         []string `json:"events"`
	Active         bool     `json:"active"`
	// DisabledReason is why the sender turned it off, when it did
	DisabledReason string `json:"disabledReason"`
	// FailingSince is when its deliveries began failing without one getting through
	FailingSince *time.Time `json:"failingSince"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	// Secret signs what is sent, it is in the response to making or rotating only
	Secret string `json:"secret,omitempty"`
}

// WebhookDelivery is one try to tell an endpoint of an event
type WebhookDelivery struct {
	ID          string     `json:"id"`
	WebhookID   string     `json:"webhookId"`
	Event       string     `json:"event"`
	Attempts    int        `json:"attempts"`
	LastStatus  int        `json:"lastStatus"`
	LastError   string     `json:"lastError"`
	DeliveredAt *time.Time `json:"deliveredAt"`
	FailedAt    *time.Time `json:"failedAt"`
	// NextAttemptAt is when a delivery that is still waiting is tried next
	NextAttemptAt time.Time `json:"nextAttemptAt"`
	CreatedAt     time.Time `json:"createdAt"`
}

// QueuedWebhookDelivery is a delivery the sender has taken to send
type QueuedWebhookDelivery struct {
	ID        string
	WebhookID string
	URL       string
	Secret    string
	Event     string
	Payload   []byte
	Attempts  int
}

// WebhookResult is how a try to send ended
type WebhookResult struct {
	// Status is what the endpoint answered, 0 when it didn't
	Status int
	Error  string
	// Final is set when no more tries are made
	Final bool
}

// ValidWebhookURL tells if an address can be sent to, which takes http or https, a host and no credentials
func ValidWebhookURL(raw string) bool {
	if raw == "" || len(raw) > MaxWebhookURLLength {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}

	return u.Hostname() != "" && u.User == nil && u.Fragment == ""
}

// NormalizeWebhookEvents gives the events of an endpoint once each in the order they are listed, or false when there
// are none or one isn't known
func NormalizeWebhookEvents(events []string) ([]string, bool) {
	chosen := make([]string, 0, len(events))
	for _, event := range events {
		event = strings.TrimSpace(event)
		if !slices.Contains(WebhookEvents, event) {
			return nil, false
		}
		if !slices.Contains(chosen, event) {
			chosen = append(chosen, event)
		}
	}
	if len(chosen) == 0 {
		return nil, false
	}
	slices.SortFunc(chosen, func(a, b string) int {
		return slices.Index(WebhookEvents, a) - slices.Index(WebhookEvents, b)
	})

	return chosen, true
}

// WikiWebhookEvents are the events the endpoint of a team, department or organization can choose, which are those of
// its wiki
var WikiWebhookEvents = []string{
	WebhookEventWikiPageCreated, WebhookEventWikiPageUpdated, WebhookEventWikiPageMoved, WebhookEventWikiPageDeleted,
	WebhookEventWikiPageRestored, WebhookEventWikiApprovalRequested, WebhookEventWikiApprovalDecided,
}

// NormalizeWikiWebhookEvents is NormalizeWebhookEvents for the endpoint of a wiki that isn't a project's
func NormalizeWikiWebhookEvents(events []string) ([]string, bool) {
	chosen, ok := NormalizeWebhookEvents(events)
	if !ok {
		return nil, false
	}
	for _, event := range chosen {
		if !slices.Contains(WikiWebhookEvents, event) {
			return nil, false
		}
	}

	return chosen, true
}
