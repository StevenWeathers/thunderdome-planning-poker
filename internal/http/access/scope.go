package access

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// denial is a refusal of a request, with the status and error to answer it with.
type denial struct {
	status int
	err    error
}

func forbidden(code string) *denial {
	return &denial{status: http.StatusForbidden, err: web.Errorf(web.EUNAUTHORIZED, code)}
}

func (d *denial) write(w http.ResponseWriter) {
	web.Failure(w, d.status, d.err)
}

// pathUUID reads a required UUID path value. When it is missing or malformed it answers 400 and reports false.
func pathUUID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	id := r.PathValue(name)
	if err := validate.Var(id, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", false
	}
	return id, true
}

func isAdminRole(role *string) bool {
	return role != nil && *role == thunderdome.AdminUserType
}

// orgScope decides what a user is in an organization. Application admins count as organization admins.
// With adminOnly, only an organization admin passes. It returns the user's organization role.
func (g *Guard) orgScope(ctx context.Context, userID, userType, orgID string, adminOnly bool) (string, *denial) {
	if userType == thunderdome.AdminUserType {
		return thunderdome.AdminUserType, nil
	}

	role, err := g.Organizations.OrganizationUserRole(ctx, userID, orgID)
	if err != nil {
		return "", forbidden("ORGANIZATION_USER_REQUIRED")
	}
	if adminOnly && role != thunderdome.AdminUserType {
		return "", forbidden("REQUIRES_ORG_ADMIN")
	}

	return role, nil
}

// departmentScope decides what a user is in a department. Application admins count as admins of both levels.
// A department user needs a department role or to be an organization admin; with adminOnly, a department admin
// or organization admin. It returns the user's organization and department roles.
func (g *Guard) departmentScope(ctx context.Context, userID, userType, orgID, departmentID string,
	adminOnly bool) (string, string, *denial) {
	if userType == thunderdome.AdminUserType {
		return thunderdome.AdminUserType, thunderdome.AdminUserType, nil
	}

	orgRole, departmentRole, err := g.Organizations.DepartmentUserRole(ctx, userID, orgID, departmentID)

	var d *denial
	switch {
	case err != nil || (departmentRole == "" && orgRole != thunderdome.AdminUserType):
		d = forbidden("REQUIRES_DEPARTMENT_USER")
	case adminOnly && departmentRole != thunderdome.AdminUserType && orgRole != thunderdome.AdminUserType:
		d = forbidden("REQUIRES_DEPARTMENT_OR_ORGANIZATION_ADMIN")
	}
	if d != nil {
		return "", "", d
	}

	return orgRole, departmentRole, nil
}

// teamAllowed tells whether a user's roles around a team let them in. Application admins and admins of the team's
// department or organization always do. Otherwise a team user needs to be in the team itself, and with adminOnly a
// team admin.
func teamAllowed(userType string, roles *thunderdome.UserTeamRoleInfo, adminOnly bool) bool {
	if userType == thunderdome.AdminUserType || isAdminRole(roles.DepartmentRole) || isAdminRole(roles.OrganizationRole) {
		return true
	}
	if adminOnly {
		return isAdminRole(roles.TeamRole)
	}
	return roles.AssociationLevel == "TEAM"
}

// teamScope decides what a user is in a team. A viewer may only read, so a write by one is denied unless they are
// an application admin. It returns the user's roles around the team.
func (g *Guard) teamScope(ctx context.Context, userID, userType, teamID string,
	isRead bool) (*thunderdome.UserTeamRoleInfo, *denial) {
	roles, err := g.Teams.TeamUserRolesByUserID(ctx, userID, teamID)
	if err != nil && err.Error() == "TEAM_NOT_FOUND" {
		g.Logger.Ctx(ctx).Warn("middleware teamUserOnly TEAM_NOT_FOUND",
			zap.Any("team_user_roles", roles),
			zap.String("user_type", userType))
		return nil, &denial{status: http.StatusNotFound, err: web.Errorf(web.ENOTFOUND, "TEAM_NOT_FOUND")}
	}
	if err != nil || !teamAllowed(userType, roles, false) {
		g.Logger.Ctx(ctx).Warn("middleware teamUserOnly REQUIRES_TEAM_USER",
			zap.Any("team_user_roles", roles),
			zap.String("user_type", userType))
		return nil, forbidden("REQUIRES_TEAM_USER")
	}

	if !isRead && userType != thunderdome.AdminUserType && roles.IsViewer() {
		return nil, forbidden(thunderdome.ErrViewerReadOnly.Error())
	}

	return roles, nil
}

// subscribedOnly lets a request through when the entity in its path is subscribed. Without subscriptions enabled
// every request passes, and application admins always do.
//
//go:noinline
func (g *Guard) subscribedOnly(h http.HandlerFunc, pathKey, code string,
	subscribed func(ctx context.Context, id string) (bool, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userType := ctx.Value(web.ContextKeyUserType).(string)
		id, ok := pathUUID(w, r, pathKey)
		if !ok {
			return
		}

		if g.Options.SubscriptionsEnabled && userType != thunderdome.AdminUserType {
			isSubscribed, err := subscribed(ctx, id)
			if err != nil || !isSubscribed {
				forbidden(code).write(w)
				return
			}
		}

		h(w, r)
	}
}
