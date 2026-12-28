package thunderdome

import "time"

// The emails that are queued to be tried again when sending them fails
const (
	EmailTypeMFARemoved          = "MFA_REMOVED"
	EmailTypeMFALockout          = "MFA_LOCKOUT"
	EmailTypePasskeyAdded        = "PASSKEY_ADDED"
	EmailTypePasskeyCloneWarning = "PASSKEY_CLONE_WARNING"
	EmailTypePasswordReset       = "PASSWORD_RESET"
	EmailTypePasswordUpdate      = "PASSWORD_UPDATE"
	EmailTypeEmailChanged        = "EMAIL_CHANGED"
	EmailTypeDeleteConfirmation  = "DELETE_CONFIRMATION"

	EmailTypeHealthCheckInvite       = "HEALTH_CHECK_INVITE"
	EmailTypeCheckinReminder         = "CHECKIN_REMINDER"
	EmailTypeTeamDigest              = "TEAM_DIGEST"
	EmailTypeRetroOverview           = "RETRO_OVERVIEW"
	EmailTypeSprintReviewSummary     = "SPRINT_REVIEW_SUMMARY"
	EmailTypeProjectAdded            = "PROJECT_ADDED"
	EmailTypeSupportTicketUpdate     = "SUPPORT_TICKET_UPDATE"
	EmailTypeSupportTicketNew        = "SUPPORT_TICKET_NEW"
	EmailTypeSupportTicketReply      = "SUPPORT_TICKET_REPLY"
	EmailTypeSubscriptionActive      = "SUBSCRIPTION_ACTIVE"
	EmailTypeSubscriptionDeactivated = "SUBSCRIPTION_DEACTIVATED"
)

// EmailTypesOff are the types of queued email of the features that are turned off, which are neither sent nor listed
func EmailTypesOff(retro bool, sprintReview bool, healthCheck bool, project bool, subscriptions bool) []string {
	off := make([]string, 0)
	if !retro {
		off = append(off, EmailTypeRetroOverview)
	}
	if !sprintReview {
		off = append(off, EmailTypeSprintReviewSummary)
	}
	if !healthCheck {
		off = append(off, EmailTypeHealthCheckInvite)
	}
	if !project {
		off = append(off, EmailTypeProjectAdded)
	}
	if !subscriptions {
		off = append(off, EmailTypeSubscriptionActive, EmailTypeSubscriptionDeactivated)
	}

	return off
}

// HealthCheckEmail is what an invite to a health check says of it
type HealthCheckEmail struct {
	UserName string
	TeamName string
	Name     string
	Deadline time.Time
}

// EmailRetryMaxAttempts is how many times sending a queued email is tried before it is given up on
const EmailRetryMaxAttempts = 5

// EmailRetryKeep is how long an email that has not been sent is kept
const EmailRetryKeep = 30 * 24 * time.Hour

// QueuedEmail is an email to be sent again
type QueuedEmail struct {
	ID        string
	Type      string
	Recipient string
	Data      EmailData
}

// EmailData is what is needed to write an email: what it says where that may not be readable later, else the IDs of
// what it is about. Each type uses only some of it, and none of it is a link, a token or the message.
type EmailData struct {
	Name           string     `json:"name,omitempty"`
	PasskeyName    string     `json:"passkeyName,omitempty"`
	NewEmail       string     `json:"newEmail,omitempty"`
	When           *time.Time `json:"when,omitempty"`
	Minutes        int        `json:"minutes,omitempty"`
	PasswordLogin  bool       `json:"passwordLogin,omitempty"`
	MagicLinkLogin bool       `json:"magicLinkLogin,omitempty"`

	TeamID           string `json:"teamId,omitempty"`
	HealthCheckID    string `json:"healthCheckId,omitempty"`
	RetroID          string `json:"retroId,omitempty"`
	SprintReviewID   string `json:"sprintReviewId,omitempty"`
	ProjectID        string `json:"projectId,omitempty"`
	TicketID         string `json:"ticketId,omitempty"`
	Resolved         bool   `json:"resolved,omitempty"`
	SubscriptionType string `json:"subscriptionType,omitempty"`
	SubscriptionID   string `json:"subscriptionId,omitempty"`
	// Since and Until are the stretch a team digest covers
	Since string `json:"since,omitempty"`
	Until string `json:"until,omitempty"`
}
