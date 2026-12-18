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

// ShoutoutAudience is a team, department or organization shoutouts are shared with
type ShoutoutAudience struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
	// CanPost is false for a viewer, set in the list of audiences
	CanPost bool `json:"canPost"`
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
	Message     string              `json:"message"`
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
