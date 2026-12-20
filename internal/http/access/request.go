package access

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsReadRequest reports whether the request only reads
func IsReadRequest(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}

// IsGlobalAdmin reports whether the request is by an application admin
func IsGlobalAdmin(r *http.Request) bool {
	userType, _ := r.Context().Value(web.ContextKeyUserType).(string)

	return userType == thunderdome.AdminUserType
}

// IsProjectAdmin reports whether the request is by an admin of its project, or an application admin
func IsProjectAdmin(r *http.Request) bool {
	role, _ := r.Context().Value(web.ContextKeyUserProjectRole).(string)

	return IsGlobalAdmin(r) || role == thunderdome.AdminUserType
}
