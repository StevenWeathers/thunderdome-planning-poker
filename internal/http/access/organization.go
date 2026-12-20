package access

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsTeamUserOrAnAdmin determines if the request user is a team user
// or team admin, or department admin (if applicable), or organization admin (if applicable), or application admin
func IsTeamUserOrAnAdmin(r *http.Request) bool {
	ctx := r.Context()
	teamUserRoles := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
	var emptyRole = ""
	orgRole := teamUserRoles.OrganizationRole
	if orgRole == nil {
		orgRole = &emptyRole
	}
	departmentRole := teamUserRoles.DepartmentRole
	if departmentRole == nil {
		departmentRole = &emptyRole
	}
	teamRole := teamUserRoles.TeamRole
	if teamRole == nil {
		teamRole = &emptyRole
	}

	userType := ctx.Value(web.ContextKeyUserType).(string)
	var isAdmin = userType == thunderdome.AdminUserType
	if departmentRole != nil && *departmentRole == thunderdome.AdminUserType {
		isAdmin = true
	}
	if orgRole != nil && *orgRole == thunderdome.AdminUserType {
		isAdmin = true
	}

	return isAdmin || *teamRole != ""
}

// verifyOrgPath rejects requests whose path department or team does not belong to the path organization,
// since roles in one organization must not grant access to another's. It writes the failure response.
func (g *Guard) verifyOrgPath(w http.ResponseWriter, r *http.Request) bool {
	ctx := r.Context()
	orgID := r.PathValue("orgId")
	departmentID := r.PathValue("departmentId")
	teamID := r.PathValue("teamId")

	if orgID == "" || (departmentID == "" && teamID == "") {
		return true
	}

	for _, id := range []string{orgID, departmentID, teamID} {
		if err := validate.Var(id, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return false
		}
	}

	exists, err := g.Organizations.OrganizationPathExists(ctx, orgID, departmentID, teamID)
	if err != nil {
		g.Logger.Ctx(ctx).Error("verifyOrgPath error", zap.Error(err), zap.String("organization_id", orgID),
			zap.String("department_id", departmentID), zap.String("team_id", teamID))
		web.Failure(w, http.StatusInternalServerError, err)
		return false
	}
	if !exists {
		code := "DEPARTMENT_NOT_FOUND"
		if teamID != "" {
			code = "TEAM_NOT_FOUND"
		}
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, code))
		return false
	}

	return true
}

// OrgUserOnly validates that the request was made by a valid user of the organization
//
//go:noinline
func (g *Guard) OrgUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID := r.PathValue("orgId")
		idErr := validate.Var(orgID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		_, err := g.Organizations.OrganizationGetByID(ctx, orgID)
		if err != nil && err.Error() == "ORGANIZATION_NOT_FOUND" {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "ORGANIZATION_NOT_FOUND"))
			return
		} else if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, err.Error()))
			return
		}

		var role string
		if userType != thunderdome.AdminUserType {
			var userErr error
			role, userErr = g.Organizations.OrganizationUserRole(ctx, userID, orgID)
			if userErr != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_USER_REQUIRED"))
				return
			}
		} else {
			role = thunderdome.AdminUserType
		}

		if !g.verifyOrgPath(w, r) {
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyOrgRole, role)

		h(w, r.WithContext(ctx))
	}
}

// OrgAdminOnly validates that the request was made by an ADMIN of the organization
//
//go:noinline
func (g *Guard) OrgAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID := r.PathValue("orgId")
		idErr := validate.Var(orgID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var role string
		if userType != thunderdome.AdminUserType {
			var userErr error
			role, userErr = g.Organizations.OrganizationUserRole(ctx, userID, orgID)
			if userErr != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_USER_REQUIRED"))
				return
			}
			if role != thunderdome.AdminUserType {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_ORG_ADMIN"))
				return
			}
		} else {
			role = thunderdome.AdminUserType
		}

		if !g.verifyOrgPath(w, r) {
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyOrgRole, role)

		h(w, r.WithContext(ctx))
	}
}

// DepartmentUserOnly validates that the request was made by a valid user of the organization (with department role)
//
//go:noinline
func (g *Guard) DepartmentUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID := r.PathValue("orgId")
		idErr := validate.Var(orgID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		idErr = validate.Var(departmentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var orgRole string
		var departmentRole string
		if userType != thunderdome.AdminUserType {
			var userErr error
			orgRole, departmentRole, userErr = g.Organizations.DepartmentUserRole(ctx, userID, orgID, departmentID)
			if userErr != nil || (departmentRole == "" && orgRole != thunderdome.AdminUserType) {
				g.Logger.Ctx(ctx).Warn("middleware departmentUserOnly REQUIRES_DEPARTMENT_USER",
					zap.Error(userErr),
					zap.String("user_id", userID),
					zap.String("org_id", orgID),
					zap.String("department_id", departmentID))
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_DEPARTMENT_USER"))
				return
			}
		} else {
			orgRole = thunderdome.AdminUserType
			departmentRole = thunderdome.AdminUserType
		}

		if !g.verifyOrgPath(w, r) {
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyOrgRole, orgRole)
		ctx = context.WithValue(ctx, web.ContextKeyDepartmentRole, departmentRole)

		h(w, r.WithContext(ctx))
	}
}

// DepartmentAdminOnly validates that the request was made by an ADMIN of the organization (with department role)
//
//go:noinline
func (g *Guard) DepartmentAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID := r.PathValue("orgId")
		idErr := validate.Var(orgID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		idErr = validate.Var(departmentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var orgRole string
		var departmentRole string
		if userType != thunderdome.AdminUserType {
			var userErr error
			orgRole, departmentRole, userErr = g.Organizations.DepartmentUserRole(ctx, userID, orgID, departmentID)
			if userErr != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_DEPARTMENT_USER"))
				return
			}
			if departmentRole != thunderdome.AdminUserType && orgRole != thunderdome.AdminUserType {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_DEPARTMENT_OR_ORGANIZATION_ADMIN"))
				return
			}
		} else {
			orgRole = thunderdome.AdminUserType
			departmentRole = thunderdome.AdminUserType
		}

		if !g.verifyOrgPath(w, r) {
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyOrgRole, orgRole)
		ctx = context.WithValue(ctx, web.ContextKeyDepartmentRole, departmentRole)

		h(w, r.WithContext(ctx))
	}
}

// TeamUserOnly validates that the request was made by a valid user of the team
// with bypass for global admins, and if associated to team department and/or organization admins
//
//go:noinline
func (g *Guard) TeamUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		roles, err := g.Teams.TeamUserRolesByUserID(ctx, userID, teamID)
		if err != nil && err.Error() == "TEAM_NOT_FOUND" {
			g.Logger.Ctx(ctx).Warn("middleware teamUserOnly TEAM_NOT_FOUND",
				zap.Any("team_user_roles", roles),
				zap.String("user_type", userType))
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "TEAM_NOT_FOUND"))
			return
		} else if err != nil || (userType != thunderdome.AdminUserType &&
			roles.AssociationLevel != "TEAM" &&
			(roles.DepartmentRole == nil || (roles.DepartmentRole != nil && *roles.DepartmentRole != thunderdome.AdminUserType)) &&
			(roles.OrganizationRole == nil || (roles.OrganizationRole != nil && *roles.OrganizationRole != thunderdome.AdminUserType))) {
			g.Logger.Ctx(ctx).Warn("middleware teamUserOnly REQUIRES_TEAM_USER",
				zap.Any("team_user_roles", roles),
				zap.String("user_type", userType))
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
			return
		}

		if !IsReadRequest(r) && userType != thunderdome.AdminUserType && roles.IsViewer() {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return
		}

		if !g.verifyOrgPath(w, r) {
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, roles)

		h(w, r.WithContext(ctx))
	}
}

// TeamAdminOnly validates that the request was made by an ADMIN of the team
// or an ADMIN of the team's parent entities if associated (department or organization)
//
//go:noinline
func (g *Guard) TeamAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userType := ctx.Value(web.ContextKeyUserType).(string)
		teamUserRoles := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)

		if userType != thunderdome.AdminUserType &&
			(teamUserRoles.TeamRole == nil || *teamUserRoles.TeamRole != thunderdome.AdminUserType) &&
			(teamUserRoles.DepartmentRole == nil || *teamUserRoles.DepartmentRole != thunderdome.AdminUserType) &&
			(teamUserRoles.OrganizationRole == nil || *teamUserRoles.OrganizationRole != thunderdome.AdminUserType) {
			g.Logger.Ctx(ctx).Warn("middleware teamAdminOnly REQUIRES_TEAM_ADMIN",
				zap.Any("team_user_roles", teamUserRoles),
				zap.String("user_type", userType))
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_ADMIN"))
			return
		}

		h(w, r.WithContext(ctx))
	}
}

// SubscribedOrgOnly validates that the request was made by a subscribed organization only
//
//go:noinline
func (g *Guard) SubscribedOrgOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID := r.PathValue("orgId")
		idErr := validate.Var(orgID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if !g.Options.SubscriptionsEnabled {
			h(w, r)
			return
		}

		if userType != thunderdome.AdminUserType {
			subscribed, err := g.Organizations.OrganizationIsSubscribed(ctx, orgID)
			if err != nil || !subscribed {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_SUBSCRIPTION_REQUIRED"))
				return
			}
		}

		h(w, r.WithContext(ctx))
	}
}

// SubscribedTeamOnly validates that the request was made by a subscribed team only
//
//go:noinline
func (g *Guard) SubscribedTeamOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userType := ctx.Value(web.ContextKeyUserType).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if !g.Options.SubscriptionsEnabled {
			h(w, r)
			return
		}

		if userType != thunderdome.AdminUserType {
			subscribed, err := g.Teams.TeamIsSubscribed(ctx, teamID)
			if err != nil || !subscribed {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "TEAM_SUBSCRIPTION_REQUIRED"))
				return
			}
		}

		h(w, r.WithContext(ctx))
	}
}
