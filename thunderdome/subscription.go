package thunderdome

import (
	"errors"
	"time"
)

type Subscription struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	TeamID         string    `json:"team_id"`
	OrganizationID string    `json:"organization_id"`
	CustomerID     string    `json:"customer_id"`
	SubscriptionID string    `json:"subscription_id"`
	Active         bool      `json:"active"`
	Expires        time.Time `json:"expires"`
	Type           string    `json:"type"`
	CreatedDate    time.Time `json:"created_date"`
	UpdatedDate    time.Time `json:"updated_date"`
	User           User      `json:"user"`
}

// The statuses and types subscriptions can be listed by.
const (
	// SubscriptionStatusActive is turned on and not yet expired, including those expiring soon
	SubscriptionStatusActive = "active"
	// SubscriptionStatusExpiring is active and expires within SubscriptionExpiringDays
	SubscriptionStatusExpiring = "expiring"
	// SubscriptionStatusExpired is turned on but past its expiry
	SubscriptionStatusExpired = "expired"
	// SubscriptionStatusInactive is turned off, whatever its expiry
	SubscriptionStatusInactive = "inactive"

	SubscriptionExpiringDays = 30

	SubscriptionTypeUser         = "user"
	SubscriptionTypeTeam         = "team"
	SubscriptionTypeOrganization = "organization"
)

// SubscriptionFilter narrows a list of subscriptions, empty fields match everything.
type SubscriptionFilter struct {
	Status string
	Type   string
	// UserID matches the user who bought the subscription
	UserID string
	// TeamID matches the team's own subscriptions and those of the organization that covers it
	TeamID         string
	OrganizationID string
}

// ErrSubscriptionUserNotRegistered is for a subscription owner who is a guest or does not exist
var ErrSubscriptionUserNotRegistered = errors.New("SUBSCRIPTION_USER_NOT_REGISTERED")
