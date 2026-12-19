package thunderdome

import (
	"errors"
	"slices"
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

// MemberSkillMaxPerMember is the most skills on one profile
const MemberSkillMaxPerMember = 50

// MemberSkillLevels are the self reported levels of a skill, the first meaning none was given
var MemberSkillLevels = []string{"", "beginner", "intermediate", "advanced", "expert"}

// ErrMemberSkillLimit is returned when a profile can't take more skills
var ErrMemberSkillLimit = errors.New("MEMBER_SKILL_LIMIT")

// MemberSkill is a skill on a member's profile
type MemberSkill struct {
	SkillID  string `json:"skillId"`
	Name     string `json:"name"`
	Category string `json:"category"`
	// Learning is a skill they want to learn, which isn't counted as holding it
	Learning bool   `json:"learning"`
	Level    string `json:"level"`
	Mentor   bool   `json:"mentor"`
	Pending  bool   `json:"pending"`
	Retired  bool   `json:"retired"`
}

// MemberSkillUpdate is a skill a member puts on their profile
type MemberSkillUpdate struct {
	Name     string `json:"name"`
	Learning bool   `json:"learning"`
	Level    string `json:"level"`
	Mentor   bool   `json:"mentor"`
}

// LevelNumber is the place of the level among MemberSkillLevels, a skill to learn has neither level nor mentoring
func (u MemberSkillUpdate) LevelNumber() (int, bool) {
	n := slices.Index(MemberSkillLevels, u.Level)

	return n, n >= 0 && (!u.Learning || (n == 0 && !u.Mentor))
}

// ErrOrganizationProfilesDisabled is returned while an organization has profiles switched off
var ErrOrganizationProfilesDisabled = errors.New("ORGANIZATION_PROFILES_DISABLED")

// MemberProfileReport is someone who reports to, or is supported by, the person of a profile
type MemberProfileReport struct {
	Disabled bool   `json:"disabled,omitempty"`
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
	ShowSkills     bool       `json:"showSkills"`
	UpdatedAt      *time.Time `json:"updatedAt"`
	// ShowCredentials is only given to the person themselves
	ShowCredentials bool                `json:"showCredentials"`
	Credentials     []*MemberCredential `json:"credentials"`
	// SkillEntries are the skills on the profile
	SkillEntries []*MemberSkill `json:"skillEntries"`
	// AccountSkills are those on the account, given to the person themselves so they can copy them
	AccountSkills []string `json:"accountSkills"`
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
	// ShowSkills is left as it is when not given
	ShowSkills *bool `json:"showSkills"`
	// ShowCredentials is left as it is when not given
	ShowCredentials *bool `json:"showCredentials"`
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
