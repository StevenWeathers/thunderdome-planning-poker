package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type mfaRemoveRequestBody struct {
	Password string `json:"password" validate:"max=256"`
	Passcode string `json:"passcode" validate:"max=16"`
}

// handleMFARemove removes MFA requirement from user auth
//
//	@Summary		Remove MFA
//	@Description	Removes MFA requirement from user auth after confirming the password and an authenticator passcode,
//	@Description	so a stolen session alone can't turn it off. The user is emailed when it is removed.
//	@Tags			auth
//	@Param			request	body	mfaRemoveRequestBody	true	"password and passcode"
//	@Success		200
//	@Failure		400	object	standardJsonResponse{}
//	@Failure		403	object	standardJsonResponse{}
//	@Failure		429	object	standardJsonResponse{}
//	@Failure		500	object	standardJsonResponse{}
//	@Router			/auth/mfa [delete]
func (s *Service) handleMFARemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)

		var body mfaRemoveRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if !s.confirmUser(w, r, sessionUserID, body.Password, body.Passcode) {
			return
		}

		err := s.AuthDataSvc.MFARemove(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMFARemove error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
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

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// confirmUser checks the password, and the authenticator passcode with 2FA, that a session alone can't stand in for.
// It responds and returns false when the user isn't confirmed.
func (s *Service) confirmUser(w http.ResponseWriter, r *http.Request, userID string, password string, passcode string) bool {
	ctx := r.Context()

	if s.reauthLimiter != nil && !s.reauthLimiter.allow(userID, time.Now()) {
		s.Failure(w, r, http.StatusTooManyRequests, Errorf(EINVALID, "RATE_LIMITED"))
		return false
	}

	err := s.AuthDataSvc.ReauthUser(ctx, userID, password, passcode)
	var lockout *thunderdome.MFALockoutError
	switch {
	case err == nil:
		// a right password and code aren't guesses, so they don't count against the limit
		if s.reauthLimiter != nil {
			s.reauthLimiter.reset(userID)
		}
		return true
	case errors.Is(err, thunderdome.ErrReauthFailed), errors.Is(err, thunderdome.ErrPasskeyNeedsPassword):
		s.Failure(w, r, http.StatusForbidden, Errorf(EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrMFAAttemptsExceeded):
		if errors.As(err, &lockout) {
			if emailErr := s.Email.SendMFALockout(lockout.UserName, lockout.Email, lockout.Minutes,
				!s.Config.MagicLinkRequired, s.Config.MagicLinkEnabled); emailErr != nil {
				s.Logger.Ctx(ctx).Error("confirmUser error sending lockout email", zap.Error(emailErr),
					zap.String("session_user_id", userID))
			}
		}
		s.Failure(w, r, http.StatusTooManyRequests, Errorf(EINVALID, thunderdome.ErrMFAAttemptsExceeded.Error()))
	default:
		s.Logger.Ctx(ctx).Error("confirmUser error", zap.Error(err), zap.String("session_user_id", userID))
		s.Failure(w, r, http.StatusInternalServerError, err)
	}

	return false
}
