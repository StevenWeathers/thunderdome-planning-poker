package userapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type userAvatarResponse struct {
	Avatar string `json:"avatar"`
} //	@name	http.userAvatarResponse

// IsUserAvatarUpload matches the API route that takes a picture as its body, which applies its own limit after
// confirming who is asking
func IsUserAvatarUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/users/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	userID, ok := strings.CutSuffix(rest, "/avatar")

	return ok && userID != "" && !strings.Contains(userID, "/")
}

// handleUserAvatarUpload makes a picture the user's avatar
//
//	@Summary		Upload User Avatar
//	@Description	stores a PNG, JPEG, GIF or WebP picture sent as the request body, of at most 2 MB and 8000 pixels a
//	@Description	side, as the user's avatar. The middle of it is kept as a square of 256 pixels and nothing else of the
//	@Description	file is. With subscriptions enabled the user needs an active subscription, which includes belonging
//	@Description	to a subscribed team or organization. Needs a registered user.
//	@Tags			user
//	@Accept			png,jpeg,gif
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Param			image	body		string	true	"the picture"
//	@Success		200		{object}	http.standardJsonResponse{data=userAvatarResponse}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		413		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/avatar [post]
func (s *Service) handleUserAvatarUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userID := r.PathValue("userId")

		// other sites can't send an image content type without the browser asking first
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || !strings.HasPrefix(mediaType, "image/") {
			s.userAvatarFailure(w, r, "upload user avatar", thunderdome.ErrImageInvalid)
			return
		}

		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(web.ImageTransferTimeout))
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.UserAvatarMaxBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				err = thunderdome.ErrImageTooLarge
			} else {
				err = thunderdome.ErrImageInvalid
			}
			s.userAvatarFailure(w, r, "upload user avatar", err)
			return
		}

		// the bytes decide the type, not what the request claims
		avatar, err := thunderdome.NewUserAvatar(data)
		if err != nil {
			s.userAvatarFailure(w, r, "upload user avatar", err)
			return
		}

		setting, err := s.UserDataSvc.SetUserAvatar(ctx, userID, avatar)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserAvatarUpload error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, userAvatarResponse{Avatar: setting}, nil)
	}
}

// handleGetUserAvatarImage serves the picture a user uploaded as their avatar
//
//	@Summary		Get User Avatar Picture
//	@Description	get the picture a user uploaded as their avatar, for any signed in user to see
//	@Tags			user
//	@Produce		png
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{file}		file
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/avatar [get]
func (s *Service) handleGetUserAvatarImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		avatar, err := s.UserDataSvc.GetUserAvatar(r.Context(), userID)
		if err != nil {
			s.userAvatarFailure(w, r, "get user avatar", err)
			return
		}

		w.Header().Set("Content-Type", avatar.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(avatar.Data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// only the viewer's browser may keep it, and not for so long that a removed picture goes on being shown. A
		// new picture is read from a new address.
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(avatar.Data)
	}
}

// handleUserAvatarDelete removes the picture a user uploaded as their avatar
//
//	@Summary		Delete User Avatar
//	@Description	removes the picture the user uploaded as their avatar, which puts their avatar back to the default.
//	@Description	A user can remove their own and an admin can remove anyone's.
//	@Tags			user
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	http.standardJsonResponse{data=userAvatarResponse}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/avatar [delete]
func (s *Service) handleUserAvatarDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userID := r.PathValue("userId")

		if err := s.UserDataSvc.DeleteUserAvatar(ctx, userID); err != nil {
			s.Logger.Ctx(ctx).Error("handleUserAvatarDelete error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, userAvatarResponse{Avatar: "robohash"}, nil)
	}
}

// userAvatarFailure writes the response matching an avatar error, which is the client's to fix unless unexpected
func (s *Service) userAvatarFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrAvatarNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrAvatarNotFound.Error()))
	case errors.Is(err, thunderdome.ErrImageTooLarge):
		web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, thunderdome.ErrImageTooLarge.Error()))
	case errors.Is(err, thunderdome.ErrImageInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrImageInvalid.Error()))
	case errors.Is(err, thunderdome.ErrImageDimensions):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrImageDimensions.Error()))
	default:
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		s.Logger.Ctx(ctx).Error(action+" error", zap.Error(err), zap.String("entity_user_id", r.PathValue("userId")),
			zap.String("session_user_id", sessionUserID))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}
