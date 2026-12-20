package orgapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// confirmTeamManager rejects renaming or deleting an organization team unless the user administers the organization
// or the team's department; being a team admin is only enough for teams outside organizations.
// Organization and department routes have no team roles in context as their middleware already requires this.
// It writes the failure response.
func (s *Service) confirmTeamManager(w http.ResponseWriter, r *http.Request) bool {
	ctx := r.Context()
	roles, ok := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
	if !ok || roles.OrganizationID == nil || ctx.Value(web.ContextKeyUserType).(string) == thunderdome.AdminUserType {
		return true
	}

	isAdmin := func(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }
	if isAdmin(roles.OrganizationRole) || isAdmin(roles.DepartmentRole) {
		return true
	}

	web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_DEPARTMENT_OR_ORGANIZATION_ADMIN"))
	return false
}

// canAddWithoutInvite reports whether a user can be added to the path team without accepting an invite,
// which for an organization team requires them to already be in that organization, and its department if it has one
func (s *Service) canAddWithoutInvite(r *http.Request, userID string) bool {
	ctx := r.Context()
	roles, ok := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
	if !ok {
		return false
	}
	if roles.OrganizationID == nil {
		return true
	}

	if _, err := s.OrganizationDataSvc.OrganizationUserRole(ctx, userID, *roles.OrganizationID); err != nil {
		return false
	}
	if roles.DepartmentID == nil {
		return true
	}

	_, departmentRole, err := s.OrganizationDataSvc.DepartmentUserRole(ctx, userID, *roles.OrganizationID,
		*roles.DepartmentID)

	return err == nil && departmentRole != ""
}

// trustedEmailAuth reports whether sign in is by LDAP or header auth, where the directory or proxy vouches for
// email addresses and nobody can self-register one
func (s *Service) trustedEmailAuth() bool {
	return s.Config.LdapEnabled || s.Config.HeaderAuthEnabled
}

// OwnInvitesAccess is who may list and reject a user's pending invites
func (s *Service) OwnInvitesAccess() func(http.HandlerFunc) http.HandlerFunc {
	if s.trustedEmailAuth() {
		return s.Guard.EntityUserOnly
	}

	return s.Guard.VerifiedUserOnly
}
