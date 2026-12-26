package access

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ProjectMembership tells what a user is in a project
type ProjectMembership interface {
	IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error)
}

// ProjectStanding is what a user may do in a project. Whoever answers a request or an event about a project asks
// for it with ProjectStandingOf, so that the rules for who may open, change and administer a project live here.
type ProjectStanding struct {
	// Open is whether the user may see the project
	Open bool
	// Edit is whether the user may change what is in it; viewers only watch
	Edit bool
	// Admin is whether the user may administer the project
	Admin bool
	// Role is the user's role in the project. Application admins have none, whatever they may do.
	Role string
}

// ProjectStandingOf decides what a user may do in a project. Application admins may do everything in every project.
// When the membership can't be read the standing is empty, so the user may do nothing, and the error is returned.
func ProjectStandingOf(ctx context.Context, projects ProjectMembership, userID, userType,
	projectID string) (ProjectStanding, error) {
	if userType == thunderdome.AdminUserType {
		return ProjectStanding{Open: true, Edit: true, Admin: true}, nil
	}

	member, role, err := projects.IsUserProjectMember(ctx, userID, projectID)
	if err != nil || !member {
		return ProjectStanding{}, err
	}

	return ProjectStanding{
		Open:  true,
		Edit:  role != thunderdome.EntityViewerUserType,
		Admin: role == thunderdome.AdminUserType,
		Role:  role,
	}, nil
}
