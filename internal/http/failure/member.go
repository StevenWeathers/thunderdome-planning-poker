package failure

import (
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Member answers an error of adding, inviting, disabling or enabling a member
func (f Reporter) Member(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrMemberDisabled):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrMemberDisabled.Error()))
	case errors.Is(err, thunderdome.ErrMemberNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrMemberNotFound.Error()))
	case errors.Is(err, thunderdome.ErrMemberDisableSelf):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrMemberDisableSelf.Error()))
	case errors.Is(err, thunderdome.ErrMemberDisableLastAdmin):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrMemberDisableLastAdmin.Error()))
	default:
		web.Failure(w, http.StatusInternalServerError, err)
	}
}
