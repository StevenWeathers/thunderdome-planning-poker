package thunderdome

import (
	"errors"
	"time"
)

// The queues of email that is sent in the background and tried again when it fails
const (
	DeliveryQueueInvite       = "invite"
	DeliveryQueueNotification = "notification"
	DeliveryQueueFeedback     = "feedback"
	DeliveryQueueEmail        = "email"
)

// How many times sending a queued email is tried before it is given up on. Invites have a setting instead.
const (
	ItemEmailMaxAttempts     = 5
	FeedbackEmailMaxAttempts = 5
)

// ErrDeliveryNotFound is for an email that is not waiting to be sent
var ErrDeliveryNotFound = errors.New("DELIVERY_NOT_FOUND")

// DeliveryQueueSummary counts what waits in a queue of email
type DeliveryQueueSummary struct {
	Queue   string `json:"queue"`
	Pending int    `json:"pending"`
	Failed  int    `json:"failed"`
} //	@name	DeliveryQueueSummary

// DeliveryItem is an email that has not been sent. It never holds the message or its links.
type DeliveryItem struct {
	ID        string `json:"id"`
	Recipient string `json:"recipient"`
	// Type is the kind of invite, the type of notification or the status of a feedback post
	Type     string `json:"type"`
	Attempts int    `json:"attempts"`
	// Failed is whether the attempts are used up, so that it won't be sent unless it is retried
	Failed          bool       `json:"failed"`
	LastAttemptDate *time.Time `json:"lastAttemptDate"`
	Error           string     `json:"error"`
	CreatedDate     time.Time  `json:"createdDate"`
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
