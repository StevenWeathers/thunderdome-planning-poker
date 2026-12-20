package authapi

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// orgSSOLinkPassCookie holds the link pass of an account whose password was right but that its organization's SSO
// is required for. It only starts linking to that SSO.
const orgSSOLinkPassCookie = "thunderdome_sso_link_pass"

// link pass outcomes the login page acts on, linking with or without first asking for the two-factor passcode
const (
	ssoLinkRequired    = "SSO_LINK_REQUIRED"
	ssoLinkMFARequired = "SSO_LINK_MFA_REQUIRED"
)

type orgSSOLinkPassMFARequestBody struct {
	Passcode string `json:"passcode" validate:"required,max=16"`
} //	@name	http.orgSSOLinkPassMFARequestBody

// offerOrgSSOLinkPass answers a password sign in that was right but refused because the organization of the
// account's email domain requires its SSO. Instead of a session, the browser gets a short lived, single use pass
// that only starts linking the account to that SSO, after its two-factor passcode when it has one. Anything else
// gets the plain refusal.
func (s *Service) offerOrgSSOLinkPass(w http.ResponseWriter, r *http.Request, required *thunderdome.SSORequiredError) {
	ctx := r.Context()
	refuse := func() {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrSSORequired.Error()))
	}
	if !s.Config.OrgSSOEnabled || s.OrgSSODataSvc == nil {
		refuse()
		return
	}

	route, err := s.OrgSSODataSvc.RouteEmail(ctx, required.Email)
	if err != nil {
		s.Logger.Ctx(ctx).Error("offerOrgSSOLinkPass route error", zap.Error(err), zap.String("user_id", required.UserID))
		refuse()
		return
	}
	if route == nil || !route.Required || !s.orgSSOSubscribed(ctx, route.OrganizationID) {
		refuse()
		return
	}

	token := rand.Text() + rand.Text()
	issued, err := s.OrgSSODataSvc.CreateLinkPass(ctx, token, required.UserID, route.OrganizationID, required.MFARequired)
	if err != nil {
		s.Logger.Ctx(ctx).Error("offerOrgSSOLinkPass error", zap.Error(err), zap.String("user_id", required.UserID),
			zap.String("organization_id", route.OrganizationID))
		refuse()
		return
	}
	// an account already linked signs in through the SSO
	if !issued {
		refuse()
		return
	}
	if err := s.Cookie.CreateCookie(w, orgSSOLinkPassCookie, token,
		int(thunderdome.OrgSSOFlowTTL.Seconds())); err != nil {
		s.Logger.Ctx(ctx).Error("offerOrgSSOLinkPass cookie error", zap.Error(err), zap.String("user_id", required.UserID))
		refuse()
		return
	}

	code := ssoLinkRequired
	if required.MFARequired {
		code = ssoLinkMFARequired
	}
	web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, code))
}

// handleOrgSSOLinkPassMFA takes the two-factor passcode of the account holding a link pass
//
//	@Summary		Organization SSO Link Pass Passcode
//	@Description	Checks the two-factor passcode of an account whose password sign in was refused because its
//	@Description	organization requires SSO, so its link pass can start linking. The pass is in a cookie set by the
//	@Description	refused sign in. Passcode attempts count towards the account's two-factor lockout. Limited to 30
//	@Description	requests a minute for each client address.
//	@Tags			auth
//	@Produce		json
//	@Param			passcode	body	orgSSOLinkPassMFARequestBody	true	"the two-factor passcode"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		401			object	http.standardJsonResponse{}
//	@Failure		429			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/auth/sso/link-pass/mfa [post]
func (s *Service) handleOrgSSOLinkPassMFA() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.orgSSOPublicAllowed(r) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		var body orgSSOLinkPassMFARequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		token, _ := s.Cookie.GetCookie(w, r, orgSSOLinkPassCookie)
		if token == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOLinkPassInvalid.Error()))
			return
		}
		pass, err := s.OrgSSODataSvc.GetLinkPass(ctx, token)
		if err != nil || !pass.MFAPending {
			if err != nil && !errors.Is(err, thunderdome.ErrOrgSSOLinkPassInvalid) {
				s.Logger.Ctx(ctx).Error("handleOrgSSOLinkPassMFA error", zap.Error(err))
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOLinkPassInvalid.Error()))
			return
		}

		err = s.AuthDataSvc.CheckMFAPasscode(ctx, pass.UserID, body.Passcode)
		if errors.Is(err, thunderdome.ErrMFAAttemptsExceeded) {
			s.Logger.Ctx(ctx).Warn("handleOrgSSOLinkPassMFA too many attempts", zap.String("user_id", pass.UserID))
			var lockout *thunderdome.MFALockoutError
			if errors.As(err, &lockout) {
				if emailErr := s.Email.SendMFALockout(lockout.UserName, lockout.Email, lockout.Minutes,
					!s.Config.MagicLinkRequired, s.Config.MagicLinkEnabled); emailErr != nil {
					s.Logger.Ctx(ctx).Error("handleOrgSSOLinkPassMFA error sending lockout email", zap.Error(emailErr),
						zap.String("user_id", pass.UserID))
				}
			}
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err != nil {
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_AUTHENTICATOR_TOKEN"))
			return
		}

		if err := s.OrgSSODataSvc.ClearLinkPassMFA(ctx, token); err != nil {
			if !errors.Is(err, thunderdome.ErrOrgSSOLinkPassInvalid) {
				s.Logger.Ctx(ctx).Error("handleOrgSSOLinkPassMFA error", zap.Error(err))
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOLinkPassInvalid.Error()))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrgSSOLinkPassStart uses the link pass to start linking its account to the organization's SSO
//
//	@Summary		Start Organization SSO Link Pass
//	@Description	Uses the link pass of an account whose password sign in was refused because its organization
//	@Description	requires SSO, once its two-factor passcode was given when it has one. It starts a sign in at the
//	@Description	organization's identity provider that links the identity to that account, whose email it must
//	@Description	have, then signs in through it. The pass works once. Limited to 30 requests a minute for each
//	@Description	client address.
//	@Tags			auth
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=orgSSOStartResponse}
//	@Failure		400	object	http.standardJsonResponse{}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		429	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Router			/auth/sso/link-pass/start [post]
func (s *Service) handleOrgSSOLinkPassStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.orgSSOPublicAllowed(r) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		token, _ := s.Cookie.GetCookie(w, r, orgSSOLinkPassCookie)
		if token == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOLinkPassInvalid.Error()))
			return
		}
		pass, err := s.OrgSSODataSvc.ConsumeLinkPass(ctx, token)
		if err != nil {
			if !errors.Is(err, thunderdome.ErrOrgSSOLinkPassInvalid) {
				s.Logger.Ctx(ctx).Error("handleOrgSSOLinkPassStart error", zap.Error(err))
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOLinkPassInvalid.Error()))
			return
		}
		s.Cookie.DeleteCookie(w, orgSSOLinkPassCookie)

		cfg, err := s.OrgSSODataSvc.GetProviderConfig(ctx, pass.OrganizationID)
		if err == nil && (!cfg.Enabled || !s.orgSSOSubscribed(ctx, pass.OrganizationID)) {
			err = thunderdome.ErrOrgSSOUnavailable
		}
		var authorizeURL string
		if err == nil {
			authorizeURL, err = s.startOrgSSOFlow(w, r, cfg, thunderdome.OrgSSOPurposeLinkLogin, pass.UserID)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Warn("handleOrgSSOLinkPassStart error", zap.Error(err),
				zap.String("organization_id", pass.OrganizationID))
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrOrgSSOUnavailable.Error()))
			return
		}

		web.Success(w, http.StatusOK, orgSSOStartResponse{AuthorizeURL: authorizeURL}, nil)
	}
}
