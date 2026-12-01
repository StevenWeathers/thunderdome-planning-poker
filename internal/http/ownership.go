package http

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownedByRequestScope reports whether a scale or template may be used by the request: it is public,
// or it belongs to the team in the path or to that team's organization. Without a team in the path
// it has to belong to the organization in the path itself.
func ownedByRequestScope(r *http.Request, isPublic bool, organizationID string, teamID string) bool {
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

	roles, ok := r.Context().Value(contextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)

	return ok && organizationID != "" && roles.OrganizationID != nil && *roles.OrganizationID == organizationID
}

// confirmProjectAccess rejects the request unless the session user may add content to every project,
// matching projectUserOnly. It writes the failure response.
func (s *Service) confirmProjectAccess(w http.ResponseWriter, r *http.Request, projectIDs []string) bool {
	if len(projectIDs) == 0 {
		return true
	}

	ctx := r.Context()
	sessionUserID := ctx.Value(contextKeyUserID).(string)
	userType := ctx.Value(contextKeyUserType).(string)

	for _, projectID := range projectIDs {
		if err := validate.Var(projectID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return false
		}
		if userType == thunderdome.AdminUserType {
			continue
		}

		isMember, role, err := s.ProjectDataSvc.IsUserProjectMember(ctx, sessionUserID, projectID)
		if err == nil && role == thunderdome.EntityViewerUserType {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return false
		}
		if err != nil || !isMember {
			s.Logger.Ctx(ctx).Warn("confirmProjectAccess denied", zap.Error(err),
				zap.String("project_id", projectID), zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
			return false
		}
	}

	return true
}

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

// confirmSettingsTemplate is confirmRetroTemplate for default settings, where choosing a template is optional
func (s *Service) confirmSettingsTemplate(w http.ResponseWriter, r *http.Request, templateID *string) bool {
	return templateID == nil || *templateID == "" || s.confirmRetroTemplate(w, r, *templateID)
}

// confirmRetroTemplate rejects the request unless the retro may use the template. It writes the failure response.
func (s *Service) confirmRetroTemplate(w http.ResponseWriter, r *http.Request, templateID string) bool {
	ctx := r.Context()
	template, err := s.RetroTemplateDataSvc.GetTemplateByID(ctx, templateID)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("confirmRetroTemplate error", zap.Error(err), zap.String("template_id", templateID))
	}

	var organizationID, teamID string
	if err == nil && template.OrganizationID != nil {
		organizationID = *template.OrganizationID
	}
	if err == nil && template.TeamID != nil {
		teamID = *template.TeamID
	}
	if err != nil || !ownedByRequestScope(r, template.IsPublic, organizationID, teamID) {
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, "RETRO_TEMPLATE_NOT_FOUND"))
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

// projectIsPaid reports whether the project gets the paid features: its owner is subscribed, or the instance doesn't
// use subscriptions
func (s *Service) projectIsPaid(ctx context.Context, projectID string) (bool, error) {
	if !s.Config.SubscriptionsEnabled {
		return true, nil
	}

	return s.SubscriptionDataSvc.ProjectIsSubscribed(ctx, projectID)
}

// confirmOutsideInvite rejects inviting someone from outside a project's owner unless the project is subscribed, with
// bypass for global admins. It writes the failure response.
func (s *Service) confirmOutsideInvite(w http.ResponseWriter, r *http.Request, projectID string) bool {
	return s.confirmProjectSubscribed(w, r, projectID)
}

// confirmProjectSubscribed rejects what only a subscribed project may do, with bypass for global admins. It writes the
// failure response.
func (s *Service) confirmProjectSubscribed(w http.ResponseWriter, r *http.Request, projectID string) bool {
	ctx := r.Context()
	if userType, _ := ctx.Value(contextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true
	}

	paid, err := s.projectIsPaid(ctx, projectID)
	if err != nil {
		s.projectFailure(w, r, "check project subscription", err, zap.String("project_id", projectID))
		return false
	}
	if !paid {
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
		return false
	}

	return true
}
