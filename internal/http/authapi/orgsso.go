package authapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

type orgSSOConfigRequestBody struct {
	IssuerURL string `json:"issuerUrl" validate:"required,max=2048"`
	ClientID  string `json:"clientId" validate:"required,max=512"`
	// ClientSecret is required to create a configuration, empty keeps the stored one. It is never returned.
	ClientSecret string `json:"clientSecret" validate:"max=2048"`
} //	@name	http.orgSSOConfigRequestBody

type orgSSOStatusRequestBody struct {
	Enabled  bool `json:"enabled"`
	Enforced bool `json:"enforced"`
	// BreakGlassUserID is the organization admin who may still sign in another way, required to require SSO. They must
	// keep a password with two-factor authentication.
	BreakGlassUserID string `json:"breakGlassUserId" validate:"omitempty,uuid"`
	// RevokeAPIKeys, when turning SSO off, also deletes the API keys made in sessions that came through it, which are
	// otherwise kept
	RevokeAPIKeys bool `json:"revokeApiKeys"`
} //	@name	http.orgSSOStatusRequestBody

type orgSSODomainRequestBody struct {
	Domain string `json:"domain" validate:"required,max=253"`
} //	@name	http.orgSSODomainRequestBody

type orgSSOResponse struct {
	// Config is null until the organization sets up SSO
	Config  *thunderdome.OrgSSOConfig   `json:"config"`
	Domains []*thunderdome.OrgSSODomain `json:"domains"`
	// RedirectURI is the exact address to register with the identity provider
	RedirectURI string `json:"redirectUri"`
	// EmailConfirmation is whether a sign in with an email the identity provider didn't verify can be confirmed by
	// email, which needs the server to send email. Without it those sign ins are refused.
	EmailConfirmation bool `json:"emailConfirmation"`
	// UnlinkedAccounts is how many accounts with an email in the organization's verified domains haven't linked to its
	// SSO yet. Requiring SSO leaves them to link with their password through a link pass when they next sign in.
	UnlinkedAccounts int `json:"unlinkedAccounts"`
} //	@name	http.orgSSOResponse

type orgSSOStartResponse struct {
	// AuthorizeURL is where the browser goes to sign in at the identity provider
	AuthorizeURL string `json:"authorizeUrl"`
} //	@name	http.orgSSOStartResponse

// orgSSOFailure responds with what an organization SSO error means for the client, and logs any other error
func (s *Service) orgSSOFailure(w http.ResponseWriter, r *http.Request, err error, logMessage string, fields ...zap.Field) {
	switch {
	case errors.Is(err, thunderdome.ErrOrgSSONotFound), errors.Is(err, thunderdome.ErrOrgSSODomainNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, errorCode(err)))
	case errors.Is(err, thunderdome.ErrOrgSSODomainClaimed), errors.Is(err, thunderdome.ErrOrgSSODomainExists),
		errors.Is(err, thunderdome.ErrOrgSSODisableFirst):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, errorCode(err)))
	case errors.Is(err, thunderdome.ErrOrgSSOIssuerInvalid), errors.Is(err, thunderdome.ErrOrgSSOSecretRequired), errors.Is(err, thunderdome.ErrOrgSSONotTested),
		errors.Is(err, thunderdome.ErrOrgSSONotEnabled), errors.Is(err, thunderdome.ErrOrgSSOBreakGlassInvalid),
		errors.Is(err, thunderdome.ErrOrgSSODomainInvalid), errors.Is(err, thunderdome.ErrOrgSSODomainPublic),
		errors.Is(err, thunderdome.ErrOrgSSODomainLimit), errors.Is(err, thunderdome.ErrOrgSSODomainNotVerified):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, errorCode(err)))
	case errors.Is(err, thunderdome.ErrOrgSSOUnavailable):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrOrgSSOUnavailable.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(logMessage, append(fields, zap.Error(err))...)
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// errorCode is the sentinel code an error wraps, the details after it are only for the log
func errorCode(err error) string {
	for _, sentinel := range []error{
		thunderdome.ErrOrgSSONotFound, thunderdome.ErrOrgSSODomainNotFound, thunderdome.ErrOrgSSODomainClaimed,
		thunderdome.ErrOrgSSODomainExists, thunderdome.ErrOrgSSODisableFirst, thunderdome.ErrOrgSSOIssuerInvalid,
		thunderdome.ErrOrgSSOSecretRequired, thunderdome.ErrOrgSSONotTested,
		thunderdome.ErrOrgSSONotEnabled, thunderdome.ErrOrgSSOBreakGlassInvalid, thunderdome.ErrOrgSSODomainInvalid,
		thunderdome.ErrOrgSSODomainPublic, thunderdome.ErrOrgSSODomainLimit, thunderdome.ErrOrgSSODomainNotVerified,
	} {
		if errors.Is(err, sentinel) {
			return sentinel.Error()
		}
	}

	return err.Error()
}

// orgSSOAdminAllowed counts a request that makes the server call an identity provider or DNS, by user
func (s *Service) orgSSOAdminAllowed(w http.ResponseWriter, r *http.Request) bool {
	userID := r.Context().Value(web.ContextKeyUserID).(string)
	if s.orgSSOAdminLimiter != nil && !s.orgSSOAdminLimiter.Allow(userID, time.Now()) {
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
		return false
	}

	return true
}

// orgSSOSubscribed reports whether the organization may use SSO, which needs a subscription where they are on
func (s *Service) orgSSOSubscribed(ctx context.Context, orgID string) bool {
	if !s.Config.SubscriptionsEnabled {
		return true
	}
	subscribed, err := s.OrganizationDataSvc.OrganizationIsSubscribed(ctx, orgID)

	return err == nil && subscribed
}

// orgSSOEnded closes the connections of users whose sessions ended, and drops the organization's cached provider
func (s *Service) orgSSOEnded(orgID string, userIDs []string) {
	if orgID != "" && s.OrgSSOProviders != nil {
		s.OrgSSOProviders.Forget(orgID)
	}
	for _, userID := range userIDs {
		s.DisconnectUser(userID)
	}
}

// startOrgSSOFlow begins a sign in at the organization's identity provider, keeping its state, nonce and PKCE
// verifier server side, and binding it to this browser with a short lived cookie. It returns where to send the
// browser.
func (s *Service) startOrgSSOFlow(w http.ResponseWriter, r *http.Request, cfg *thunderdome.OrgSSOProviderConfig, purpose string, userID string) (string, error) {
	ctx := r.Context()
	provider, err := s.OrgSSOProviders.Get(ctx, cfg)
	if err != nil {
		return "", err
	}

	state, nonce, verifier := rand.Text()+rand.Text(), rand.Text()+rand.Text(), oauth2.GenerateVerifier()
	if err := s.OrgSSODataSvc.CreateFlow(ctx, state, thunderdome.OrgSSOFlow{
		OrganizationID: cfg.OrganizationID,
		Purpose:        purpose,
		UserID:         userID,
		ConfigVersion:  cfg.Version,
		Nonce:          nonce,
		CodeVerifier:   verifier,
	}); err != nil {
		return "", err
	}
	if err := s.Cookie.CreateAuthStateCookie(w, state); err != nil {
		return "", err
	}

	return provider.AuthCodeURL(state, nonce, verifier), nil
}

// handleGetOrgSSO gets the organization's SSO configuration and domains
//
//	@Summary		Get Organization SSO
//	@Description	Gets the organization's single sign-on configuration, without its client secret, and its domains
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=orgSSOResponse}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso [get]
func (s *Service) handleGetOrgSSO() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")

		res := orgSSOResponse{
			Domains:           make([]*thunderdome.OrgSSODomain, 0),
			RedirectURI:       orgsso.CallbackURL(s.baseURL(), orgID),
			EmailConfirmation: s.Config.SMTPEnabled,
		}
		cfg, err := s.OrgSSODataSvc.GetConfig(ctx, orgID)
		if err != nil && !errors.Is(err, thunderdome.ErrOrgSSONotFound) {
			s.orgSSOFailure(w, r, err, "handleGetOrgSSO error", zap.String("organization_id", orgID))
			return
		}
		res.Config = cfg
		if cfg != nil {
			if res.Domains, err = s.OrgSSODataSvc.ListDomains(ctx, orgID); err != nil {
				s.orgSSOFailure(w, r, err, "handleGetOrgSSO error", zap.String("organization_id", orgID))
				return
			}
			if res.UnlinkedAccounts, err = s.OrgSSODataSvc.CountUnlinked(ctx, orgID); err != nil {
				s.orgSSOFailure(w, r, err, "handleGetOrgSSO error", zap.String("organization_id", orgID))
				return
			}
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

// handleSaveOrgSSO creates or changes the organization's SSO configuration
//
//	@Summary		Save Organization SSO
//	@Description	Creates the organization's OpenID Connect configuration, checking the issuer answers discovery, or
//	@Description	changes it. The issuer and client can only change while SSO is off, and a new issuer must answer
//	@Description	discovery and needs a new clientSecret. Members' identities of the previous issuer move to the new
//	@Description	one when they next sign in and open a link emailed to them. clientSecret is required to create,
//	@Description	empty keeps the stored one, and is never returned. Any change but a new secret needs a new test
//	@Description	login before SSO can be turned on.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string					true	"the organization ID"
//	@Param			config	body	orgSSOConfigRequestBody	true	"the identity provider"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrgSSOConfig}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		429		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso [put]
func (s *Service) handleSaveOrgSSO() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)

		var body orgSSOConfigRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.IssuerURL = strings.TrimSpace(body.IssuerURL)
		body.ClientID = strings.TrimSpace(body.ClientID)
		body.ClientSecret = strings.TrimSpace(body.ClientSecret)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		issuer, err := orgsso.NormalizeIssuerURL(body.IssuerURL)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleSaveOrgSSO error")
			return
		}

		existing, err := s.OrgSSODataSvc.GetConfig(ctx, orgID)
		if err != nil && !errors.Is(err, thunderdome.ErrOrgSSONotFound) {
			s.orgSSOFailure(w, r, err, "handleSaveOrgSSO error", zap.String("organization_id", orgID))
			return
		}
		// a new issuer must answer discovery
		if existing == nil || existing.IssuerURL != issuer {
			if !s.orgSSOAdminAllowed(w, r) {
				return
			}
			if err := s.OrgSSOProviders.Discover(ctx, issuer); err != nil {
				s.Logger.Ctx(ctx).Warn("handleSaveOrgSSO discovery error", zap.Error(err),
					zap.String("organization_id", orgID), zap.String("session_user_id", userID))
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOIssuerInvalid.Error()))
				return
			}
		}

		cfg, err := s.OrgSSODataSvc.SaveConfig(ctx, orgID, userID, issuer, body.ClientID, body.ClientSecret)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleSaveOrgSSO error", zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			return
		}
		s.orgSSOEnded(orgID, nil)

		web.Success(w, http.StatusOK, cfg, nil)
	}
}

// handleDeleteOrgSSO removes the organization's SSO
//
//	@Summary		Delete Organization SSO
//	@Description	Removes the organization's SSO configuration, releases its domains, and ends the sessions and API
//	@Description	keys that came through it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso [delete]
func (s *Service) handleDeleteOrgSSO() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)

		revoked, err := s.OrgSSODataSvc.DeleteConfig(ctx, orgID, userID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleDeleteOrgSSO error", zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			return
		}
		s.orgSSOEnded(orgID, revoked)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrgSSOStatus turns the organization's SSO on or off, and whether it is required
//
//	@Summary		Set Organization SSO Status
//	@Description	Turns the organization's SSO on, which needs a passed test login with its current configuration,
//	@Description	or off, which ends the sessions that came through it, and with revokeApiKeys the API keys made in
//	@Description	them, which are otherwise kept. Requiring SSO stops members in
//	@Description	its verified domains, and those linked to it, signing in any other way, and needs a break-glass
//	@Description	organization admin with a password and two-factor authentication, who keeps signing in as before.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string					true	"the organization ID"
//	@Param			status	body	orgSSOStatusRequestBody	true	"the status"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrgSSOConfig}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso/status [patch]
func (s *Service) handleOrgSSOStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)

		var body orgSSOStatusRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.BreakGlassUserID = strings.TrimSpace(body.BreakGlassUserID)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		revoked, err := s.OrgSSODataSvc.SetStatus(ctx, orgID, userID, body.Enabled, body.Enforced, body.BreakGlassUserID,
			body.RevokeAPIKeys)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSOStatus error", zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			return
		}
		s.orgSSOEnded(orgID, revoked)

		cfg, err := s.OrgSSODataSvc.GetConfig(ctx, orgID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSOStatus error", zap.String("organization_id", orgID))
			return
		}

		web.Success(w, http.StatusOK, cfg, nil)
	}
}

// handleOrgSSOTest starts a test login through the organization's identity provider
//
//	@Summary		Test Organization SSO
//	@Description	Starts a sign in through the organization's identity provider that only checks its configuration,
//	@Description	signing no one in. Passing it lets SSO be turned on.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=orgSSOStartResponse}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		429		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso/test [post]
func (s *Service) handleOrgSSOTest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)

		if !s.orgSSOAdminAllowed(w, r) {
			return
		}
		cfg, err := s.OrgSSODataSvc.GetProviderConfig(ctx, orgID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSOTest error", zap.String("organization_id", orgID))
			return
		}

		authorizeURL, err := s.startOrgSSOFlow(w, r, cfg, thunderdome.OrgSSOPurposeTest, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Warn("handleOrgSSOTest error", zap.Error(err), zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			_ = s.OrgSSODataSvc.Audit(ctx, orgID, userID, thunderdome.OrgSSOEventTestFailed,
				map[string]string{"reason": "discovery"})
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOIssuerInvalid.Error()))
			return
		}

		web.Success(w, http.StatusOK, orgSSOStartResponse{AuthorizeURL: authorizeURL}, nil)
	}
}

// handleOrgSSODomainAdd adds a domain for the organization to claim
//
//	@Summary		Add Organization SSO Domain
//	@Description	Adds an email domain for the organization's SSO, with the DNS TXT record that proves control of it.
//	@Description	It routes and provisions nothing until verified. Domains of public mail services can't be added.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string					true	"the organization ID"
//	@Param			domain	body	orgSSODomainRequestBody	true	"the domain"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrgSSODomain}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso/domains [post]
func (s *Service) handleOrgSSODomainAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)

		var body orgSSODomainRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.Domain = strings.TrimSpace(body.Domain)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		domain, err := thunderdome.NormalizeOrgSSODomain(body.Domain)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainAdd error")
			return
		}
		// domains are released with the configuration, so they need one
		if _, err := s.OrgSSODataSvc.GetConfig(ctx, orgID); err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainAdd error", zap.String("organization_id", orgID))
			return
		}

		created, err := s.OrgSSODataSvc.AddDomain(ctx, orgID, userID, domain)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainAdd error", zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			return
		}

		web.Success(w, http.StatusOK, created, nil)
	}
}

// handleOrgSSODomainVerify checks a domain's DNS for its verification record
//
//	@Summary		Verify Organization SSO Domain
//	@Description	Looks up the domain's TXT record, and when it holds the domain's token, verifies the domain for the
//	@Description	organization. A domain another organization verified can't be.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			domainId	path	string	true	"the domain ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.OrgSSODomain}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Failure		429			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso/domains/{domainId}/verify [post]
func (s *Service) handleOrgSSODomainVerify() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)
		domainID := r.PathValue("domainId")
		if err := validate.Var(domainID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if !s.orgSSOAdminAllowed(w, r) {
			return
		}
		domain, token, err := s.OrgSSODataSvc.GetDomain(ctx, orgID, domainID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainVerify error", zap.String("organization_id", orgID))
			return
		}

		found, err := orgsso.DomainHasRecord(ctx, s.OrgSSOResolver, domain.Domain, token)
		if err != nil {
			s.Logger.Ctx(ctx).Warn("handleOrgSSODomainVerify lookup error", zap.Error(err),
				zap.String("organization_id", orgID), zap.String("domain", domain.Domain))
		}
		if !found {
			_ = s.OrgSSODataSvc.Audit(ctx, orgID, userID, thunderdome.OrgSSOEventDomainVerifyFailed,
				map[string]string{"domain": domain.Domain})
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSODomainNotVerified.Error()))
			return
		}

		revoked, err := s.OrgSSODataSvc.MarkDomainVerified(ctx, orgID, domainID, userID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainVerify error", zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			return
		}
		s.orgSSOEnded("", revoked)

		verified, _, err := s.OrgSSODataSvc.GetDomain(ctx, orgID, domainID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainVerify error", zap.String("organization_id", orgID))
			return
		}

		web.Success(w, http.StatusOK, verified, nil)
	}
}

// handleOrgSSODomainDelete removes one of the organization's domains
//
//	@Summary		Delete Organization SSO Domain
//	@Description	Removes the domain, releasing the organization's claim to it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			domainId	path	string	true	"the domain ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso/domains/{domainId} [delete]
func (s *Service) handleOrgSSODomainDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		userID := ctx.Value(web.ContextKeyUserID).(string)
		domainID := r.PathValue("domainId")
		if err := validate.Var(domainID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OrgSSODataSvc.DeleteDomain(ctx, orgID, domainID, userID); err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSODomainDelete error", zap.String("organization_id", orgID),
				zap.String("session_user_id", userID))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetOrgSSOAudit gets the organization's SSO events
//
//	@Summary		Get Organization SSO Audit Log
//	@Description	Gets what happened to the organization's SSO, newest first: configuration changes, domain claims,
//	@Description	SSO logins and refused ones
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrgSSOAuditEvent,meta=http.pagination}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/sso/audit [get]
func (s *Service) handleGetOrgSSOAudit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		limit, offset := web.LimitOffset(r)
		if limit > thunderdome.MaxOrgSSOAuditPage {
			limit = thunderdome.MaxOrgSSOAuditPage
		}

		events, count, err := s.OrgSSODataSvc.ListAudit(ctx, orgID, limit, offset)
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleGetOrgSSOAudit error", zap.String("organization_id", orgID))
			return
		}

		web.Success(w, http.StatusOK, events, &web.Pagination{Count: count, Limit: limit, Offset: offset})
	}
}
