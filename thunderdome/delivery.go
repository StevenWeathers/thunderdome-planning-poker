package thunderdome

import (
	"errors"
	"time"
)

// The queues of what is sent in the background and tried again when it fails: email, the deliveries of outbound
// webhooks and the jobs of connections to other tools
const (
	DeliveryQueueInvite       = "invite"
	DeliveryQueueNotification = "notification"
	DeliveryQueueFeedback     = "feedback"
	DeliveryQueueEmail        = "email"
	DeliveryQueueWebhook      = "webhook"
	DeliveryQueueIntegration  = "integration"
)

// How many times sending a queued email is tried before it is given up on. Invites have a setting instead.
const (
	ItemEmailMaxAttempts     = 5
	FeedbackEmailMaxAttempts = 5
)

// What holds back something that is waiting to be sent
const (
	// DeliveryStateRunning is a job being run, which can't be retried or discarded until it ends
	DeliveryStateRunning = "running"
	// DeliveryStateHeld is a delivery to a webhook that is turned off, or of an archived project
	DeliveryStateHeld = "held"
)

var (
	// ErrDeliveryNotFound is for what is not waiting to be sent
	ErrDeliveryNotFound = errors.New("DELIVERY_NOT_FOUND")
	// ErrDeliveryRunning is for a job that is being run
	ErrDeliveryRunning = errors.New("DELIVERY_RUNNING")
)

// DeliveryQueueSummary counts what waits in a queue
type DeliveryQueueSummary struct {
	Queue   string `json:"queue"`
	Pending int    `json:"pending"`
	Failed  int    `json:"failed"`
} //	@name	DeliveryQueueSummary

// DeliveryItem is something that has not been sent. It never holds the message, payload, secrets or links.
type DeliveryItem struct {
	ID string `json:"id"`
	// Recipient is the email address, or the host that a webhook delivery or job is sent to
	Recipient string `json:"recipient"`
	// Type is the kind of invite, the type of notification, the status of a feedback post, the webhook event or the
	// kind of job
	Type     string `json:"type"`
	Attempts int    `json:"attempts"`
	// Failed is whether the attempts are used up, so that it won't be sent unless it is retried
	Failed          bool       `json:"failed"`
	LastAttemptDate *time.Time `json:"lastAttemptDate"`
	Error           string     `json:"error"`
	CreatedDate     time.Time  `json:"createdDate"`
	// Owner is the name of the project that a webhook delivery or job is of, or of what else owns it
	Owner string `json:"owner,omitempty"`
	// OwnerType is project, organization, department, team or game
	OwnerType string `json:"ownerType,omitempty"`
	// Provider is the tool a job is sent to
	Provider string `json:"provider,omitempty"`
	// Status is what a webhook endpoint last answered with
	Status int `json:"status,omitempty"`
	// Reason is the code for why a job was not sent
	Reason string `json:"reason,omitempty"`
	// State is running or held, and empty otherwise
	State           string     `json:"state,omitempty"`
	NextAttemptDate *time.Time `json:"nextAttemptDate,omitempty"`
	// URL is where it is sent, which can carry secrets and so is never part of a response
	URL string `json:"-"`
} //	@name	DeliveryItem

// InviteKinds are the kinds of invite that are emailed, those of what is turned off wait until it is turned on
func InviteKinds(organizationsEnabled bool, projectsEnabled bool) []string {
	kinds := []string{InviteKindTeam}
	if organizationsEnabled {
		kinds = append(kinds, InviteKindOrganization, InviteKindDepartment)
	}
	if projectsEnabled {
		kinds = append(kinds, InviteKindProject)
	}

	return kinds
}
