package access

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OwnedByRequestScope reports whether a scale or template may be used by the request: it is public,
// or it belongs to the team in the path or to that team's organization. Without a team in the path
// it has to belong to the organization in the path itself.
func OwnedByRequestScope(r *http.Request, isPublic bool, organizationID string, teamID string) bool {
	if isPublic {
		return true
	}

	pathTeamID := r.PathValue("teamId")
	if pathTeamID == "" {
		return teamID == "" && organizationID != "" && organizationID == r.PathValue("orgId")
	}
	if teamID == pathTeamID {
		return true
	}

	roles, ok := r.Context().Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)

	return ok && organizationID != "" && roles.OrganizationID != nil && *roles.OrganizationID == organizationID
}
