package thunderdome

import (
	"errors"
	"time"
)

// The kinds of content that can have a public link
const (
	PublicLinkWikiPage    = "wiki_page"
	PublicLinkStoryboard  = "storyboard"
	PublicLinkRoadmap     = "roadmap"
	PublicLinkDiagram     = "diagram"
	PublicLinkSketchboard = "sketchboard"
	// PublicLinkFeedbackPortal is a project's feedback portal, known by the ID of the project
	PublicLinkFeedbackPortal = "feedback_portal"
)

// The kinds of owner of content with a public link
const (
	PublicLinkOwnerOrganization = "organization"
	PublicLinkOwnerDepartment   = "department"
	PublicLinkOwnerTeam         = "team"
	PublicLinkOwnerUser         = "user"
)

// ShareLockReasonMaxLength is the most characters of an admin's reason for locking public sharing
const ShareLockReasonMaxLength = 500

// ErrPublicLinkLocked is returned for making a public link of content an admin locked sharing of, or turning on a
// feedback portal they locked
var ErrPublicLinkLocked = errors.New("PUBLIC_LINK_LOCKED")

// ErrPublicLinkNotFound is returned when there is no such content to lock or unlock
var ErrPublicLinkNotFound = errors.New("PUBLIC_LINK_NOT_FOUND")

// ShareLock is an admin's lock on the public sharing of something, as those who manage it are told of it
type ShareLock struct {
	Reason   string    `json:"reason"`
	LockedAt time.Time `json:"lockedAt"`
}

// PublicLink is something that has a public link, or that sharing is locked of, as an admin lists it
type PublicLink struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
	// OwnerType and OwnerName are of the organization, department, team or user it belongs to
	OwnerType string `json:"ownerType"`
	OwnerName string `json:"ownerName"`
	// Token is of the public link, or the address of a feedback portal, empty when there is none
	Token string `json:"token"`
	// Subpages is whether a wiki page's link covers the pages below it
	Subpages bool `json:"subpages"`
	// Lock is nil while sharing isn't locked
	Lock *ShareLock `json:"lock"`
	// LockedByName is the admin who locked it, empty when they are gone
	LockedByName string `json:"lockedByName"`
	// Portal is what else is told of a feedback portal, nil for the other kinds
	Portal *PublicLinkPortal `json:"portal,omitempty"`
}

// PublicLinkPortal is what an admin sees of a feedback portal, which is named after its project
type PublicLinkPortal struct {
	Title        string `json:"title"`
	RequireLogin bool   `json:"requireLogin"`
	Moderated    bool   `json:"moderated"`
	// Posts is how many posts it has, merged ones left out
	Posts int `json:"posts"`
}

// PublicLinkFilter narrows a list of public links, with no field leaving none out
type PublicLinkFilter struct {
	// Type is one of the PublicLink kinds of content
	Type string
	// Locked is whether to list only what is locked, or only what isn't
	Locked *bool
	// Search is part of a name, ignoring case
	Search string
}

// NewShareLock is the lock made at the time for the reason, nil when the time is zero, as nothing is locked then
func NewShareLock(lockedAt time.Time, reason string) *ShareLock {
	if lockedAt.IsZero() {
		return nil
	}

	return &ShareLock{Reason: reason, LockedAt: lockedAt}
}

// PublicLinkNotice is who to tell that sharing of something was locked, and its name
type PublicLinkNotice struct {
	Name       string
	Recipients []*User
}
