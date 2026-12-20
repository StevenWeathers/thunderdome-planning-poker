package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retroapi"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// confirmSettingsScale rejects default settings naming a scale their scope can't use. It writes the failure response.
func (s *Service) confirmSettingsScale(w http.ResponseWriter, r *http.Request, scaleID *string) bool {
	if scaleID == nil || *scaleID == "" {
		return true
	}

	ctx := r.Context()
	scale, err := s.PokerDataSvc.GetEstimationScale(ctx, *scaleID)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("confirmSettingsScale error", zap.Error(err), zap.String("scale_id", *scaleID))
	}
	if err != nil || !ownedByRequestScope(r, scale.IsPublic, scale.OrganizationID, scale.TeamID) {
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, "ESTIMATION_SCALE_NOT_FOUND"))
		return false
	}

	return true
}

// confirmTeamManager rejects renaming or deleting an organization team unless the user administers the organization
// or the team's department; being a team admin is only enough for teams outside organizations.
// Organization and department routes have no team roles in context as their middleware already requires this.
// It writes the failure response.
func (s *Service) confirmTeamManager(w http.ResponseWriter, r *http.Request) bool {
	ctx := r.Context()
	roles, ok := ctx.Value(contextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
	if !ok || roles.OrganizationID == nil || ctx.Value(contextKeyUserType).(string) == thunderdome.AdminUserType {
		return true
	}

	isAdmin := func(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }
	if isAdmin(roles.OrganizationRole) || isAdmin(roles.DepartmentRole) {
		return true
	}

	s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_DEPARTMENT_OR_ORGANIZATION_ADMIN"))
	return false
}

// canAddWithoutInvite reports whether a user can be added to the path team without accepting an invite,
// which for an organization team requires them to already be in that organization, and its department if it has one
func (s *Service) canAddWithoutInvite(r *http.Request, userID string) bool {
	ctx := r.Context()
	roles, ok := ctx.Value(contextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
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

// ownInvitesAccess is who may list and reject a user's pending invites
func (s *Service) ownInvitesAccess() func(http.HandlerFunc) http.HandlerFunc {
	if s.trustedEmailAuth() {
		return s.entityUserOnly
	}

	return s.verifiedUserOnly
}

// confirmOutsideInvite rejects inviting someone from outside a project's owner unless the project is subscribed, with
// bypass for global admins. It writes the failure response.
func (s *Service) confirmOutsideInvite(w http.ResponseWriter, r *http.Request, projectID string) bool {
	return s.confirmProjectSubscribed(w, r, projectID)
}

// ownedByRequestScope is shared with the retro handlers
var ownedByRequestScope = access.OwnedByRequestScope

// retroCreateRequestBody is declared beside the retro handlers
type retroCreateRequestBody = retroapi.CreateRequestBody
