package thunderdome

import "errors"

// EntityViewerUserType is the read only role of organizations, departments, teams and projects
const EntityViewerUserType = "VIEWER"

// ErrViewerReadOnly is returned when a viewer tries to change or take part in something
var ErrViewerReadOnly = errors.New("VIEWER_READ_ONLY")

// ErrMemberDisabled is returned when someone disabled where a session belongs tries to open one with a join code, and
// when a disabled person is added or invited
var ErrMemberDisabled = errors.New("MEMBER_DISABLED")

// Watcher is a viewer who has a session open without taking part in it
type Watcher struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
}

// SessionType is a kind of live session a user can join
type SessionType string

const (
	SessionTypePoker        SessionType = "poker"
	SessionTypeRetro        SessionType = "retro"
	SessionTypeStoryboard   SessionType = "storyboard"
	SessionTypeSprintReview SessionType = "sprint_review"
)

// SessionScope is what decides whether a user may take part in a session
type SessionScope struct {
	// Disabled is set when the user is disabled in what the session belongs to
	Disabled bool
	// Private is set when the session has a join code
	Private    bool
	TeamID     string
	ProjectIDs []string
	// OwnsSession is set when the user owns or facilitates the session
	OwnsSession bool
}

// EffectiveRole is the role that applies to the user in the team: an admin of the team, its department or
// organization is an admin, otherwise the most specific of their roles applies. Empty when they have none.
func (r *UserTeamRoleInfo) EffectiveRole() string {
	role := ""
	for _, candidate := range []*string{r.TeamRole, r.DepartmentRole, r.OrganizationRole} {
		if candidate == nil || *candidate == "" {
			continue
		}
		if *candidate == AdminUserType {
			return AdminUserType
		}
		if role == "" {
			role = *candidate
		}
	}

	return role
}

// IsViewer reports whether the user may only read the team
func (r *UserTeamRoleInfo) IsViewer() bool {
	return r.EffectiveRole() == EntityViewerUserType
}
