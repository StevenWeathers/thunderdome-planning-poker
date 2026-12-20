package authapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type verificationResendRequestBody struct {
	Email string `json:"email" validate:"required,email,max=320"`
} //	@name	http.verificationResendRequestBody

// handleVerificationResend emails a new verification link to a password user who can't sign in until they verify,
// responding the same whether or not an account exists, is verified, or was sent one just now
//
//	@Summary		Resend Verification Email
//	@Description	Emails a new link to verify the email of an account that signs in with a password, responding the same
//	@Description	whatever the state of the account. One is sent per account every 3 minutes.
//	@Description	*Endpoint only available when verified emails are required
//	@Tags			auth
//	@Produce		json
//	@Param			request	body	verificationResendRequestBody	true	"verification resend object"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		429		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/auth/verify/resend [post]
func (s *Service) handleVerificationResend() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if s.verifyResendLimiter != nil &&
			!s.verifyResendLimiter.Allow(ratelimit.ClientAddr(r, s.Config.TrustedProxies), time.Now()) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		var body verificationResendRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.Email = strings.TrimSpace(body.Email)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		user, verifyID, err := s.AuthDataSvc.ResendVerification(ctx, body.Email)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleVerificationResend error", zap.Error(err),
				zap.String("user_email", web.SanitizeForLogs(body.Email)))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		// sent after responding, so how long this takes doesn't tell whether there was an account
		if user != nil {
			logger := s.Logger.Ctx(ctx)
			go func() {
				if emailErr := s.Email.SendEmailVerification(user.Name, user.Email, verifyID); emailErr != nil {
					logger.Error("handleVerificationResend error sending verification email", zap.Error(emailErr),
						zap.String("user_email", web.SanitizeForLogs(user.Email)))
				}
			}()
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAdminVerifyUser marks a user's email verified
//
//	@Summary		Verify User Email
//	@Description	Marks the user's email verified without them opening the emailed link, for an account whose
//	@Description	email can't be reached
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to verify"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/verify [patch]
func (s *Service) handleAdminVerifyUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)

		if idErr := validate.Var(userID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.AuthDataSvc.AdminVerifyUser(ctx, userID)
		if errors.Is(err, thunderdome.ErrUserNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		} else if err != nil {
			s.Logger.Ctx(ctx).Error("handleAdminVerifyUser error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.Logger.Ctx(ctx).Info("admin verified user email",
			zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))

		web.Success(w, http.StatusOK, nil, nil)
	}
}
