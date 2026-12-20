package authapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// orgSSOConfirmCookie holds the secret that ties an emailed SSO confirmation to the browser that signed in
const orgSSOConfirmCookie = "thunderdome_sso_confirm"

// maxUserNameLength is the longest name an account can have
const maxUserNameLength = 64

type orgSSODiscoverRequestBody struct {
	Email string `json:"email" validate:"required,email,max=320"`
} //	@name	http.orgSSODiscoverRequestBody

type orgSSODiscoverResponse struct {
	// SSO is whether the email's domain signs in through an organization's SSO
	SSO bool `json:"sso"`
	// Required is whether the organization requires it, so no other way of signing in works
	Required bool `json:"required"`
	// LoginURL is where to send the browser to sign in, under the app's path prefix
	LoginURL string `json:"loginUrl"`
} //	@name	http.orgSSODiscoverResponse

type orgSSOConfirmRequestBody struct {
	Token string `json:"token" validate:"required,max=128"`
} //	@name	http.orgSSOConfirmRequestBody

type orgSSOConfirmResponse struct {
	// Purpose is login when it signed someone in, link when it linked the signed in account
	Purpose    string            `json:"purpose"`
	User       *thunderdome.User `json:"user,omitempty"`
	Subscribed bool              `json:"subscribed"`
} //	@name	http.orgSSOConfirmResponse

// orgSSOPublicAllowed counts a public organization SSO request by client address
func (s *Service) orgSSOPublicAllowed(r *http.Request) bool {
	return s.orgSSOPublicLimiter == nil || s.orgSSOPublicLimiter.Allow(ratelimit.ClientAddr(r, s.Config.TrustedProxies), time.Now())
}

// orgSSORedirect is the fixed page each kind of sign in returns to, with an outcome code the page explains. Nothing
// the request carries decides where it goes.
func (s *Service) orgSSORedirect(w http.ResponseWriter, r *http.Request, purpose string, orgID string, outcome string) {
	target := s.Config.PathPrefix + "/login?ssoError=" + outcome
	switch purpose {
	case thunderdome.OrgSSOPurposeTest:
		target = s.Config.PathPrefix + "/organization/" + orgID + "/settings?ssoTest=" + outcome
	case thunderdome.OrgSSOPurposeLink:
		target = s.Config.PathPrefix + "/profile?tab=connections&ssoLink=" + outcome
	}
	if (purpose == thunderdome.OrgSSOPurposeLogin || purpose == thunderdome.OrgSSOPurposeLinkLogin) && outcome == "confirm" {
		target = s.Config.PathPrefix + "/login?sso=confirm"
	}

	http.Redirect(w, r, target, http.StatusFound)
}

// orgSSOUserName is the name to give an account the identity provider asserted, falling back to the start of its
// email when the name is missing, too long or carries a link
func orgSSOUserName(a thunderdome.OrgSSOAssertion) string {
	name := strings.Join(strings.Fields(a.Name), " ")
	if name == "" || utf8.RuneCountInString(name) > maxUserNameLength || web.ContainsLink(name) {
		name = a.Email
		if at := strings.Index(name, "@"); at > 0 {
			name = name[:at]
		}
	}
	if utf8.RuneCountInString(name) > maxUserNameLength {
		name = string([]rune(name)[:maxUserNameLength])
	}
	if name == "" {
		name = "SSO User"
	}

	return name
}

// setLoginCookies gives the browser the new session, and the user details the UI reads
func (s *Service) setLoginCookies(ctx context.Context, w http.ResponseWriter, user *thunderdome.User, sessionID string) (bool, error) {
	if err := s.Cookie.CreateSessionCookie(w, sessionID); err != nil {
		return false, err
	}
	subscribed := s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, user.ID) == nil

	return subscribed, s.Cookie.CreateUserUICookie(w, thunderdome.UserUICookie{
		ID:                   user.ID,
		Name:                 user.Name,
		Email:                user.Email,
		Rank:                 user.Type,
		Locale:               user.Locale,
		Verified:             user.Verified,
		NotificationsEnabled: user.NotificationsEnabled,
		Subscribed:           subscribed,
	})
}

// orgSSORejected records why an SSO sign in was refused, for the organization's admins and the server log. The
// browser is only told a generic outcome.
func (s *Service) orgSSORejected(ctx context.Context, orgID string, userID string, reason string, err error) {
	s.Logger.Ctx(ctx).Warn("org sso sign in rejected", zap.String("organization_id", orgID),
		zap.String("reason", reason), zap.Error(err))
	if orgID != "" {
		if auditErr := s.OrgSSODataSvc.Audit(ctx, orgID, userID, thunderdome.OrgSSOEventLoginRejected,
			map[string]string{"reason": reason}); auditErr != nil {
			s.Logger.Ctx(ctx).Error("org sso audit error", zap.Error(auditErr), zap.String("organization_id", orgID))
		}
	}
}

// rejectionReason is the short reason an SSO sign in was refused, recorded without anything the person sent
func rejectionReason(err error) string {
	for _, known := range []error{
		thunderdome.ErrOrgSSOAccountExists, thunderdome.ErrOrgSSOIdentityTaken, thunderdome.ErrOrgSSOEmailMismatch,
		thunderdome.ErrOrgSSODomainNotAllowed, thunderdome.ErrOrgSSOFlowInvalid, thunderdome.ErrOrgSSOUnavailable,
		thunderdome.ErrSSORequired, thunderdome.ErrOrgSSOEmailUnconfirmed, thunderdome.ErrOrgSSOAccountEmailUnconfirmed,
		thunderdome.ErrUserNotFound,
	} {
		if errors.Is(err, known) {
			return strings.ToLower(known.Error())
		}
	}
	if err != nil && err.Error() == "USER_DISABLED" {
		return "user_disabled"
	}

	return "error"
}

// rejectionOutcome is what the browser is told of a refused sign in: that the account exists and must be linked, as
// its owner can act on that, or that it failed
func rejectionOutcome(err error) string {
	if errors.Is(err, thunderdome.ErrOrgSSOAccountExists) {
		return "account_exists"
	}

	return "failed"
}

// handleOrgSSODiscover finds the SSO an email address signs in with
//
//	@Summary		Discover Organization SSO
//	@Description	Reports whether the email's domain signs in through an organization's single sign-on, and whether
//	@Description	the organization requires it. Limited to 30 requests a minute for each client address.
//	@Tags			auth
//	@Produce		json
//	@Param			email	body	orgSSODiscoverRequestBody	true	"the email"
//	@Success		200		object	http.standardJsonResponse{data=orgSSODiscoverResponse}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		429		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/auth/sso/discover [post]
func (s *Service) handleOrgSSODiscover() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.orgSSOPublicAllowed(r) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		var body orgSSODiscoverRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.Email = strings.TrimSpace(body.Email)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		route, err := s.OrgSSODataSvc.RouteEmail(ctx, body.Email)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleOrgSSODiscover error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		res := orgSSODiscoverResponse{}
		if route != nil && s.orgSSOSubscribed(ctx, route.OrganizationID) {
			res = orgSSODiscoverResponse{
				SSO:      true,
				Required: route.Required,
				LoginURL: s.Config.PathPrefix + "/oauth/org/" + route.OrganizationID + "/login",
			}
		}

		web.Success(w, http.StatusOK, res, nil)
	}
}

// handleOrgSSOLogin sends the browser to sign in at the organization's identity provider
func (s *Service) handleOrgSSOLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		if !s.orgSSOPublicAllowed(r) {
			http.Error(w, "Too many requests, try again in a minute.", http.StatusTooManyRequests)
			return
		}
		if err := validate.Var(orgID, "required,uuid"); err != nil {
			s.orgSSORedirect(w, r, thunderdome.OrgSSOPurposeLogin, "", "failed")
			return
		}

		cfg, err := s.OrgSSODataSvc.GetProviderConfig(ctx, orgID)
		if err == nil && (!cfg.Enabled || !s.orgSSOSubscribed(ctx, orgID)) {
			err = thunderdome.ErrOrgSSOUnavailable
		}
		var authorizeURL string
		if err == nil {
			authorizeURL, err = s.startOrgSSOFlow(w, r, cfg, thunderdome.OrgSSOPurposeLogin, "")
		}
		if err != nil {
			s.Logger.Ctx(ctx).Warn("handleOrgSSOLogin error", zap.Error(err), zap.String("organization_id", orgID))
			s.orgSSORedirect(w, r, thunderdome.OrgSSOPurposeLogin, orgID, "failed")
			return
		}

		http.Redirect(w, r, authorizeURL, http.StatusSeeOther)
	}
}

// handleOrgSSOCallback finishes a sign in at an organization's identity provider. The state must be the one this
// browser started, used once, of this organization, with the configuration it started with. The ID token must
// carry the nonce it was sent with. Then it signs in, links or records a test, by what was started.
func (s *Service) handleOrgSSOCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		if !s.orgSSOPublicAllowed(r) {
			http.Error(w, "Too many requests, try again in a minute.", http.StatusTooManyRequests)
			return
		}
		query := r.URL.Query()
		state := query.Get("state")

		if err := validate.Var(orgID, "required,uuid"); err != nil || state == "" {
			s.orgSSORedirect(w, r, thunderdome.OrgSSOPurposeLogin, "", "failed")
			return
		}
		if err := s.Cookie.ValidateAuthStateCookie(w, r, state); err != nil {
			s.orgSSORejected(ctx, "", "", "state", err)
			s.orgSSORedirect(w, r, thunderdome.OrgSSOPurposeLogin, "", "failed")
			return
		}
		flow, err := s.OrgSSODataSvc.ConsumeFlow(ctx, state)
		if err != nil || flow.OrganizationID != orgID {
			s.orgSSORejected(ctx, "", "", "flow", err)
			s.orgSSORedirect(w, r, thunderdome.OrgSSOPurposeLogin, "", "failed")
			return
		}

		fail := func(reason string, err error) {
			if flow.Purpose == thunderdome.OrgSSOPurposeTest {
				s.Logger.Ctx(ctx).Warn("org sso test failed", zap.String("organization_id", orgID),
					zap.String("reason", reason), zap.Error(err))
				_ = s.OrgSSODataSvc.Audit(ctx, orgID, flow.UserID, thunderdome.OrgSSOEventTestFailed,
					map[string]string{"reason": reason})
			} else {
				s.orgSSORejected(ctx, orgID, flow.UserID, reason, err)
			}
			s.orgSSORedirect(w, r, flow.Purpose, orgID, rejectionOutcome(err))
		}

		if idpErr := query.Get("error"); idpErr != "" {
			fail("identity_provider", errors.New("the identity provider returned an error"))
			return
		}
		cfg, err := s.OrgSSODataSvc.GetProviderConfig(ctx, orgID)
		if err != nil {
			fail("config", err)
			return
		}
		if cfg.Version != flow.ConfigVersion {
			fail("config_changed", thunderdome.ErrOrgSSOFlowInvalid)
			return
		}
		if flow.Purpose != thunderdome.OrgSSOPurposeTest && (!cfg.Enabled || !s.orgSSOSubscribed(ctx, orgID)) {
			fail("unavailable", thunderdome.ErrOrgSSOUnavailable)
			return
		}

		provider, err := s.OrgSSOProviders.Get(ctx, cfg)
		if err != nil {
			fail("discovery", err)
			return
		}
		assertion, err := provider.Exchange(ctx, query.Get("code"), flow.CodeVerifier, flow.Nonce)
		if err != nil {
			fail("token", err)
			return
		}
		if assertion.Issuer != cfg.IssuerURL {
			fail("issuer", thunderdome.ErrOrgSSOFlowInvalid)
			return
		}
		assertion.Name = orgSSOUserName(*assertion)

		switch flow.Purpose {
		case thunderdome.OrgSSOPurposeTest:
			if !s.orgSSOTesterIsAdmin(ctx, orgID, flow.UserID) {
				fail("not_admin", thunderdome.ErrOrgSSOFlowInvalid)
				return
			}
			if err := s.OrgSSODataSvc.RecordTest(ctx, orgID, flow.UserID, flow.ConfigVersion); err != nil {
				fail("record", err)
				return
			}
			s.orgSSOEnded(orgID, nil)
			s.orgSSORedirect(w, r, flow.Purpose, orgID, "passed")
		case thunderdome.OrgSSOPurposeLink:
			err := s.OrgSSODataSvc.Link(ctx, orgID, flow.ConfigVersion, flow.UserID, *assertion, assertion.EmailVerified, "")
			if orgSSONeedsConfirmation(err) {
				s.sendOrgSSOConfirmation(w, r, flow, *assertion, errors.Is(err, thunderdome.ErrOrgSSOAccountEmailUnconfirmed))
				return
			} else if err != nil {
				fail(rejectionReason(err), err)
				return
			}
			s.orgSSORedirect(w, r, flow.Purpose, orgID, "linked")
		default:
			user, sessionID, err := s.orgSSOLogin(ctx, flow.Purpose, orgID, flow.ConfigVersion, flow.UserID, *assertion,
				assertion.EmailVerified, false, "")
			if orgSSONeedsConfirmation(err) {
				s.sendOrgSSOConfirmation(w, r, flow, *assertion, errors.Is(err, thunderdome.ErrOrgSSOAccountEmailUnconfirmed))
				return
			} else if err != nil {
				fail(rejectionReason(err), err)
				return
			}
			if _, err := s.setLoginCookies(ctx, w, user, sessionID); err != nil {
				fail("cookie", err)
				return
			}
			http.Redirect(w, r, s.Config.PathPrefix+"/", http.StatusFound)
		}
	}
}

// orgSSONeedsConfirmation reports whether an SSO sign in or link waits on an emailed link being opened
func orgSSONeedsConfirmation(err error) bool {
	return errors.Is(err, thunderdome.ErrOrgSSOEmailUnconfirmed) ||
		errors.Is(err, thunderdome.ErrOrgSSOAccountEmailUnconfirmed)
}

// orgSSOLogin signs in the asserted identity. Started with a link pass, the identity is first linked to the
// account whose password was right, which then signs in through it. mailbox is the address whose emailed link was
// opened, empty when none was.
func (s *Service) orgSSOLogin(ctx context.Context, purpose string, orgID string, version int, userID string, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailboxConfirmed bool, mailbox string) (*thunderdome.User, string, error) {
	if purpose == thunderdome.OrgSSOPurposeLinkLogin {
		if err := s.OrgSSODataSvc.Link(ctx, orgID, version, userID, a, emailConfirmed, mailbox); err != nil {
			return nil, "", err
		}
		// the identity is now the account's own, of this issuer, so signing in neither makes nor moves one
		emailConfirmed, mailboxConfirmed = true, true
	}
	user, sessionID, _, err := s.OrgSSODataSvc.Login(ctx, orgID, version, a, emailConfirmed, mailboxConfirmed)
	if err != nil {
		return nil, "", err
	}
	if purpose == thunderdome.OrgSSOPurposeLinkLogin && user.ID != userID {
		return nil, "", thunderdome.ErrOrgSSOIdentityTaken
	}

	return user, sessionID, nil
}

// orgSSOTesterIsAdmin reports whether who started a test login still administers the organization
func (s *Service) orgSSOTesterIsAdmin(ctx context.Context, orgID string, userID string) bool {
	if userID == "" {
		return false
	}
	if user, err := s.UserDataSvc.GetUserByID(ctx, userID); err == nil && user.Type == thunderdome.AdminUserType {
		return true
	}
	role, err := s.OrganizationDataSvc.OrganizationUserRole(ctx, userID, orgID)

	return err == nil && role == thunderdome.AdminUserType
}

// sendOrgSSOConfirmation emails a link to the asserted address, for a sign in whose email the identity provider
// didn't verify. With accountMailbox it goes to the address of the account being linked instead, which an identity
// of another email is only linked to once its owner opens it. The link only works in this browser, which gets a
// cookie with the secret it needs. Without email the sign in is refused, never let through unconfirmed.
func (s *Service) sendOrgSSOConfirmation(w http.ResponseWriter, r *http.Request, flow *thunderdome.OrgSSOFlow, a thunderdome.OrgSSOAssertion, accountMailbox bool) {
	ctx := r.Context()
	if !s.Config.SMTPEnabled {
		s.orgSSORejected(ctx, flow.OrganizationID, flow.UserID, "email_unverified", thunderdome.ErrOrgSSOEmailUnconfirmed)
		s.orgSSORedirect(w, r, flow.Purpose, flow.OrganizationID, "failed")
		return
	}

	name, mailbox := a.Name, a.Email
	if accountMailbox {
		account, err := s.UserDataSvc.GetUserByID(ctx, flow.UserID)
		if err != nil || account.Email == "" {
			s.orgSSORejected(ctx, flow.OrganizationID, flow.UserID, "confirmation", err)
			s.orgSSORedirect(w, r, flow.Purpose, flow.OrganizationID, "failed")
			return
		}
		name, mailbox = account.Name, account.Email
	}

	token, browserSecret := rand.Text()+rand.Text(), rand.Text()+rand.Text()
	sent, err := s.OrgSSODataSvc.CreatePending(ctx, token, browserSecret, thunderdome.OrgSSOPending{
		OrganizationID: flow.OrganizationID,
		Purpose:        flow.Purpose,
		UserID:         flow.UserID,
		ConfigVersion:  flow.ConfigVersion,
		Assertion:      a,
		Mailbox:        mailbox,
	})
	if err != nil {
		s.orgSSORejected(ctx, flow.OrganizationID, flow.UserID, "confirmation", err)
		s.orgSSORedirect(w, r, flow.Purpose, flow.OrganizationID, "failed")
		return
	}

	// a link sent in the last few minutes is still the one to open, from the browser that got it
	if sent {
		if err := s.Cookie.CreateCookie(w, orgSSOConfirmCookie, browserSecret,
			int(thunderdome.OrgSSOConfirmationTTL.Seconds())); err != nil {
			s.orgSSORejected(ctx, flow.OrganizationID, flow.UserID, "cookie", err)
			s.orgSSORedirect(w, r, flow.Purpose, flow.OrganizationID, "failed")
			return
		}
		orgName := ""
		if org, err := s.OrganizationDataSvc.OrganizationGetByID(ctx, flow.OrganizationID); err == nil {
			orgName = org.Name
		}
		if accountMailbox {
			err = s.Email.SendOrgSSOLinkConfirmation(name, mailbox, orgName, a.Email, token)
		} else {
			err = s.Email.SendOrgSSOConfirmation(name, mailbox, orgName, token)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("org sso confirmation email error", zap.Error(err),
				zap.String("organization_id", flow.OrganizationID))
		}
		_ = s.OrgSSODataSvc.Audit(ctx, flow.OrganizationID, flow.UserID, thunderdome.OrgSSOEventConfirmationSent, nil)
	}

	s.orgSSORedirect(w, r, flow.Purpose, flow.OrganizationID, "confirm")
}

// handleOrgSSOConfirm finishes an SSO sign in once its owner opens the link emailed to them
//
//	@Summary		Confirm Organization SSO Email
//	@Description	Finishes an organization SSO sign in or account link whose email the identity provider didn't
//	@Description	verify, with the token from the emailed link. It only works in the browser that signed in, and once.
//	@Description	Limited to 30 requests a minute for each client address.
//	@Tags			auth
//	@Produce		json
//	@Param			confirmation	body	orgSSOConfirmRequestBody	true	"the emailed token"
//	@Success		200				object	http.standardJsonResponse{data=orgSSOConfirmResponse}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Failure		429				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Router			/auth/sso/confirm [post]
func (s *Service) handleOrgSSOConfirm() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.orgSSOPublicAllowed(r) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		var body orgSSOConfirmRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		browserSecret, _ := s.Cookie.GetCookie(w, r, orgSSOConfirmCookie)
		pending, err := s.OrgSSODataSvc.ConsumePending(ctx, body.Token, browserSecret)
		if err != nil {
			if !errors.Is(err, thunderdome.ErrOrgSSOConfirmationInvalid) {
				s.Logger.Ctx(ctx).Error("handleOrgSSOConfirm error", zap.Error(err))
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOConfirmationInvalid.Error()))
			return
		}
		s.Cookie.DeleteCookie(w, orgSSOConfirmCookie)

		refuse := func(err error) {
			s.orgSSORejected(ctx, pending.OrganizationID, pending.UserID, rejectionReason(err), err)
			if errors.Is(err, thunderdome.ErrOrgSSOAccountExists) {
				web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrOrgSSOAccountExists.Error()))
				return
			}
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "SSO_LOGIN_FAILED"))
		}
		if !s.orgSSOSubscribed(ctx, pending.OrganizationID) {
			refuse(thunderdome.ErrOrgSSOUnavailable)
			return
		}

		// the opened link proves the mailbox it was sent to, which is the asserted address unless it went to the
		// account being linked
		assertedProved := pending.Mailbox != "" && strings.EqualFold(pending.Mailbox, strings.TrimSpace(pending.Assertion.Email))

		if pending.Purpose == thunderdome.OrgSSOPurposeLink {
			if err := s.OrgSSODataSvc.Link(ctx, pending.OrganizationID, pending.ConfigVersion, pending.UserID,
				pending.Assertion, false, pending.Mailbox); err != nil {
				refuse(err)
				return
			}
			web.Success(w, http.StatusOK, orgSSOConfirmResponse{Purpose: thunderdome.OrgSSOPurposeLink}, nil)
			return
		}

		user, sessionID, err := s.orgSSOLogin(ctx, pending.Purpose, pending.OrganizationID, pending.ConfigVersion,
			pending.UserID, pending.Assertion, assertedProved, assertedProved, pending.Mailbox)
		if err != nil {
			refuse(err)
			return
		}
		subscribed, err := s.setLoginCookies(ctx, w, user, sessionID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleOrgSSOConfirm cookie error", zap.Error(err), zap.String("user_id", user.ID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, "INVALID_COOKIE"))
			return
		}

		web.Success(w, http.StatusOK, orgSSOConfirmResponse{
			Purpose: thunderdome.OrgSSOPurposeLogin, User: user, Subscribed: subscribed,
		}, nil)
	}
}

// handleGetUserOrgSSO gets the organizations whose SSO the user may link their account to
//
//	@Summary		Get User Organization SSO
//	@Description	Gets the organizations with SSO on that verified the domain of the user's email, and those the
//	@Description	user's account is linked to
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrgSSOLinkOption}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/users/{userId}/sso [get]
func (s *Service) handleGetUserOrgSSO() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")

		options, err := s.OrgSSODataSvc.LinkOptions(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetUserOrgSSO error", zap.Error(err), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, options, nil)
	}
}

// handleOrgSSOLinkStart starts linking the signed in account to an organization's SSO
//
//	@Summary		Link Organization SSO
//	@Description	Starts a sign in through the organization's identity provider that adds its identity to the signed
//	@Description	in user's own account. The identity's email must be the account's, in one of the organization's
//	@Description	verified domains. Only the account's owner can, from a signed in session.
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=orgSSOStartResponse}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		429		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/users/{userId}/sso/{orgId}/link [post]
func (s *Service) handleOrgSSOLinkStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userID := r.PathValue("userId")
		orgID := r.PathValue("orgId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Var(orgID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		// linking adds a way into the account, which nobody but its owner may do, admins included
		if userID != sessionUserID {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "INVALID_USER"))
			return
		}
		if !s.orgSSOAdminAllowed(w, r) {
			return
		}

		cfg, err := s.OrgSSODataSvc.GetProviderConfig(ctx, orgID)
		if err == nil && (!cfg.Enabled || !s.orgSSOSubscribed(ctx, orgID)) {
			err = thunderdome.ErrOrgSSOUnavailable
		}
		if err != nil {
			s.orgSSOFailure(w, r, err, "handleOrgSSOLinkStart error", zap.String("organization_id", orgID))
			return
		}

		authorizeURL, err := s.startOrgSSOFlow(w, r, cfg, thunderdome.OrgSSOPurposeLink, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Warn("handleOrgSSOLinkStart error", zap.Error(err), zap.String("organization_id", orgID))
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrOrgSSOUnavailable.Error()))
			return
		}

		web.Success(w, http.StatusOK, orgSSOStartResponse{AuthorizeURL: authorizeURL}, nil)
	}
}
