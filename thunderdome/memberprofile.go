package thunderdome

import (
	"errors"
	"time"
)

// Limits of organization profiles
const (
	MemberProfileBioMaxLength        = 1000
	MemberProfileAskMeAboutMaxLength = 200
)

// The parts of a profile an organization admin may remove
const (
	MemberProfileSectionBio        = "bio"
	MemberProfileSectionAskMeAbout = "ask-me-about"
)

// ErrOrganizationProfilesDisabled is returned while an organization has profiles switched off
var ErrOrganizationProfilesDisabled = errors.New("ORGANIZATION_PROFILES_DISABLED")

// MemberProfileReport is someone who reports to, or is supported by, the person of a profile
type MemberProfileReport struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RoleName string `json:"roleName"`
	RoleKind string `json:"roleKind"`
}

// MemberProfile is a member of an organization as one person may see them
type MemberProfile struct {
	DirectoryEntry
	Bio string `json:"bio"`
	// StartDate is when they joined, as YYYY-MM-DD, empty when not recorded
	StartDate string `json:"startDate"`
	// ShowBio and ShowAskMeAbout are only given to the person themselves
	ShowBio        bool       `json:"showBio"`
	ShowAskMeAbout bool       `json:"showAskMeAbout"`
	UpdatedAt      *time.Time `json:"updatedAt"`
	// Roles are the names of their organization roles, the primary one first
	Roles   []string               `json:"roles"`
	Leads   []OrganizationTreeLead `json:"leads"`
	Reports []MemberProfileReport  `json:"reports"`
	IsSelf  bool                   `json:"isSelf"`
	// IsAdmin is whether the person looking administers the organization
	IsAdmin bool `json:"isAdmin"`
	// AccountAskMeAbout is what the person has on their account, given to them so they can copy it
	AccountAskMeAbout string `json:"accountAskMeAbout"`
}

// MemberProfileUpdate is what a member writes about themselves
type MemberProfileUpdate struct {
	Bio            string `json:"bio"`
	AskMeAbout     string `json:"askMeAbout"`
	ShowBio        bool   `json:"showBio"`
	ShowAskMeAbout bool   `json:"showAskMeAbout"`
}

// OrganizationProfileSettings is how an organization uses profiles
type OrganizationProfileSettings struct {
	Enabled bool `json:"enabled"`
	// ReviewMonths is how long a profile may go unchanged before its member is reminded, 0 never reminds
	ReviewMonths int `json:"reviewMonths"`
	// Prompt is whether the person looking is a member who has yet to fill theirs in
	Prompt bool `json:"prompt"`
}

// OrganizationProfileCompletion counts how many members filled their profile in, naming no one
type OrganizationProfileCompletion struct {
	Members        int `json:"members"`
	FilledIn       int `json:"filledIn"`
	WithBio        int `json:"withBio"`
	WithAskMeAbout int `json:"withAskMeAbout"`
}

// DirectoryProfileContext says where a user's account directory profile is still used
type DirectoryProfileContext struct {
	// HasOutsideOrgTeam is whether they are on a team that belongs to no organization
	HasOutsideOrgTeam bool `json:"hasOutsideOrgTeam"`
	// Organizations are those they have a profile in
	Organizations []DirectoryTeam `json:"organizations"`
}
