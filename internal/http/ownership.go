package http

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownedByRequestScope reports whether a scale or template may be used by the request: it is public,
// or it belongs to the team in the path or to that team's organization
func ownedByRequestScope(r *http.Request, isPublic bool, organizationID string, teamID string) bool {
	if isPublic {
		return true
	}

	pathTeamID := r.PathValue("teamId")
	if pathTeamID == "" {
		return false
	}
	if teamID == pathTeamID {
		return true
	}

	roles, ok := r.Context().Value(contextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)

	return ok && organizationID != "" && roles.OrganizationID != nil && *roles.OrganizationID == organizationID
}

// confirmProjectAccess rejects the request unless the session user may add content to every project,
// matching projectUserOnly and subscribedProjectOnly. It writes the failure response.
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

		isMember, _, err := s.ProjectDataSvc.IsUserProjectMember(ctx, sessionUserID, projectID)
		if err != nil || !isMember {
			s.Logger.Ctx(ctx).Warn("confirmProjectAccess denied", zap.Error(err),
				zap.String("project_id", projectID), zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
			return false
		}

		if s.Config.SubscriptionsEnabled {
			subscribed, err := s.SubscriptionDataSvc.ProjectIsSubscribed(ctx, projectID)
			if err != nil || !subscribed {
				s.Failure(w, r, http.StatusForbidden,
					Errorf(EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
				return false
			}
		}
	}

	return true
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
// which for an organization team requires them to already be in that organization
func (s *Service) canAddWithoutInvite(r *http.Request, userID string) bool {
	ctx := r.Context()
	roles, ok := ctx.Value(contextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
	if !ok {
		return false
	}
	if roles.OrganizationID == nil {
		return true
	}

	_, err := s.OrganizationDataSvc.OrganizationUserRole(ctx, userID, *roles.OrganizationID)

	return err == nil
}
