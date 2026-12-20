package authapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/registration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type userLoginRequestBody struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6,max=72"`
} //	@name	http.userLoginRequestBody

type loginResponse struct {
	User        *thunderdome.User `json:"user"`
	SessionId   string            `json:"sessionId"`
	MFARequired bool              `json:"mfaRequired"`
	Subscribed  bool              `json:"subscribed"`
} //	@name	http.loginResponse

// handleLogin attempts to log in the user
//
//	@Summary		Login
//	@Description	attempts to log the user in with provided credentials
//	@Description	*Endpoint only available when LDAP and header auth are not enabled
//	@Tags			auth
//	@Produce		json
//	@Param			credentials	body	userLoginRequestBody	false	"user login object"
//	@Success		200			object	http.standardJsonResponse{data=loginResponse}
//	@Failure		401			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/auth [post]
func (s *Service) handleLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = userLoginRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		authedUser, credential, sessionID, err := s.AuthDataSvc.AuthUser(ctx, u.Email, u.Password)
		var ssoRequired *thunderdome.SSORequiredError
		if errors.As(err, &ssoRequired) {
			s.offerOrgSSOLinkPass(w, r, ssoRequired)
			return
		}
		if errors.Is(err, thunderdome.ErrEmailNotVerified) || errors.Is(err, thunderdome.ErrSSORequired) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, errorCodeOf(err)))
			return
		}
		if err != nil {
			userErr := err.Error()
			if userErr == "USER_NOT_FOUND" || userErr == "INVALID_PASSWORD" || userErr == "USER_DISABLED" {
				web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_LOGIN"))
			} else {
				s.Logger.Ctx(ctx).Error("handleLogin error", zap.Error(err),
					zap.String("user_email", web.SanitizeForLogs(u.Email)))
				web.Failure(w, http.StatusInternalServerError, err)
			}
			return
		}

		subscribed := s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, authedUser.ID)

		res := loginResponse{
			User:        authedUser,
			SessionId:   sessionID,
			MFARequired: credential.MFAEnabled,
			Subscribed:  subscribed == nil,
		}

		if res.MFARequired {
			web.Success(w, http.StatusOK, res, nil)
			return
		}

		cookieErr := s.Cookie.CreateSessionCookie(w, sessionID)
		if cookieErr != nil {
			s.Logger.Ctx(ctx).Error("handleLogin error", zap.Error(cookieErr),
				zap.String("session_id", sessionID), zap.String("session_user_id", authedUser.ID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

type userLoginLdapRequestBody struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
} //	@name	http.userLoginLdapRequestBody

// handleLdapLogin attempts to authenticate the user by looking up and authenticating
// via ldap, and then creates the user if not existing and logs them in
//
//	@Summary		Login LDAP
//	@Description	attempts to log the user in with provided credentials
//	@Description	*Endpoint only available when LDAP is enabled
//	@Tags			auth
//	@Produce		json
//	@Param			credentials	body	userLoginLdapRequestBody	false	"user ldap login object"
//	@Success		200			object	http.standardJsonResponse{data=loginResponse}
//	@Failure		401			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/auth/ldap [post]
func (s *Service) handleLdapLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = userLoginLdapRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		authedUser, sessionID, err := s.authAndCreateUserLdap(ctx, u.Email, u.Password)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleLdapLogin error", zap.Error(err),
				zap.String("user_email", web.SanitizeForLogs(u.Email)))
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_LOGIN"))
			return
		}

		res := loginResponse{
			User:        authedUser,
			SessionId:   sessionID,
			MFARequired: false,
		}

		if res.MFARequired {
			web.Success(w, http.StatusOK, res, nil)
			return
		}

		cookieErr := s.Cookie.CreateSessionCookie(w, sessionID)
		if cookieErr != nil {
			s.Logger.Ctx(ctx).Error("handleLdapLogin error", zap.Error(cookieErr),
				zap.String("session_user_id", authedUser.ID), zap.String("session_id", sessionID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

// handleHeaderLogin authenticates the user by looking at configurable headers
// and then creates the user if one does not exist and logs them in
//
//	@Summary		Login Header
//	@Description	attempts to log the user in with provided credentials
//	@Description	*Endpoint only available when Header auth is enabled
//	@Tags			auth
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=loginResponse}
//	@Failure		401	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Router			/auth [get]
func (s *Service) handleHeaderLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		username := r.Header.Get(s.Config.AuthHeaderUsernameHeader)
		useremail := r.Header.Get(s.Config.AuthHeaderEmailHeader)

		if username == "" {
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EUNAUTHORIZED, "MISSING_AUTH_HEADER"))
			return
		}

		authedUser, sessionID, err := s.authAndCreateUserHeader(ctx, username, useremail)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleHeaderLogin error", zap.Error(err),
				zap.String("user_name", web.SanitizeForLogs(username)),
				zap.String("user_email", web.SanitizeForLogs(username)))
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_LOGIN"))
			return
		}

		res := loginResponse{
			User:        authedUser,
			SessionId:   sessionID,
			MFARequired: false,
		}

		if res.MFARequired {
			web.Success(w, http.StatusOK, res, nil)
			return
		}

		cookieErr := s.Cookie.CreateSessionCookie(w, sessionID)
		if cookieErr != nil {
			s.Logger.Ctx(ctx).Error("handleHeaderLogin error", zap.Error(cookieErr),
				zap.String("session_user_id", authedUser.ID), zap.String("session_id", sessionID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

type mfaLoginRequestBody struct {
	Passcode  string `json:"passcode" validate:"required"`
	SessionID string `json:"sessionId" validate:"required"`
} //	@name	http.mfaLoginRequestBody

// handleMFALogin attempts to log in the user with MFA token
//
//	@Summary		MFA Login
//	@Description	attempts to log the user in with provided MFA token
//	@Tags			auth
//	@Produce		json
//	@Param			credentials	body	mfaLoginRequestBody	false	"mfa login object"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		401			object	http.standardJsonResponse{}
//	@Failure		429			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/auth/mfa [post]
func (s *Service) handleMFALogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = mfaLoginRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		err := s.AuthDataSvc.MFATokenValidate(ctx, u.SessionID, u.Passcode)
		if errors.Is(err, thunderdome.ErrMFAAttemptsExceeded) {
			s.Logger.Ctx(ctx).Warn("handleMFALogin too many attempts")
			var lockout *thunderdome.MFALockoutError
			if errors.As(err, &lockout) {
				emailErr := s.Email.SendMFALockout(
					lockout.UserName, lockout.Email, lockout.Minutes, !s.Config.MagicLinkRequired, s.Config.MagicLinkEnabled)
				if emailErr != nil {
					s.Logger.Ctx(ctx).Error("handleMFALogin error sending lockout email", zap.Error(emailErr),
						zap.String("user_email", web.SanitizeForLogs(lockout.Email)))
				}
			}
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMFALogin error", zap.Error(err),
				zap.String("session_id", u.SessionID))
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_AUTHENTICATOR_TOKEN"))
			return
		}

		cookieErr := s.Cookie.CreateSessionCookie(w, u.SessionID)
		if cookieErr != nil {
			s.Logger.Ctx(ctx).Error("handleMFALogin error", zap.Error(cookieErr),
				zap.String("session_id", u.SessionID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleLogout clears the user CookieManager(s) ending session
//
//	@Summary		Logout
//	@Description	Logs the user out by deleting session cookies
//	@Tags			auth
//	@Success		200
//	@Router			/auth/logout [delete]
func (s *Service) handleLogout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionID, cookieErr := s.Cookie.ValidateSessionCookie(w, r)
		if cookieErr != nil {
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_USER"))
			return
		}

		err := s.AuthDataSvc.DeleteSession(ctx, sessionID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleLogout error", zap.Error(err),
				zap.String("session_id", sessionID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.Cookie.ClearUserCookies(w)
		web.Success(w, http.StatusOK, nil, nil)
	}
}

type guestUserCreateRequestBody struct {
	Name string `json:"name" validate:"required"`
} //	@name	http.guestUserCreateRequestBody

// handleCreateGuestUser registers a user as a guest user
//
//	@Summary		Create Guest User
//	@Description	Registers a user as a guest (non-authenticated)
//	@Tags			auth
//	@Produce		json
//	@Param			user	body	guestUserCreateRequestBody	false	"guest user object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/auth/guest [post]
func (s *Service) handleCreateGuestUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.Config.AllowGuests {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "GUESTS_USERS_DISABLED"))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = guestUserCreateRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		invalidUsername := web.ContainsLink(u.Name)
		if invalidUsername {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_USERNAME"))
			return
		}

		newUser, err := s.UserDataSvc.CreateUserGuest(ctx, u.Name)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCreateGuestUser error", zap.Error(err),
				zap.String("user_name", u.Name))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		cookieErr := s.Cookie.CreateUserCookie(w, newUser.ID)
		if cookieErr != nil {
			s.Logger.Ctx(ctx).Error("handleCreateGuestUser error", zap.Error(cookieErr),
				zap.String("session_user_id", newUser.ID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, newUser, nil)
	}
}

type userRegisterRequestBody struct {
	Name      string `json:"name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password1 string `json:"password1" validate:"required,min=6,max=72"`
	Password2 string `json:"password2" validate:"required,min=6,max=72,eqfield=Password1"`
} //	@name	http.userRegisterRequestBody

// handleUserRegistration registers a new authenticated user
//
//	@Summary		Create User
//	@Description	Registers a user (authenticated)
//	@Description	*When magic link login is required, passwords are ignored and not required, and no session is created:
//	@Description	the user logs in with the link emailed to them
//	@Tags			auth
//	@Produce		json
//	@Param			user	body	userRegisterRequestBody	false	"new user object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/auth/register [post]
func (s *Service) handleUserRegistration() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.Config.AllowRegistration {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "USER_REGISTRATION_DISABLED"))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = userRegisterRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		var inputErr error
		if s.Config.MagicLinkRequired {
			u.Password1, u.Password2 = "", ""
			inputErr = validate.StructExcept(u, "Password1", "Password2")
		} else {
			inputErr = validate.Struct(u)
		}
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		invalidUsername := web.ContainsLink(u.Name)
		if invalidUsername {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_USERNAME"))
			return
		}

		activeUserID, _ := s.Cookie.ValidateUserCookie(w, r)

		userName, userEmail, userPassword, accountErr := s.validateNewAccount(
			u.Name,
			strings.ToLower(u.Email),
			u.Password1,
			u.Password2,
		)

		if accountErr != nil {
			web.Failure(w, http.StatusBadRequest, accountErr)
			return
		}

		// an organization that requires its SSO for the domain makes its members' accounts, and those it made or
		// linked can't be shadowed by another account with their email
		if s.OrgSSODataSvc != nil {
			if route, err := s.OrgSSODataSvc.RouteEmail(ctx, userEmail); err != nil {
				s.Logger.Ctx(ctx).Error("handleUserRegistration error", zap.Error(err))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			} else if route != nil && route.Required {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrSSORequired.Error()))
				return
			}
			if exists, err := s.OrgSSODataSvc.EmailHasIdentity(ctx, userEmail); err != nil {
				s.Logger.Ctx(ctx).Error("handleUserRegistration error", zap.Error(err))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			} else if exists {
				web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, "ACCOUNT_EXISTS"))
				return
			}
		}

		blocked, blockedErr := registration.GoogleAccountBlocksRegistration(ctx, s.Config.MagicLinkRequired, s.AuthDataSvc, userEmail)
		if blockedErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error", zap.Error(blockedErr))
			web.Failure(w, http.StatusInternalServerError, blockedErr)
			return
		}
		if blocked {
			web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, "ACCOUNT_EXISTS"))
			return
		}

		newUser, verifyID, err := s.UserDataSvc.CreateUserRegistered(ctx, userName, userEmail, userPassword, activeUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error", zap.Error(err),
				zap.String("user_email", web.SanitizeForLogs(userEmail)),
				zap.String("active_user_id", activeUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		// the account stays unused until its owner proves they receive its email
		if s.Config.MagicLinkRequired {
			if activeUserID != "" {
				s.Cookie.ClearUserCookies(w)
			}
			s.sendRegistrationLink(ctx, newUser.ID, userName, newUser.Email)
			web.Success(w, http.StatusOK, newUser, nil)
			return
		}

		// the account can't be used until its owner opens the link emailed to it, so nobody is logged in
		if s.Config.RequireVerifiedEmail && activeUserID != "" {
			// registering from a guest session turns that guest into this account, and its sessions would still work
			if sessionsErr := s.AuthDataSvc.DeleteUserSessionsExcept(ctx, newUser.ID, ""); sessionsErr != nil {
				s.Logger.Ctx(ctx).Error("handleUserRegistration error ending guest sessions", zap.Error(sessionsErr),
					zap.String("user_id", newUser.ID))
				web.Failure(w, http.StatusInternalServerError, sessionsErr)
				return
			}
			s.DisconnectUser(newUser.ID)
		}

		emailErr := s.Email.SendWelcome(userName, newUser.Email, verifyID)
		if emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error sending welcome email", zap.Error(emailErr),
				zap.String("user_email", web.SanitizeForLogs(userEmail)),
				zap.String("active_user_id", activeUserID))
		}

		if activeUserID != "" {
			s.Cookie.ClearUserCookies(w)
		}

		if s.Config.RequireVerifiedEmail {
			web.Success(w, http.StatusOK, newUser, nil)
			return
		}

		sessionID, err := s.AuthDataSvc.CreateSession(ctx, newUser.ID, true)
		if errors.Is(err, thunderdome.ErrSSORequired) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrSSORequired.Error()))
			return
		} else if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error", zap.Error(err),
				zap.String("session_user_id", newUser.ID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		cookieErr := s.Cookie.CreateSessionCookie(w, sessionID)
		if cookieErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error", zap.Error(cookieErr),
				zap.String("session_user_id", newUser.ID),
				zap.String("session_id", sessionID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, newUser, nil)
	}
}

type forgotPasswordRequestBody struct {
	Email string `json:"email" validate:"required,email"`
} //	@name	http.forgotPasswordRequestBody

// handleForgotPassword attempts to send a password reset Email
//
//	@Summary		Forgot Password
//	@Description	Sends a forgot password reset Email to user
//	@Tags			auth
//	@Produce		json
//	@Param			user	body	forgotPasswordRequestBody	false	"forgot password object"
//	@Success		200		object	http.standardJsonResponse{}
//	@Router			/auth/forgot-password [post]
func (s *Service) handleForgotPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = forgotPasswordRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		userEmail := thunderdome.SanitizeEmail(u.Email)

		resetID, userName, resetErr := s.AuthDataSvc.UserResetRequest(ctx, userEmail)
		if resetErr == nil {
			emailErr := s.Email.SendForgotPassword(userName, userEmail, resetID)
			if emailErr != nil {
				s.Logger.Ctx(ctx).Error("handleForgotPassword error sending forgot password email", zap.Error(emailErr),
					zap.String("user_email", web.SanitizeForLogs(userEmail)))
			}
		} else {
			s.Logger.Ctx(ctx).Error("handleForgotPassword error", zap.Error(resetErr),
				zap.String("user_email", web.SanitizeForLogs(userEmail)))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type resetPasswordRequestBody struct {
	ResetID   string `json:"resetId" validate:"required"`
	Password1 string `json:"password1" validate:"required,min=6,max=72"`
	Password2 string `json:"password2" validate:"required,min=6,max=72,eqfield=Password1"`
} //	@name	http.resetPasswordRequestBody

// handleResetPassword attempts to reset a user's password
//
//	@Summary		Reset Password
//	@Description	Resets the user's password
//	@Tags			auth
//	@Produce		json
//	@Param			reset	body	resetPasswordRequestBody	false	"reset password object"
//	@Success		200		object	http.standardJsonResponse{}
//	@Success		400		object	http.standardJsonResponse{}
//	@Success		500		object	http.standardJsonResponse{}
//	@Router			/auth/reset-password [patch]
func (s *Service) handleResetPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = resetPasswordRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		userName, userEmail, resetErr := s.AuthDataSvc.UserResetPassword(ctx, u.ResetID, u.Password1)
		if resetErr != nil {
			s.Logger.Ctx(ctx).Error("handleResetPassword error", zap.Error(resetErr),
				zap.String("reset_id", u.ResetID))
			web.Failure(w, http.StatusInternalServerError, resetErr)
			return
		}

		emailErr := s.Email.SendPasswordReset(userName, userEmail)

		if emailErr != nil {
			// only log, don't fail the request if email fails to send after password reset
			s.Logger.Ctx(ctx).Error("handleResetPassword error sending password reset email", zap.Error(emailErr),
				zap.String("reset_id", u.ResetID))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type UpdatePasswordRequestBody struct {
	Password1 string `json:"password1" validate:"required,min=6,max=72"`
	Password2 string `json:"password2" validate:"required,min=6,max=72,eqfield=Password1"`
} //	@name	http.updatePasswordRequestBody

// binding marks currentPassword required in Swagger only: the handler refuses a missing one as incorrect, with 403

type updateOwnPasswordRequestBody struct {
	// CurrentPassword proves the change is the account owner's, not only someone holding their session
	CurrentPassword string `json:"currentPassword" binding:"required" validate:"max=256"`
	Password1       string `json:"password1" validate:"required,min=6,max=72"`
	Password2       string `json:"password2" validate:"required,min=6,max=72,eqfield=Password1"`
} //	@name	http.updateOwnPasswordRequestBody

// handleUpdatePassword changes the user's password once they give the current one
//
//	@Summary		Update Password
//	@Description	Changes the user's password. currentPassword is required, and password2 must match password1.
//	@Description	400: the new password is missing, too short or long, or doesn't match.
//	@Description	403 INVALID_CURRENT_PASSWORD: currentPassword is wrong or missing.
//	@Description	403 PASSWORD_NOT_SET: the account has no password yet, Forgot Password sets one.
//	@Description	429 RATE_LIMITED: more than 5 attempts by the user in 15 minutes.
//	@Tags			auth
//	@Produce		json
//	@Param			passwords	body	updateOwnPasswordRequestBody	true	"update password object"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		429			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/auth/update-password [patch]
func (s *Service) handleUpdatePassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = updateOwnPasswordRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		if s.passwordChangeLimiter != nil && !s.passwordChangeLimiter.Allow(sessionUserID, time.Now()) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		userName, userEmail, updateErr := s.AuthDataSvc.UserUpdatePassword(ctx, sessionUserID, u.CurrentPassword, u.Password1)
		if errors.Is(updateErr, thunderdome.ErrPasswordIncorrect) || errors.Is(updateErr, thunderdome.ErrPasswordNotSet) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, updateErr.Error()))
			return
		} else if updateErr != nil {
			s.Logger.Ctx(ctx).Error("handleUpdatePassword error", zap.Error(updateErr),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, updateErr)
			return
		}

		// a right password isn't a guess, so it doesn't count against the limit
		if s.passwordChangeLimiter != nil {
			s.passwordChangeLimiter.Reset(sessionUserID)
		}

		emailErr := s.Email.SendPasswordUpdate(userName, userEmail)
		if emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleUpdatePassword error sending password update email", zap.Error(emailErr),
				zap.String("session_user_id", sessionUserID))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type verificationRequestBody struct {
	VerifyID string `json:"verifyId" validate:"required"`
} //	@name	http.verificationRequestBody

// handleAccountVerification attempts to verify a users account
//
//	@Summary		Verify User
//	@Description	Updates the users verified Email status
//	@Tags			auth
//	@Produce		json
//	@Param			verify	body	verificationRequestBody	false	"verify object"
//	@Success		200		object	http.standardJsonResponse{}
//	@Success		500		object	http.standardJsonResponse{}
//	@Router			/auth/verify [patch]
func (s *Service) handleAccountVerification() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = verificationRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		verifyErr := s.AuthDataSvc.VerifyUserAccount(ctx, u.VerifyID)
		if verifyErr != nil {
			s.Logger.Ctx(ctx).Error("handleAccountVerification error", zap.Error(verifyErr),
				zap.String("verify_id", u.VerifyID))
			web.Failure(w, http.StatusInternalServerError, verifyErr)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleMFASetupGenerate generates the MFA secret and QR code for setup
//
//	@Summary		MFA Setup Generate secret and QR code
//	@Description	Generates MFA secret and QR Code
//	@Tags			auth
//	@Success		200
//	@Router			/auth/mfa/setup/generate [post]
func (s *Service) handleMFASetupGenerate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		u, err := s.UserDataSvc.GetUserByID(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMFASetupGenerate error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		secret, png64, err := s.AuthDataSvc.MFASetupGenerate(u.Email)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMFASetupGenerate error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		type result struct {
			Secret string `json:"secret"`
			QRCode string `json:"qrCode"`
		}

		web.Success(w, http.StatusOK, result{Secret: secret, QRCode: png64}, nil)
	}
}

type mfaSetupValidateRequestBody struct {
	Secret   string `json:"secret" validate:"required"`
	Password string `json:"password" validate:"max=256"`
	Passcode string `json:"passcode" validate:"required"`
} //	@name	http.mfaSetupValidateRequestBody

// handleMFASetupValidate validates the passcode for MFA secret during setup
//
//	@Summary		Validate MFA Setup passcode
//	@Description	Validates the passcode for the MFA secret and turns 2FA on, after confirming the current password so a stolen
//	@Description	session or API key alone can't lock the owner out with an authenticator of its own
//	@Param			verify	body	mfaSetupValidateRequestBody	false	"verify object"
//	@Tags			auth
//	@Success		200
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		429	object	http.standardJsonResponse{}
//	@Router			/auth/mfa/setup/validate [post]
func (s *Service) handleMFASetupValidate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var v = mfaSetupValidateRequestBody{}
		jsonErr := json.Unmarshal(body, &v)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(v)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		// the secret is held by the browser, so only turning it on needs confirming. A session alone could otherwise
		// enroll an authenticator of its own and lock the owner out.
		if !s.confirmUser(w, r, sessionUserID, v.Password, "") {
			return
		}

		type result struct {
			Result string `json:"result"`
		}
		res := result{Result: "SUCCESS"}

		err := s.AuthDataSvc.MFASetupValidate(ctx, sessionUserID, v.Secret, v.Passcode)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleMFASetupValidate error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			res.Result = err.Error()
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

// handleGetTeamInviteByID gets a team user invite details
//
//	@Summary		Get Team Invite
//	@Description	Get a team user invite details
//	@Tags			auth
//	@Produce		json
//	@Param			inviteId	path	string	true	"the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.TeamUserInvite}
//	@Router			/auth/invite/team/{inviteId} [get]
func (s *Service) handleGetTeamInviteByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		inviteID := r.PathValue("inviteId")
		ivdErr := validate.Var(inviteID, "required,uuid")
		if ivdErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, ivdErr.Error()))
			return
		}

		invite, err := s.TeamDataSvc.TeamUserGetInviteByID(ctx, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetTeamInviteByID error", zap.Error(err), zap.String("invite_id", inviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, invite, nil)
	}
}

// handleGetOrganizationInviteByID gets a organization user invite details
//
//	@Summary		Get Organization Invite
//	@Description	Get a organization user invite details
//	@Tags			auth
//	@Produce		json
//	@Param			inviteId	path	string	true	"the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.OrganizationUserInvite}
//	@Router			/auth/invite/organization/{inviteId} [get]
func (s *Service) handleGetOrganizationInviteByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		inviteID := r.PathValue("inviteId")
		ivdErr := validate.Var(inviteID, "required,uuid")
		if ivdErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, ivdErr.Error()))
			return
		}

		invite, err := s.OrganizationDataSvc.OrganizationUserGetInviteByID(ctx, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetOrganizationInviteByID error", zap.Error(err), zap.String("invite_id", inviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, invite, nil)
	}
}

// handleGetDepartmentInviteByID gets a department user invite details
//
//	@Summary		Get Department Invite
//	@Description	Get a department user invite details
//	@Tags			auth
//	@Produce		json
//	@Param			inviteId	path	string	true	"the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.DepartmentUserInvite}
//	@Router			/auth/invite/department/{inviteId} [get]
func (s *Service) handleGetDepartmentInviteByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		inviteID := r.PathValue("inviteId")
		ivdErr := validate.Var(inviteID, "required,uuid")
		if ivdErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, ivdErr.Error()))
			return
		}

		invite, err := s.OrganizationDataSvc.DepartmentUserGetInviteByID(ctx, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetDepartmentInviteByID error", zap.Error(err), zap.String("invite_id", inviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, invite, nil)
	}
}
