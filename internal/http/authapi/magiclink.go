package authapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type magicLinkRequestBody struct {
	Email string `json:"email" validate:"required,email,max=320"`
} //	@name	http.magicLinkRequestBody

// handleMagicLinkRequest emails a login link, responding the same whether or not an account exists
//
//	@Summary		Request Magic Link
//	@Description	Emails a single use login link, or a notice that no account uses the email
//	@Description	*Endpoint only available when magic link authentication is enabled
//	@Tags			auth
//	@Produce		json
//	@Param			request	body	magicLinkRequestBody	true	"magic link request object"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/auth/magic-link [post]
func (s *Service) handleMagicLinkRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var body magicLinkRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.Email = strings.TrimSpace(body.Email)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		request, err := s.AuthDataSvc.CreateMagicLink(ctx, body.Email, s.Config.MagicLinkRequired)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMagicLinkRequest error", zap.Error(err),
				zap.String("user_email", web.SanitizeForLogs(body.Email)))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if request != nil {
			var emailErr error
			if request.Token != "" {
				emailErr = s.Email.SendMagicLink(request.UserName, request.Email, request.Token)
			} else {
				emailErr = s.Email.SendMagicLinkNoAccount(request.Email, s.Config.AllowRegistration)
			}
			// only log, a failure response would reveal something about the account
			if emailErr != nil {
				s.Logger.Ctx(ctx).Error("handleMagicLinkRequest error sending email", zap.Error(emailErr),
					zap.String("user_email", web.SanitizeForLogs(request.Email)))
			}
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type magicLinkLoginRequestBody struct {
	Token string `json:"token" validate:"required,max=128"`
} //	@name	http.magicLinkLoginRequestBody

// handleMagicLinkLogin logs the user in with a magic link token
//
//	@Summary		Login Magic Link
//	@Description	attempts to log the user in with a single use token from an emailed link
//	@Description	*Endpoint only available when magic link authentication is enabled
//	@Tags			auth
//	@Produce		json
//	@Param			credentials	body	magicLinkLoginRequestBody	true	"magic link login object"
//	@Success		200			object	http.standardJsonResponse{data=loginResponse}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		401			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/auth/magic-link/login [post]
func (s *Service) handleMagicLinkLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var body magicLinkLoginRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		authedUser, credential, sessionID, err := s.AuthDataSvc.AuthUserMagicLink(ctx, body.Token)
		if errors.Is(err, thunderdome.ErrMagicLinkInvalid) {
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, err.Error()))
			return
		} else if errors.Is(err, thunderdome.ErrSSORequired) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrSSORequired.Error()))
			return
		} else if err != nil {
			s.Logger.Ctx(ctx).Error("handleMagicLinkLogin error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		res := loginResponse{
			User:        authedUser,
			SessionId:   sessionID,
			MFARequired: credential.MFAEnabled,
			Subscribed:  s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, authedUser.ID) == nil,
		}

		// with MFA the cookie is only set once the passcode is validated
		if !res.MFARequired {
			if cookieErr := s.Cookie.CreateSessionCookie(w, sessionID); cookieErr != nil {
				s.Logger.Ctx(ctx).Error("handleMagicLinkLogin error", zap.Error(cookieErr),
					zap.String("session_user_id", authedUser.ID))
				web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
				return
			}
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

// sendRegistrationLink emails a new account its first login link. Failures are only logged, the account
// exists by now and another link can be requested from the login page.
func (s *Service) sendRegistrationLink(ctx context.Context, userID string, userName string, userEmail string) {
	token, err := s.AuthDataSvc.CreateRegistrationMagicLink(ctx, userID, userEmail)
	if err == nil {
		err = s.Email.SendRegistrationLink(userName, userEmail, token)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("sendRegistrationLink error", zap.Error(err),
			zap.String("user_email", web.SanitizeForLogs(userEmail)))
	}
}
