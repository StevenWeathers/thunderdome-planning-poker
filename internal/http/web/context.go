package web

import "net/http"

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
