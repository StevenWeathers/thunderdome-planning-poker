package authapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type mfaRemoveRequestBody struct {
	Password string `json:"password" validate:"max=256"`
	Passcode string `json:"passcode" validate:"max=16"`
} //	@name	http.mfaRemoveRequestBody

// handleMFARemove removes MFA requirement from user auth
//
//	@Summary		Remove MFA
//	@Description	Removes MFA requirement from user auth after confirming the password and an authenticator passcode,
//	@Description	so a stolen session alone can't turn it off. The user is emailed when it is removed.
//	@Tags			auth
//	@Param			request	body	mfaRemoveRequestBody	true	"password and passcode"
//	@Success		200
//	@Failure		400	object	http.standardJsonResponse{}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		429	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Router			/auth/mfa [delete]
func (s *Service) handleMFARemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		var body mfaRemoveRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if !s.confirmUser(w, r, sessionUserID, body.Password, body.Passcode) {
			return
		}

		err := s.AuthDataSvc.MFARemove(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMFARemove error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		// the account owner is told, as it weakens the account. A failure only needs logging.
		if owner, ownerErr := s.UserDataSvc.GetUserByID(ctx, sessionUserID); ownerErr != nil {
			s.Logger.Ctx(ctx).Error("handleMFARemove error", zap.Error(ownerErr),
				zap.String("session_user_id", sessionUserID))
		} else if emailErr := s.Email.SendMFARemoved(owner.Name, owner.Email, time.Now()); emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleMFARemove error sending email", zap.Error(emailErr),
				zap.String("session_user_id", sessionUserID))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// confirmUser checks the password, and the authenticator passcode with 2FA, that a session alone can't stand in for.
// It responds and returns false when the user isn't confirmed.
func (s *Service) confirmUser(w http.ResponseWriter, r *http.Request, userID string, password string, passcode string) bool {
	ctx := r.Context()

	if s.reauthLimiter != nil && !s.reauthLimiter.Allow(userID, time.Now()) {
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
		return false
	}

	err := s.AuthDataSvc.ReauthUser(ctx, userID, password, passcode)
	var lockout *thunderdome.MFALockoutError
	switch {
	case err == nil:
		// a right password and code aren't guesses, so they don't count against the limit
		if s.reauthLimiter != nil {
			s.reauthLimiter.Reset(userID)
		}
		return true
	case errors.Is(err, thunderdome.ErrReauthFailed), errors.Is(err, thunderdome.ErrReauthNeedsPassword):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrMFAAttemptsExceeded):
		if errors.As(err, &lockout) {
			if emailErr := s.Email.SendMFALockout(lockout.UserName, lockout.Email, lockout.Minutes,
				!s.Config.MagicLinkRequired, s.Config.MagicLinkEnabled); emailErr != nil {
				s.Logger.Ctx(ctx).Error("confirmUser error sending lockout email", zap.Error(emailErr),
					zap.String("session_user_id", userID))
			}
		}
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, thunderdome.ErrMFAAttemptsExceeded.Error()))
	default:
		s.Logger.Ctx(ctx).Error("confirmUser error", zap.Error(err), zap.String("session_user_id", userID))
		web.Failure(w, http.StatusInternalServerError, err)
	}

	return false
}
