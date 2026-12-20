package orgapi

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"go.uber.org/zap"
)

// setUserDisabled disables or enables the member named by the path at the level set does it for
func (s *Service) setUserDisabled(w http.ResponseWriter, r *http.Request, entityParam string, disabled bool,
	set func(ctx context.Context, actorID string, entityID string, userID string, disabled bool) error) {
	ctx := r.Context()
	sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

	entityID := r.PathValue(entityParam)
	userID := r.PathValue("userId")
	for _, id := range []string{entityID, userID} {
		if err := validate.Var(id, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
	}

	if err := set(ctx, sessionUserID, entityID, userID, disabled); err != nil {
		s.Logger.Ctx(ctx).Error("set user disabled error", zap.Error(err), zap.String(entityParam, entityID),
			zap.String("user_id", userID), zap.String("session_user_id", sessionUserID), zap.Bool("disabled", disabled))
		failure.Reporter{Logger: s.Logger}.Member(w, r, err)
		return
	}

	// what they have open was let in under the access they had
	if disabled {
		s.DisconnectUser(userID)
	}
	web.Success(w, http.StatusOK, nil, nil)
}

// handleOrganizationUserDisabled disables or enables an organization member
//
//	@Summary		Disable or Enable Org User
//	@Description	PUT disables a member, keeping what they have, and DELETE enables them again
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Param			userId	path	string	true	"user id"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/disabled [put]
//	@Router			/organizations/{orgId}/users/{userId}/disabled [delete]
func (s *Service) handleOrganizationUserDisabled(disabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		s.setUserDisabled(w, r, "orgId", disabled, s.OrganizationDataSvc.OrganizationSetUserDisabled)
	}
}

// handleDepartmentUserDisabled disables or enables a department member
//
//	@Summary		Disable or Enable Department User
//	@Description	PUT disables a member, keeping what they have, and DELETE enables them again
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"organization id"
//	@Param			departmentId	path	string	true	"department id"
//	@Param			userId			path	string	true	"user id"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/users/{userId}/disabled [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/users/{userId}/disabled [delete]
func (s *Service) handleDepartmentUserDisabled(disabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		s.setUserDisabled(w, r, "departmentId", disabled, s.OrganizationDataSvc.DepartmentSetUserDisabled)
	}
}

// handleTeamUserDisabled disables or enables a team member
//
//	@Summary		Disable or Enable Team User
//	@Description	PUT disables a member, keeping what they have, and DELETE enables them again
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"team id"
//	@Param			userId	path	string	true	"user id"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/users/{userId}/disabled [put]
//	@Router			/teams/{teamId}/users/{userId}/disabled [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/users/{userId}/disabled [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/users/{userId}/disabled [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/disabled [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/disabled [delete]
func (s *Service) handleTeamUserDisabled(disabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setUserDisabled(w, r, "teamId", disabled, s.TeamDataSvc.TeamSetUserDisabled)
	}
}
