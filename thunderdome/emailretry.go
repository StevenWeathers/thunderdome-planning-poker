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
)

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

// EmailData is what an email says, kept with it as it may not be readable later. Each type uses only some of it,
// and none of it is a link, a token or the message.
type EmailData struct {
	Name           string     `json:"name,omitempty"`
	PasskeyName    string     `json:"passkeyName,omitempty"`
	NewEmail       string     `json:"newEmail,omitempty"`
	When           *time.Time `json:"when,omitempty"`
	Minutes        int        `json:"minutes,omitempty"`
	PasswordLogin  bool       `json:"passwordLogin,omitempty"`
	MagicLinkLogin bool       `json:"magicLinkLogin,omitempty"`
}
