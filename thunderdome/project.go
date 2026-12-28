package thunderdome

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrProjectNotFound is returned when a project doesn't exist in the scope it was looked up in
	ErrProjectNotFound = errors.New("PROJECT_NOT_FOUND")
	// ErrProjectKeyExists is returned when the project key is already used in the same scope
	ErrProjectKeyExists = errors.New("PROJECT_KEY_EXISTS")
	// ErrProjectKeyInvalid is returned when the project key isn't 2 to 10 letters or digits
	ErrProjectKeyInvalid = errors.New("PROJECT_KEY_INVALID")
	// ErrProjectKeyImmutable is returned when an update names a different key, work item keys are built from it
	ErrProjectKeyImmutable = errors.New("PROJECT_KEY_IMMUTABLE")
	// ErrProjectUserNotFound is returned when the user isn't a direct member of the project
	ErrProjectUserNotFound = errors.New("PROJECT_USER_NOT_FOUND")
	// ErrProjectTeamNotFound is returned when the team doesn't take part in the project
	ErrProjectTeamNotFound = errors.New("PROJECT_TEAM_NOT_FOUND")
	// ErrProjectTeamNotEligible is returned when the team isn't part of the project's organization or department
	ErrProjectTeamNotEligible = errors.New("PROJECT_TEAM_NOT_ELIGIBLE")
	// ErrProjectInviteNotFound is returned when the project has no such invite
	ErrProjectInviteNotFound = errors.New("PROJECT_INVITE_NOT_FOUND")
	// ErrProjectArchived is returned when something would change in an archived project, which is read only until it
	// is restored
	ErrProjectArchived = errors.New("PROJECT_ARCHIVED")
)

// ProjectTeam is a team that takes part, or could take part, in an organization or department project
type ProjectTeam struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Color          string  `json:"color"`
	LogoVersion    int64   `json:"logoVersion"`
	DepartmentID   *string `json:"departmentId"`
	DepartmentName string  `json:"departmentName"`
	// CanUse reports whether the session user may create the project's sessions for this team
	CanUse bool `json:"canUse"`
}

var projectKeyPattern = regexp.MustCompile(`^[A-Z0-9]{2,10}$`)

// NormalizeProjectKey trims and uppercases a project key and confirms it is valid
func NormalizeProjectKey(key string) (string, error) {
	normalized := strings.ToUpper(strings.TrimSpace(key))
	if !projectKeyPattern.MatchString(normalized) {
		return "", ErrProjectKeyInvalid
	}

	return normalized, nil
}

// Project represents a project within an organization, department, or team
type Project struct {
	ID         string `json:"id" db:"id"`
	ProjectKey string `json:"projectKey" db:"project_key"`
	Name       string `json:"name" db:"name"`
	// Color is the color of the key tag, one of the label colors
	Color string `json:"color" db:"color"`
	// LogoVersion is when the logo was uploaded in milliseconds, 0 when there is none
	LogoVersion    int64   `json:"logoVersion" db:"logo_version"`
	Description    string  `json:"description" db:"description"`
	OrganizationID *string `json:"organizationId" db:"organization_id"`
	DepartmentID   *string `json:"departmentId" db:"department_id"`
	TeamID         *string `json:"teamId" db:"team_id"`
	// IsPublic opens an organization or department project to everyone in it
	IsPublic bool `json:"isPublic" db:"is_public"`
	// DisabledFeatures are the features a new project starts with turned off, it is only read when creating
	DisabledFeatures []string `json:"-" db:"-"`
	// EnabledFeatures are the opt in features a new project starts with turned on, it is only read when creating
	EnabledFeatures []string `json:"-" db:"-"`
	// TemplateID is the project template a new project starts from, it is only read when creating
	TemplateID string `json:"-" db:"-"`
	// ArchivedAt is when the project was archived, empty while it is active. An archived project is read only.
	ArchivedAt *time.Time `json:"archivedAt" db:"archived_at"`
	// ArchivedBy is who archived it, empty once they are gone
	ArchivedBy     *string `json:"archivedBy" db:"archived_by"`
	ArchivedByName string  `json:"archivedByName,omitempty"`
	// Health is that of the latest status update, empty when there is none
	Health string `json:"health,omitempty"`
	// IsFavorite is only filled in the lists made for a person, who marked it as a favorite
	IsFavorite bool `json:"isFavorite,omitempty"`
	// The owner names are only filled in the listing of all projects
	OwnerName             string    `json:"ownerName,omitempty"`
	OwnerOrganizationID   *string   `json:"ownerOrganizationId,omitempty"`
	OwnerOrganizationName string    `json:"ownerOrganizationName,omitempty"`
	CreatedAt             time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt             time.Time `json:"updatedAt" db:"updated_at"`
}

// ProjectListOptions are what a list of projects can be asked to leave out or put first
type ProjectListOptions struct {
	// IncludeArchived lists the archived projects too, which are left out by default
	IncludeArchived bool
	// FavoritesOnly lists only the projects FavoriteOf marked as favorites
	FavoritesOnly bool
	// FavoriteOf is whose favorites are put first and flagged, empty for no one's. Lists of a person's own projects
	// use that person.
	FavoriteOf string
}

// ProjectOwnerFilter limits a change to a project to the organization, department or team that owns it. Leave all
// empty to match any owner.
type ProjectOwnerFilter struct {
	OrganizationID string
	DepartmentID   string
	TeamID         string
}

// ProjectScope is the team, department and organization a project belongs to, including the parents of its owner.
// Empty values mean the project has none.
type ProjectScope struct {
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// UserProject is a project the user can open, with the role they were given directly, empty when their access comes
// another way
type UserProject struct {
	Project
	Role string `json:"role"`
}

// ProjectUser is a direct member of a project
type ProjectUser struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	// Disabled is set while the person is disabled here
	Disabled bool `json:"disabled,omitempty"`
}

// ProjectUserInvite is a pending invite to join a project
type ProjectUserInvite struct {
	InviteID    string    `json:"invite_id"`
	ProjectID   string    `json:"project_id"`
	ProjectName string    `json:"project_name"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	CreatedDate time.Time `json:"created_date"`
	ExpireDate  time.Time `json:"expire_date"`
	// Expired invites can no longer be accepted until a project admin resends them
	Expired bool `json:"expired"`
}

// ProjectSessionKind is a kind of session that can be linked to a project
type ProjectSessionKind string

const (
	ProjectSessionPoker      ProjectSessionKind = "poker"
	ProjectSessionRetro      ProjectSessionKind = "retro"
	ProjectSessionStoryboard ProjectSessionKind = "storyboard"
	// ProjectSessionSprintlessRetro is a retro no sprint has been given, whether or not it is on the project
	ProjectSessionSprintlessRetro ProjectSessionKind = "sprintless-retro"
)

// ProjectSession is a session that could be linked to a project
type ProjectSession struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ProjectOwner is an organization, department or team a project sits under
type ProjectOwner struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	LogoVersion int64  `json:"logoVersion"`
	// CanView reports whether the user may open the entity's own pages
	CanView bool `json:"canView"`
}

// ProjectContext is where a project sits and what a user may do with it
type ProjectContext struct {
	// CanManage reports whether the user may edit and delete the project
	CanManage bool `json:"canManage"`
	// CanLeave reports whether the user may give up their role, only those from outside the owner can
	CanLeave bool `json:"canLeave"`
	// IsDirectMember reports whether the user was added to the project
	IsDirectMember bool          `json:"-"`
	Organization   *ProjectOwner `json:"organization"`
	Department     *ProjectOwner `json:"department"`
	Team           *ProjectOwner `json:"team"`
	// DisabledFeatures are those the project's admins have turned off
	DisabledFeatures []string `json:"disabledFeatures"`
	// SprintWeeks is how long a new sprint is suggested to be
	SprintWeeks int `json:"sprintWeeks"`
	// CycleWeeks is how long a new cycle is suggested to be, in place of SprintWeeks when the project has cycles on
	CycleWeeks int `json:"cycleWeeks"`
	// CooldownWeeks is the gap left after each sprint when the project has cooldown turned on
	CooldownWeeks int `json:"cooldownWeeks"`
	// BigAppetiteWeeks and SmallAppetiteWeeks are how long the appetites of pitches are
	BigAppetiteWeeks   int `json:"bigAppetiteWeeks"`
	SmallAppetiteWeeks int `json:"smallAppetiteWeeks"`
	// RequirementApproval is whether the project asks for sign off of its requirements
	RequirementApproval bool `json:"requirementApproval"`
	// ArchivedAt and ArchivedByName say when and by whom the project was archived, which pages show beside its work
	ArchivedAt     *time.Time `json:"archivedAt"`
	ArchivedByName string     `json:"archivedByName,omitempty"`
}
