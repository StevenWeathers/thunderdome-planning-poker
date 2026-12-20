package access

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ItemViewer is the session user as the one who looks at links into other projects
func ItemViewer(r *http.Request) thunderdome.ItemViewer {
	userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
	userType, _ := r.Context().Value(web.ContextKeyUserType).(string)

	return thunderdome.ItemViewer{UserID: userID, IsAdmin: userType == thunderdome.AdminUserType}
}

// UserViewer is the user of the path as the one looking across projects. A global admin looking at their own work or
// search sees every project, and needs no subscription.
func UserViewer(r *http.Request, userID string) thunderdome.ItemViewer {
	sessionID, _ := r.Context().Value(web.ContextKeyUserID).(string)
	userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
	isAdmin := userType == thunderdome.AdminUserType && strings.EqualFold(sessionID, userID)

	return thunderdome.ItemViewer{
		UserID: userID, IsAdmin: isAdmin,
	}
}
