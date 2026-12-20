package failure

import (
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Project writes the response matching a project data service error, logging unexpected ones
func (f Reporter) Project(w http.ResponseWriter, r *http.Request, action string, err error, fields ...zap.Field) {
	switch {
	case errors.Is(err, thunderdome.ErrMemberDisabled):
		f.Member(w, r, err)
	case errors.Is(err, thunderdome.ErrProjectNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrProjectNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectUserNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrProjectUserNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectTeamNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrProjectTeamNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectTeamNotEligible):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrProjectTeamNotEligible.Error()))
	case errors.Is(err, thunderdome.ErrProjectInviteNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrProjectInviteNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectKeyImmutable):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrProjectKeyImmutable.Error()))
	case errors.Is(err, thunderdome.ErrProjectUpdateInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrProjectUpdateInvalid.Error()))
	case errors.Is(err, thunderdome.ErrProjectUpdateNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrProjectUpdateNotFound.Error()))
	case errors.Is(err, thunderdome.ErrProjectExportBusy):
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.ECONFLICT, thunderdome.ErrProjectExportBusy.Error()))
	case errors.Is(err, thunderdome.ErrProjectArchived):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrProjectArchived.Error()))
	case errors.Is(err, thunderdome.ErrProjectKeyExists):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrProjectKeyExists.Error()))
	case errors.Is(err, thunderdome.ErrProjectItemLookupsUnavailable):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrProjectItemLookupsUnavailable.Error()))
	default:
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		fields = append(fields, zap.Error(err), zap.String("session_user_id", sessionUserID))
		f.Logger.Ctx(ctx).Error(action+" error", fields...)
		web.Failure(w, http.StatusInternalServerError, err)
	}
}
