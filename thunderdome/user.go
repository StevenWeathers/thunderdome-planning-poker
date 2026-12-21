package thunderdome

import (
	"time"
)

const (
	GuestUserType        = "GUEST"
	RegisteredUserType   = "REGISTERED"
	AdminUserType        = "ADMIN"
	EntityMemberUserType = "MEMBER" // used for organizations, teams, etc
)

type UserUICookie struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Rank                 string `json:"rank"`
	Locale               string `json:"locale"`
	Verified             bool   `json:"verified"`
	NotificationsEnabled bool   `json:"notificationsEnabled"`
	Subscribed           bool   `json:"subscribed"`
}

// User aka user
type User struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Email                string    `json:"email"`
	Type                 string    `json:"rank"`
	Avatar               string    `json:"avatar"`
	Verified             bool      `json:"verified"`
	NotificationsEnabled bool      `json:"notificationsEnabled"`
	Country              string    `json:"country"`
	Locale               string    `json:"locale"`
	Company              string    `json:"company"`
	JobTitle             string    `json:"jobTitle"`
	GravatarHash         string    `json:"gravatarHash"`
	CreatedDate          time.Time `json:"createdDate"`
	UpdatedDate          time.Time `json:"updatedDate"`
	LastActive           time.Time `json:"lastActive"`
	Disabled             bool      `json:"disabled"`
	Theme                string    `json:"theme"`
	Picture              string    `json:"picture"`
	// SingleKeyShortcutsDisabled is whether the user turned off keyboard shortcuts that are a single character,
	// nil where the lookup doesn't read it
	SingleKeyShortcutsDisabled *bool `json:"singleKeyShortcutsDisabled,omitempty"`
	// MFAEnabled is whether signing in takes a second factor, nil where the lookup doesn't read it
	MFAEnabled *bool `json:"mfaEnabled,omitempty"`
	// SSOOrganizationID is the organization whose SSO the session or API key in use came through, set only by
	// session and API key lookups, so that keys made with it carry the same origin
	SSOOrganizationID string `json:"-"`
	// MemberDisabled is set in a list of assignees while they are disabled where the record belongs
	MemberDisabled bool `json:"memberDisabled,omitempty"`
}
