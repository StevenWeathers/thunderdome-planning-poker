package thunderdome

import (
	"errors"
	"time"
)

// Limits of shoutouts
const (
	// ShoutoutMessageMaxLength is the most characters of a shoutout
	ShoutoutMessageMaxLength = 500
	// ShoutoutMaxRecipients is the most people praised by one shoutout
	ShoutoutMaxRecipients = 20
	// ShoutoutMaxValues is the most company values one shoutout carries
	ShoutoutMaxValues = 5
	// CompanyValueNameMaxLength is the most characters of a company value
	CompanyValueNameMaxLength = 64
	// CompanyValueMaximum is the most values an organization lists
	CompanyValueMaximum = 50
)

// What a shoutout can be shared with
const (
	ShoutoutTeam         = "team"
	ShoutoutDepartment   = "department"
	ShoutoutOrganization = "organization"
)

// The kinds of entry in the shoutout feed
const (
	ShoutoutKindShoutout = "shoutout"
	// ShoutoutKindKudo is a daily check-in kudo, shown to its team only and changed on the check-in page
	ShoutoutKindKudo = "kudo"
)

var (
	// ErrShoutoutInvalid is an empty or oversized message or reaction, or a wrong number of recipients
	ErrShoutoutInvalid = errors.New("SHOUTOUT_INVALID")
	// ErrShoutoutRecipientInvalid is praise for yourself, or someone outside who it is shared with
	ErrShoutoutRecipientInvalid = errors.New("SHOUTOUT_RECIPIENT_INVALID")
	// ErrShoutoutAudienceNotFound is a team, department or organization the user can't reach or that has
	// shoutouts turned off
	ErrShoutoutAudienceNotFound = errors.New("SHOUTOUT_AUDIENCE_NOT_FOUND")
	ErrShoutoutNotFound         = errors.New("SHOUTOUT_NOT_FOUND")
	// ErrShoutoutNotAllowed is something done by one who may see the shoutout or audience but not do that
	ErrShoutoutNotAllowed = errors.New("SHOUTOUT_NOT_ALLOWED")
)

var (
	// ErrCompanyValueInvalid is an empty or oversized name, or a value a shoutout can't carry
	ErrCompanyValueInvalid = errors.New("COMPANY_VALUE_INVALID")
	// ErrCompanyValueExists is a name the organization already lists
	ErrCompanyValueExists   = errors.New("COMPANY_VALUE_EXISTS")
	ErrCompanyValueNotFound = errors.New("COMPANY_VALUE_NOT_FOUND")
	ErrCompanyValueLimit    = errors.New("COMPANY_VALUE_LIMIT")
)

// CompanyValue is something an organization values, which its shoutouts can carry
type CompanyValue struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ShoutoutAudience is a team, department or organization shoutouts are shared with
type ShoutoutAudience struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
	// CanPost is false for a viewer, set in the list of audiences
	CanPost bool `json:"canPost"`
	// Values are those a shoutout shared with it can carry, set in the list of audiences
	Values []*CompanyValue `json:"values,omitempty"`
}

// ShoutoutUser is someone who gave or got praise
type ShoutoutUser struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
}

// ShoutoutReaction is someone's emoji on a shoutout
type ShoutoutReaction struct {
	ID       string `json:"id"`
	UserID   string `json:"userId"`
	Reaction string `json:"reaction"`
}

// Shoutout is an entry of the feed, a shoutout or a check-in kudo
type Shoutout struct {
	ID       string           `json:"id"`
	Kind     string           `json:"kind"`
	Audience ShoutoutAudience `json:"audience"`
	// Author is nil once their account is gone
	Author     *ShoutoutUser   `json:"author"`
	Recipients []*ShoutoutUser `json:"recipients"`
	// Message is plain text for a shoutout, and sanitized HTML for a kudo
	Message string `json:"message"`
	// Values are the company values it carries, none where they are turned off
	Values      []*CompanyValue     `json:"values"`
	CreatedDate time.Time           `json:"createdDate"`
	Reactions   []*ShoutoutReaction `json:"reactions"`
	// CanReact is false for a viewer, and for kudos
	CanReact bool `json:"canReact"`
	// CanDelete is true for the author and admins of who it is shared with
	CanDelete bool `json:"canDelete"`
	// IsRecipient is true when the viewer is praised, and so may hide it
	IsRecipient bool `json:"isRecipient"`
	// Hidden is true when the viewer has hidden their part in it from others
	Hidden bool `json:"hidden"`
}
