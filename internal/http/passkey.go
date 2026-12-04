package http

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// passkeyUser is the WebAuthn view of a user. The handle is the user's id, an opaque value that holds nothing
// personal, which is how a discoverable login finds the user.
type passkeyUser struct {
	id          uuid.UUID
	name        string
	credentials []webauthn.Credential
}

func (u *passkeyUser) WebAuthnID() []byte                         { return u.id[:] }
func (u *passkeyUser) WebAuthnName() string                       { return u.name }
func (u *passkeyUser) WebAuthnDisplayName() string                { return u.name }
func (u *passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

// newPasskeyUser pairs a user with the credentials of their stored passkeys
func newPasskeyUser(userID string, name string, passkeys []*thunderdome.Passkey) (*passkeyUser, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	u := &passkeyUser{id: id, name: name, credentials: make([]webauthn.Credential, 0, len(passkeys))}
	for _, p := range passkeys {
		var c webauthn.Credential
		if err := json.Unmarshal(p.Credential, &c); err != nil {
			return nil, err
		}
		u.credentials = append(u.credentials, c)
	}

	return u, nil
}

type passkeyBeginResponse struct {
	ChallengeID string          `json:"challengeId"`
	Options     json.RawMessage `json:"options"`
}

// handlePasskeyLoginBegin starts a login with a passkey
//
//	@Summary		Begin Passkey Login
//	@Description	Creates the challenge a passkey signs to log in. No user is named, the passkey identifies them.
//	@Description	*Endpoint only available when passkeys are enabled
//	@Tags			auth
//	@Produce		json
//	@Success		200	object	standardJsonResponse{}
//	@Failure		500	object	standardJsonResponse{}
//	@Router			/auth/passkey/login/begin [post]
func (s *Service) handlePasskeyLoginBegin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if s.passkeyLoginLimiter != nil &&
			!s.passkeyLoginLimiter.allow(clientAddr(r, s.Config.TrustedProxies), time.Now()) {
			s.Failure(w, r, http.StatusTooManyRequests, Errorf(EINVALID, "RATE_LIMITED"))
			return
		}

		// a passkey proves the user is present and verified, so that is required
		options, session, err := s.WebAuthn.BeginDiscoverableLogin(
			webauthn.WithUserVerification(protocol.VerificationRequired),
		)
		var optionsJSON []byte
		if err == nil {
			optionsJSON, err = json.Marshal(options)
		}
		// the state goes to the browser signed rather than being stored, so starting a login writes nothing
		var token string
		if err == nil {
			token, err = s.sealPasskeyLogin(session)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyLoginBegin error", zap.Error(err))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, passkeyBeginResponse{ChallengeID: token, Options: optionsJSON}, nil)
	}
}

// PasskeyLoginSealer signs a value into a string that can't be altered and expires, and reads it back.
// *securecookie.SecureCookie is one.
type PasskeyLoginSealer interface {
	Encode(name string, value any) (string, error)
	Decode(name string, value string, dst any) error
}

// passkeyLoginSealName binds a sealed login to its purpose, so no other value signed with the same key passes for one
const passkeyLoginSealName = "passkey_login"

// sealPasskeyLogin signs the state of a passkey login into the token the browser sends back to finish it
func (s *Service) sealPasskeyLogin(session *webauthn.SessionData) (string, error) {
	if s.PasskeyLoginSealer == nil {
		return "", errors.New("passkey login sealer not set")
	}

	return s.PasskeyLoginSealer.Encode(passkeyLoginSealName, session)
}

// openPasskeyLogin reads back the state of a passkey login, refusing a token that was altered or has expired
func (s *Service) openPasskeyLogin(token string) (*webauthn.SessionData, error) {
	var session webauthn.SessionData
	if s.PasskeyLoginSealer == nil || s.PasskeyLoginSealer.Decode(passkeyLoginSealName, token, &session) != nil {
		return nil, thunderdome.ErrPasskeyInvalid
	}
	// whatever the token says, a login always needs a verified user
	session.UserVerification = protocol.VerificationRequired

	return &session, nil
}

// respondPasskeyRegistration stores the state of the user's registration and sends the options along with the
// token that names it
func (s *Service) respondPasskeyRegistration(w http.ResponseWriter, r *http.Request, userID string, options any, session *webauthn.SessionData) {
	ctx := r.Context()

	sessionData, err := json.Marshal(session)
	if err == nil {
		var optionsJSON []byte
		if optionsJSON, err = json.Marshal(options); err == nil {
			var token string
			if token, err = s.AuthDataSvc.CreatePasskeyChallenge(ctx, userID, sessionData); err == nil {
				s.Success(w, r, http.StatusOK, passkeyBeginResponse{ChallengeID: token, Options: optionsJSON}, nil)
				return
			}
		}
	}

	s.Logger.Ctx(ctx).Error("respondPasskeyRegistration error", zap.Error(err), zap.String("session_user_id", userID))
	s.Failure(w, r, http.StatusInternalServerError, err)
}

// takePasskeyRegistration returns the state of the user's registration, used up by being read
func (s *Service) takePasskeyRegistration(r *http.Request, token string, userID string) (*webauthn.SessionData, error) {
	data, err := s.AuthDataSvc.ConsumePasskeyChallenge(r.Context(), token, userID)
	if err != nil {
		return nil, err
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, thunderdome.ErrPasskeyInvalid
	}

	return &session, nil
}

type passkeyLoginFinishRequestBody struct {
	// ChallengeID is the signed token from the login's start, which holds its state
	ChallengeID string          `json:"challengeId" validate:"required,max=4096"`
	Credential  json.RawMessage `json:"credential" validate:"required"`
}

// handlePasskeyLoginFinish logs the user in with the passkey's signed challenge
//
//	@Summary		Finish Passkey Login
//	@Description	verifies the signed challenge and logs in the user the passkey belongs to
//	@Description	*Endpoint only available when passkeys are enabled
//	@Tags			auth
//	@Produce		json
//	@Param			credentials	body	passkeyLoginFinishRequestBody	true	"passkey assertion object"
//	@Success		200			object	standardJsonResponse{data=loginResponse}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		401			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Router			/auth/passkey/login/finish [post]
func (s *Service) handlePasskeyLoginFinish() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var body passkeyLoginFinishRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		session, err := s.openPasskeyLogin(body.ChallengeID)
		if err == nil {
			var parsed *protocol.ParsedCredentialAssertionData
			if parsed, err = protocol.ParseCredentialRequestResponseBytes(body.Credential); err == nil {
				err = s.finishPasskeyLogin(w, r, *session, parsed)
			}
		}
		if errors.Is(err, thunderdome.ErrPasskeyInvalid) {
			s.Failure(w, r, http.StatusUnauthorized, Errorf(EINVALID, thunderdome.ErrPasskeyInvalid.Error()))
			return
		} else if err != nil {
			// whatever is wrong with the response, the person only learns that the passkey wasn't accepted
			s.Logger.Ctx(ctx).Warn("handlePasskeyLoginFinish error", zap.Error(err))
			s.Failure(w, r, http.StatusUnauthorized, Errorf(EINVALID, thunderdome.ErrPasskeyInvalid.Error()))
		}
	}
}

// finishPasskeyLogin verifies the signed challenge and, when it checks out, responds with the logged in user
func (s *Service) finishPasskeyLogin(w http.ResponseWriter, r *http.Request, session webauthn.SessionData, parsed *protocol.ParsedCredentialAssertionData) error {
	ctx := r.Context()

	user, credential, err := s.WebAuthn.ValidatePasskeyLogin(
		func(rawID, userHandle []byte) (webauthn.User, error) {
			userID, idErr := uuid.FromBytes(userHandle)
			if idErr != nil {
				return nil, thunderdome.ErrPasskeyInvalid
			}
			passkeys, listErr := s.AuthDataSvc.GetUserPasskeys(ctx, userID.String())
			if listErr != nil {
				return nil, listErr
			}

			return newPasskeyUser(userID.String(), "", passkeys)
		},
		session, parsed,
	)
	if err != nil {
		return err
	}
	// a counter that went backwards means the passkey may have been copied
	if credential.Authenticator.CloneWarning {
		s.warnPasskeyClone(r, uuid.UUID(user.WebAuthnID()).String(), credential.ID)
		s.Logger.Ctx(ctx).Warn("passkey login refused, possible cloned authenticator",
			zap.String("user_id", uuid.UUID(user.WebAuthnID()).String()), zap.String("credential_id", base64.RawURLEncoding.EncodeToString(credential.ID)))
		return thunderdome.ErrPasskeyInvalid
	}

	// only now that a passkey signed it is the challenge recorded, once, so a replayed login fails and no one without
	// a passkey can make the server store anything
	if err := s.AuthDataSvc.UsePasskeyLoginChallenge(ctx, session.Challenge); err != nil {
		return err
	}

	updated, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	userID, err := uuid.FromBytes(user.WebAuthnID())
	if err != nil {
		return thunderdome.ErrPasskeyInvalid
	}

	authedUser, _, sessionID, err := s.AuthDataSvc.AuthUserPasskey(ctx, userID.String(), credential.ID, updated)
	if err != nil {
		return err
	}

	res := loginResponse{
		User:        authedUser,
		SessionId:   sessionID,
		MFARequired: false,
		Subscribed:  s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, authedUser.ID) == nil,
	}

	if cookieErr := s.Cookie.CreateSessionCookie(w, sessionID); cookieErr != nil {
		s.Logger.Ctx(ctx).Error("handlePasskeyLoginFinish error", zap.Error(cookieErr),
			zap.String("session_user_id", authedUser.ID))
		s.Failure(w, r, http.StatusInternalServerError, Errorf(EINVALID, "INVALID_COOKIE"))
		return nil
	}

	s.Success(w, r, http.StatusOK, res, nil)

	return nil
}

// handlePasskeyList gets the passkeys of the user
//
//	@Summary		Get Passkeys
//	@Description	Gets the passkeys the user can log in with
//	@Tags			auth
//	@Produce		json
//	@Success		200	object	standardJsonResponse{data=[]thunderdome.Passkey}
//	@Failure		500	object	standardJsonResponse{}
//	@Router			/auth/passkeys [get]
func (s *Service) handlePasskeyList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)

		passkeys, err := s.AuthDataSvc.GetUserPasskeys(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyList error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, passkeys, nil)
	}
}

type passkeyRegisterBeginRequestBody struct {
	Password string `json:"password" validate:"max=256"`
	// Passcode is the authenticator code, needed when the user has 2FA
	Passcode string `json:"passcode" validate:"max=16"`
}

// handlePasskeyRegisterBegin starts registering a passkey for the user
//
//	@Summary		Begin Passkey Registration
//	@Description	Checks the password, and the authenticator passcode with 2FA, then creates the options the authenticator uses to create a passkey for the user
//	@Param			request	body	passkeyRegisterBeginRequestBody	true	"password and passcode"
//	@Tags			auth
//	@Produce		json
//	@Success		200	object	standardJsonResponse{}
//	@Failure		400	object	standardJsonResponse{}
//	@Failure		500	object	standardJsonResponse{}
//	@Failure		403	object	standardJsonResponse{}
//	@Failure		429	object	standardJsonResponse{}
//	@Router			/auth/passkeys/register/begin [post]
func (s *Service) handlePasskeyRegisterBegin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)

		// users who only sign in with Google or another provider have no account passkeys could belong to
		hasAccount, err := s.AuthDataSvc.HasPasskeyAccount(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		if !hasAccount {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "PASSKEYS_NOT_AVAILABLE"))
			return
		}

		// a session alone isn't enough to add a way to log in, the user proves who they are again
		var body passkeyRegisterBeginRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if s.passkeyReauthLimiter != nil && !s.passkeyReauthLimiter.allow(sessionUserID, time.Now()) {
			s.Failure(w, r, http.StatusTooManyRequests, Errorf(EINVALID, "RATE_LIMITED"))
			return
		}
		err = s.AuthDataSvc.ReauthPasskeyRegistration(ctx, sessionUserID, body.Password, body.Passcode)
		var lockout *thunderdome.MFALockoutError
		switch {
		case errors.Is(err, thunderdome.ErrPasskeyReauth), errors.Is(err, thunderdome.ErrPasskeyNeedsPassword):
			s.Failure(w, r, http.StatusForbidden, Errorf(EINVALID, err.Error()))
			return
		case errors.Is(err, thunderdome.ErrMFAAttemptsExceeded):
			if errors.As(err, &lockout) {
				if emailErr := s.Email.SendMFALockout(lockout.UserName, lockout.Email, lockout.Minutes,
					!s.Config.MagicLinkRequired, s.Config.MagicLinkEnabled); emailErr != nil {
					s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error sending lockout email", zap.Error(emailErr),
						zap.String("session_user_id", sessionUserID))
				}
			}
			s.Failure(w, r, http.StatusTooManyRequests, Errorf(EINVALID, thunderdome.ErrMFAAttemptsExceeded.Error()))
			return
		case err != nil:
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		passkeys, err := s.AuthDataSvc.GetUserPasskeys(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		if len(passkeys) >= thunderdome.MaxUserPasskeys {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrPasskeyLimit.Error()))
			return
		}
		pu, err := newPasskeyUser(sessionUserID, user.Email, passkeys)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		pu.name = user.Email

		// existing passkeys are excluded so an authenticator isn't registered twice, and the passkey must be
		// discoverable and verify the user as it replaces the password
		exclusions := make([]protocol.CredentialDescriptor, 0, len(pu.credentials))
		for _, c := range pu.credentials {
			exclusions = append(exclusions, c.Descriptor())
		}
		options, session, err := s.WebAuthn.BeginRegistration(pu,
			webauthn.WithExclusions(exclusions),
			webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
			webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
				ResidentKey:      protocol.ResidentKeyRequirementRequired,
				UserVerification: protocol.VerificationRequired,
			}),
		)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterBegin error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.respondPasskeyRegistration(w, r, sessionUserID, options, session)
	}
}

type passkeyRegisterFinishRequestBody struct {
	ChallengeID string          `json:"challengeId" validate:"required,max=128"`
	Name        string          `json:"name" validate:"required,max=64"`
	Credential  json.RawMessage `json:"credential" validate:"required"`
}

// handlePasskeyRegisterFinish saves the passkey the authenticator created
//
//	@Summary		Finish Passkey Registration
//	@Description	verifies the authenticator's response and saves the passkey for the user
//	@Tags			auth
//	@Produce		json
//	@Param			passkey	body	passkeyRegisterFinishRequestBody	true	"passkey registration object"
//	@Success		201		object	standardJsonResponse{data=thunderdome.Passkey}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Router			/auth/passkeys/register/finish [post]
func (s *Service) handlePasskeyRegisterFinish() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)

		var body passkeyRegisterFinishRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		body.Name = strings.TrimSpace(body.Name)
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		session, err := s.takePasskeyRegistration(r, body.ChallengeID, sessionUserID)
		if err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrPasskeyInvalid.Error()))
			return
		}
		parsed, err := protocol.ParseCredentialCreationResponseBody(bytes.NewReader(body.Credential))
		if err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrPasskeyInvalid.Error()))
			return
		}

		pu, err := newPasskeyUser(sessionUserID, "", nil)
		if err != nil {
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		credential, err := s.WebAuthn.CreateCredential(pu, *session, parsed)
		if err != nil {
			s.Logger.Ctx(ctx).Warn("handlePasskeyRegisterFinish error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrPasskeyInvalid.Error()))
			return
		}
		stored, err := json.Marshal(credential)
		if err != nil {
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		passkey, err := s.AuthDataSvc.AddUserPasskey(ctx, sessionUserID, body.Name, credential.ID, stored)
		if errors.Is(err, thunderdome.ErrPasskeyLimit) || errors.Is(err, thunderdome.ErrPasskeyExists) {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		} else if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterFinish error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		// the account owner is told so they can react if it wasn't them, a failure only needs logging
		if owner, ownerErr := s.UserDataSvc.GetUserByID(ctx, sessionUserID); ownerErr != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterFinish error", zap.Error(ownerErr),
				zap.String("session_user_id", sessionUserID))
		} else if emailErr := s.Email.SendPasskeyAdded(owner.Name, owner.Email, passkey.Name, passkey.CreatedDate); emailErr != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyRegisterFinish error sending email", zap.Error(emailErr),
				zap.String("session_user_id", sessionUserID))
		}

		s.Success(w, r, http.StatusCreated, passkey, nil)
	}
}

// handlePasskeyDelete removes a passkey of the user
//
//	@Summary		Delete Passkey
//	@Description	Removes a passkey so it can no longer be used to log in
//	@Tags			auth
//	@Param			passkeyId	path	string	true	"the passkey ID"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Router			/auth/passkeys/{passkeyId} [delete]
func (s *Service) handlePasskeyDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		passkeyID := r.PathValue("passkeyId")
		if err := validate.Var(passkeyID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		err := s.AuthDataSvc.DeleteUserPasskey(ctx, sessionUserID, passkeyID)
		if err == nil {
			// sessions the passkey created are not told apart, so the others all end
			err = s.endOtherSessions(w, r, sessionUserID)
		}
		if errors.Is(err, thunderdome.ErrPasskeyNotFound) {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, err.Error()))
			return
		} else if err != nil {
			s.Logger.Ctx(ctx).Error("handlePasskeyDelete error", zap.Error(err),
				zap.String("session_user_id", sessionUserID), zap.String("passkey_id", passkeyID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		// sockets aren't tied to a session, so all of the user's close; the ones of this session reconnect
		s.disconnectUser(sessionUserID)
		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// warnPasskeyClone tells the owner of a passkey that a login with it was refused as it may have been copied
func (s *Service) warnPasskeyClone(r *http.Request, userID string, credentialID []byte) {
	ctx := r.Context()

	owner, err := s.UserDataSvc.GetUserByID(ctx, userID)
	if err == nil {
		var passkeys []*thunderdome.Passkey
		if passkeys, err = s.AuthDataSvc.GetUserPasskeys(ctx, userID); err == nil {
			for _, p := range passkeys {
				if bytes.Equal(p.CredentialID, credentialID) {
					err = s.Email.SendPasskeyCloneWarning(owner.Name, owner.Email, p.Name)
					break
				}
			}
		}
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("warnPasskeyClone error", zap.Error(err), zap.String("user_id", userID))
	}
}

// endOtherSessions ends the user's sessions other than the one making the request
func (s *Service) endOtherSessions(w http.ResponseWriter, r *http.Request, userID string) error {
	// without a session cookie, as with an API key, none is kept
	sessionID, _ := s.Cookie.ValidateSessionCookie(w, r)

	return s.AuthDataSvc.DeleteUserSessionsExcept(r.Context(), userID, sessionID)
}

// handleAdminPasskeyList gets the passkeys of any user
//
//	@Summary		Get User Passkeys
//	@Description	Gets the passkeys a user can log in with, for an admin to review
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.Passkey}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/passkeys [get]
func (s *Service) handleAdminPasskeyList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		passkeys, err := s.AuthDataSvc.GetUserPasskeys(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAdminPasskeyList error", zap.Error(err), zap.String("entity_user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, passkeys, nil)
	}
}

// handleAdminPasskeyDelete removes a passkey of any user and ends their sessions
//
//	@Summary		Delete User Passkey
//	@Description	Removes a user's passkey and ends all their sessions, for when one shouldn't be trusted
//	@Tags			admin
//	@Param			userId		path	string	true	"the user ID"
//	@Param			passkeyId	path	string	true	"the passkey ID"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/passkeys/{passkeyId} [delete]
func (s *Service) handleAdminPasskeyDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		userID := r.PathValue("userId")
		passkeyID := r.PathValue("passkeyId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if err := validate.Var(passkeyID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		err := s.AuthDataSvc.DeleteUserPasskey(ctx, userID, passkeyID)
		if errors.Is(err, thunderdome.ErrPasskeyNotFound) {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, err.Error()))
			return
		} else if err == nil {
			err = s.AuthDataSvc.DeleteUserSessionsExcept(ctx, userID, "")
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAdminPasskeyDelete error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.disconnectUser(userID)
		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
