package userapi

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// invitedParentRole is the role someone accepting an invite is given in the organization and department above it.
// Viewers stay viewers there, so that the invite doesn't let them take part in anything.
func invitedParentRole(invitedRole string) string {
	if invitedRole == thunderdome.EntityViewerUserType {
		return thunderdome.EntityViewerUserType
	}

	return thunderdome.EntityMemberUserType
}
