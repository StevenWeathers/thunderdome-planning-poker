package failure

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// Ownership answers the errors of changing what belongs to someone else, and tells whether it was one
func Ownership(w http.ResponseWriter, err error) bool {
	switch err.Error() {
	case "REQUIRES_COMMENT_OWNER", "REQUIRES_CHECKIN_OWNER", "REQUIRES_KUDO_OWNER", "REACTION_CHANGE_NOT_ALLOWED":
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
	case "CHECKIN_COMMENT_NOT_FOUND", "CHECKIN_NOT_FOUND", "RETRO_ACTION_COMMENT_NOT_FOUND", "RETRO_ACTION_NOT_FOUND":
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		return false
	}

	return true
}
