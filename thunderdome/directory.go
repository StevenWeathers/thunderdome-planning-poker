package thunderdome

// Limits for the people directory profile fields
const (
	DirectoryMaxSkills         = 20
	DirectorySkillMaxLength    = 40
	DirectoryAskMeAboutMaxLen  = 200
	DirectoryTimezoneMaxLength = 64
	DirectorySearchMaxLength   = 100
	DirectoryMaxEntries        = 1000
	DirectoryMaxSkillResults   = 200
)

// DirectoryProfile is what a user fills in about themselves and which parts of it other members may see
type DirectoryProfile struct {
	Skills         []string `json:"skills"`
	Timezone       string   `json:"timezone"`
	AskMeAbout     string   `json:"askMeAbout"`
	ShowTitle      bool     `json:"showTitle"`
	ShowSkills     bool     `json:"showSkills"`
	ShowTimezone   bool     `json:"showTimezone"`
	ShowAskMeAbout bool     `json:"showAskMeAbout"`
}

// DirectoryTeam is a team a directory entry belongs to within the scope being listed
type DirectoryTeam struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DirectoryEntry is a person in a directory, holding only the fields they chose to share
type DirectoryEntry struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	Title        string `json:"title"`
	// OrgRole is the person's primary organization role, which they can't hide
	OrgRole    string          `json:"orgRole"`
	Skills     []string        `json:"skills"`
	Timezone   string          `json:"timezone"`
	AskMeAbout string          `json:"askMeAbout"`
	Teams      []DirectoryTeam `json:"teams"`
	// Contacts are those of the organization's contact details the person looking may see
	Contacts []DirectoryContact `json:"contacts"`
	// CanEditContacts is whether the person looking may change some of them
	CanEditContacts bool `json:"canEditContacts"`
	// CanEditAbout is whether they may change some of the fields about the person
	CanEditAbout bool `json:"canEditAbout"`
}

// DirectorySkill is a skill shared by members of a directory and how many share it
type DirectorySkill struct {
	// ID is the skill in the organization's catalog, empty outside an organization
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// DirectorySkillFilter narrows and pages the skills of a directory
type DirectorySkillFilter struct {
	Query  string
	Limit  int
	Offset int
}

// DirectoryFilterOptions are what a directory can be filtered by
type DirectoryFilterOptions struct {
	Teams       []DirectoryTeam `json:"teams"`
	Departments []DirectoryTeam `json:"departments"`
	Roles       []DirectoryTeam `json:"roles"`
	// Certifications are the names on unexpired records the viewer can see
	Certifications []string `json:"certifications"`
}

// SkillPerson is someone who has, or wants to learn, a skill of the organization
type SkillPerson struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	Level        string `json:"level"`
	Mentor       bool   `json:"mentor"`
}

// DirectoryScope selects the members a directory lists, TeamID takes precedence over DepartmentID over OrganizationID
type DirectoryScope struct {
	OrganizationID string
	DepartmentID   string
	TeamID         string
}

// DirectoryFilter narrows a directory listing
type DirectoryFilter struct {
	// Query matches name, and the title, skills and ask me about line of people who share them
	Query string
	// Skill matches people who share exactly this skill, ignoring case
	Skill string
	// TeamID matches people on this team
	TeamID string
	// IDs narrows to these people when any are given
	IDs []string
	// Level matches people with a skill at this level or higher, its place in MemberSkillLevels. With Skill given it
	// is that skill's level.
	Level int
	// Mentor matches people happy to mentor, in Skill when given
	Mentor bool
	// RoleID matches people holding this organization role
	RoleID string
	// Certification matches people with an unexpired record of this name, ignoring case
	Certification string
	// DepartmentID matches people in this department or one of its teams
	DepartmentID string
	// Limit is the most people to list, DirectoryMaxEntries when not given
	Limit  int
	Offset int
	// ViewerID is who is looking, contact details are only listed when it is given
	ViewerID          string
	ViewerGlobalAdmin bool
}
