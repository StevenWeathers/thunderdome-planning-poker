package authapi

import (
	"errors"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleAdminMFARemove removes the MFA of any user and ends their sessions
//
//	@Summary		Remove User MFA
//	@Description	Removes a user's two-factor authentication and ends all their sessions, for when they've lost their
//	@Description	authenticator. Their password and passkeys are kept, and they are emailed. Admins can't remove their
//	@Description	own, which needs their password and a passcode.
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/mfa [delete]
func (s *Service) handleAdminMFARemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if userID == sessionUserID {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "CANNOT_REMOVE_OWN_MFA"))
			return
		}

		logFailure := func(err error) {
			s.Logger.Ctx(ctx).Error("handleAdminMFARemove error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if errors.Is(err, thunderdome.ErrUserNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrUserNotFound.Error()))
			return
		} else if err != nil {
			logFailure(err)
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if user.MFAEnabled == nil || !*user.MFAEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "MFA_NOT_ENABLED"))
			return
		}

		// sessions end first, so a failure never leaves MFA off with them alive, where a retry would be refused
		if err = s.AuthDataSvc.DeleteUserSessionsExcept(ctx, userID, ""); err == nil {
			s.DisconnectUser(userID)
			err = s.AuthDataSvc.MFARemove(ctx, userID)
		}
		if err != nil {
			logFailure(err)
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.Logger.Ctx(ctx).Info("admin removed user MFA",
			zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))

		if emailErr := s.Email.SendAdminMFARemoved(user.Name, user.Email, time.Now()); emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleAdminMFARemove error sending email", zap.Error(emailErr),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
