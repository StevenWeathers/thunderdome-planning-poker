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

// The guards below only read the request and answer it. What a user is in an organization, department or team is
// decided by orgScope, departmentScope, teamScope and subscribedOnly in scope.go.

// OrgUserOnly validates that the request was made by a valid user of the organization
//
//go:noinline
func (g *Guard) OrgUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID, ok := pathUUID(w, r, "orgId")
		if !ok {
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

		g.serveOrgScope(h, w, r, userID, userType, orgID, false)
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
		orgID, ok := pathUUID(w, r, "orgId")
		if !ok {
			return
		}

		g.serveOrgScope(h, w, r, userID, userType, orgID, true)
	}
}

func (g *Guard) serveOrgScope(h http.HandlerFunc, w http.ResponseWriter, r *http.Request,
	userID, userType, orgID string, adminOnly bool) {
	ctx := r.Context()
	role, d := g.orgScope(ctx, userID, userType, orgID, adminOnly)
	if d != nil {
		d.write(w)
		return
	}
	if !g.verifyOrgPath(w, r) {
		return
	}

	h(w, r.WithContext(context.WithValue(ctx, web.ContextKeyOrgRole, role)))
}

// DepartmentUserOnly validates that the request was made by a valid user of the organization (with department role)
//
//go:noinline
func (g *Guard) DepartmentUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return g.departmentOnly(h, false)
}

// DepartmentAdminOnly validates that the request was made by an ADMIN of the organization (with department role)
//
//go:noinline
func (g *Guard) DepartmentAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return g.departmentOnly(h, true)
}

//go:noinline
func (g *Guard) departmentOnly(h http.HandlerFunc, adminOnly bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		orgID, ok := pathUUID(w, r, "orgId")
		if !ok {
			return
		}
		departmentID, ok := pathUUID(w, r, "departmentId")
		if !ok {
			return
		}

		orgRole, departmentRole, d := g.departmentScope(ctx, userID, userType, orgID, departmentID, adminOnly)
		if d != nil {
			if !adminOnly {
				g.Logger.Ctx(ctx).Warn("middleware departmentUserOnly "+d.err.Error(),
					zap.String("user_id", userID),
					zap.String("org_id", orgID),
					zap.String("department_id", departmentID))
			}
			d.write(w)
			return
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
		teamID, ok := pathUUID(w, r, "teamId")
		if !ok {
			return
		}

		roles, d := g.teamScope(ctx, userID, userType, teamID, IsReadRequest(r))
		if d != nil {
			d.write(w)
			return
		}
		if !g.verifyOrgPath(w, r) {
			return
		}

		h(w, r.WithContext(context.WithValue(ctx, web.ContextKeyUserTeamRoles, roles)))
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

		if !teamAllowed(userType, teamUserRoles, true) {
			g.Logger.Ctx(ctx).Warn("middleware teamAdminOnly REQUIRES_TEAM_ADMIN",
				zap.Any("team_user_roles", teamUserRoles),
				zap.String("user_type", userType))
			forbidden("REQUIRES_TEAM_ADMIN").write(w)
			return
		}

		h(w, r)
	}
}

// SubscribedOrgOnly validates that the request was made by a subscribed organization only
//
//go:noinline
func (g *Guard) SubscribedOrgOnly(h http.HandlerFunc) http.HandlerFunc {
	return g.subscribedOnly(h, "orgId", "ORGANIZATION_SUBSCRIPTION_REQUIRED",
		func(ctx context.Context, id string) (bool, error) {
			return g.Organizations.OrganizationIsSubscribed(ctx, id)
		})
}

// SubscribedTeamOnly validates that the request was made by a subscribed team only
//
//go:noinline
func (g *Guard) SubscribedTeamOnly(h http.HandlerFunc) http.HandlerFunc {
	return g.subscribedOnly(h, "teamId", "TEAM_SUBSCRIPTION_REQUIRED",
		func(ctx context.Context, id string) (bool, error) { return g.Teams.TeamIsSubscribed(ctx, id) })
}
