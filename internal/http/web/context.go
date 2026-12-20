package web

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ContextKey keys what the access middleware adds to a request's context
type ContextKey string

// What the access middleware tells handlers about the request
const (
	ContextKeyUserID          ContextKey = "userId"
	ContextKeyUserType        ContextKey = "userType"
	ContextKeyAPIKeyAuth      ContextKey = "apiKeyAuth"
	ContextKeyDelegatedUser   ContextKey = "delegatedUser"
	ContextKeyInviteByCode    ContextKey = "inviteByCode"
	ContextKeyUserTeamRoles   ContextKey = "userTeamRoles"
	ContextKeyOrgRole         ContextKey = "orgRole"
	ContextKeyDepartmentRole  ContextKey = "departmentRole"
	ContextKeyUserProjectRole ContextKey = "userProjectRole"
	// ContextKeySSOOrganizationID is the organization whose SSO the session or API key in use came through
	ContextKeySSOOrganizationID ContextKey = "ssoOrganizationId"
)

// SessionUserID is the ID of the user making the request, empty when nobody is signed in
func SessionUserID(r *http.Request) string {
	id, _ := r.Context().Value(ContextKeyUserID).(string)

	return id
}

// ScopeFeaturePathNames is the path value holding the ID of each kind of scope
var ScopeFeaturePathNames = map[thunderdome.ScopeFeatureKind]string{
	thunderdome.ScopeFeatureOrganization: "orgId",
	thunderdome.ScopeFeatureDepartment:   "departmentId",
	thunderdome.ScopeFeatureTeam:         "teamId",
	// projects run peer reviews, and hide no features this way
	thunderdome.ReviewScopeProject: "projectId",
}

// ViewerID is the user whose access limits what a request lists, empty for a global admin who sees everything
func ViewerID(r *http.Request) string {
	if userType, _ := r.Context().Value(ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return ""
	}

	return SessionUserID(r)
}

// IsAdminRole reports whether a team, department or organization role is an admin's
func IsAdminRole(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }
