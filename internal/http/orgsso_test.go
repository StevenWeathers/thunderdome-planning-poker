package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso/orgssotest"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const ssoOrgID = "55555555-5555-4555-8555-555555555555"

// ssoAccountEmail is the address of the account ssoUserStub returns
const ssoAccountEmail = "owner@old.example.org"

type ssoDataStub struct {
	OrgSSODataSvc
	flow     *thunderdome.OrgSSOFlow
	flowErr  error
	cfg      *thunderdome.OrgSSOProviderConfig
	loginErr error
	linkErr  error
	pending  *thunderdome.OrgSSOPending
	route    *thunderdome.OrgSSORoute

	logins   []bool
	mailbox  []bool
	links    []string
	linked   []string
	pass     *thunderdome.OrgSSOLinkPass
	passes   []thunderdome.OrgSSOLinkPass
	cleared  int
	tests    []int
	created  []thunderdome.OrgSSOPending
	audited  []string
	consumed []string
}

func (s *ssoDataStub) ConsumeFlow(context.Context, string) (*thunderdome.OrgSSOFlow, error) {
	return s.flow, s.flowErr
}

func (s *ssoDataStub) GetProviderConfig(context.Context, string) (*thunderdome.OrgSSOProviderConfig, error) {
	if s.cfg == nil {
		return nil, thunderdome.ErrOrgSSONotFound
	}
	return s.cfg, nil
}

func (s *ssoDataStub) Login(_ context.Context, _ string, _ int, a thunderdome.OrgSSOAssertion, confirmed bool, mailbox bool) (*thunderdome.User, string, bool, error) {
	s.logins = append(s.logins, confirmed)
	s.mailbox = append(s.mailbox, mailbox)
	if !confirmed && !a.EmailVerified {
		return nil, "", false, thunderdome.ErrOrgSSOEmailUnconfirmed
	}
	if s.loginErr != nil {
		return nil, "", false, s.loginErr
	}
	return &thunderdome.User{ID: ownerUserID, Email: a.Email}, "session-id", true, nil
}

func (s *ssoDataStub) Link(_ context.Context, _ string, _ int, userID string, _ thunderdome.OrgSSOAssertion, _ bool, mailbox string) error {
	s.links = append(s.links, userID)
	s.linked = append(s.linked, mailbox)
	return s.linkErr
}

func (s *ssoDataStub) RecordTest(_ context.Context, _ string, _ string, version int) error {
	s.tests = append(s.tests, version)
	return nil
}

func (s *ssoDataStub) Audit(_ context.Context, _ string, _ string, event string, _ map[string]string) error {
	s.audited = append(s.audited, event)
	return nil
}

func (s *ssoDataStub) CreatePending(_ context.Context, _ string, _ string, p thunderdome.OrgSSOPending) (bool, error) {
	s.created = append(s.created, p)
	return true, nil
}

func (s *ssoDataStub) ConsumePending(_ context.Context, token string, browser string) (*thunderdome.OrgSSOPending, error) {
	s.consumed = append(s.consumed, token+" "+browser)
	if s.pending == nil || browser != "browser-secret" {
		return nil, thunderdome.ErrOrgSSOConfirmationInvalid
	}
	return s.pending, nil
}

func (s *ssoDataStub) RouteEmail(context.Context, string) (*thunderdome.OrgSSORoute, error) {
	return s.route, nil
}

func (s *ssoDataStub) CreateFlow(_ context.Context, _ string, flow thunderdome.OrgSSOFlow) error {
	s.flow = &flow
	return nil
}

func (s *ssoDataStub) CreateLinkPass(_ context.Context, _ string, userID string, orgID string, mfa bool) (bool, error) {
	s.passes = append(s.passes, thunderdome.OrgSSOLinkPass{UserID: userID, OrganizationID: orgID, MFAPending: mfa})
	return s.pass == nil, nil
}

func (s *ssoDataStub) GetLinkPass(_ context.Context, token string) (*thunderdome.OrgSSOLinkPass, error) {
	if s.pass == nil || token != "pass-token" {
		return nil, thunderdome.ErrOrgSSOLinkPassInvalid
	}
	return s.pass, nil
}

func (s *ssoDataStub) ClearLinkPassMFA(context.Context, string) error {
	s.cleared++
	s.pass.MFAPending = false
	return nil
}

func (s *ssoDataStub) ConsumeLinkPass(_ context.Context, token string) (*thunderdome.OrgSSOLinkPass, error) {
	if s.pass == nil || s.pass.MFAPending || token != "pass-token" {
		return nil, thunderdome.ErrOrgSSOLinkPassInvalid
	}
	p := s.pass
	s.pass = nil
	return p, nil
}

type ssoCookieStub struct {
	CookieManager
	stateErr  error
	sessionID string
	cookies   map[string]string
	deleted   []string
}

func (s *ssoCookieStub) ValidateAuthStateCookie(http.ResponseWriter, *http.Request, string) error {
	return s.stateErr
}

func (s *ssoCookieStub) CreateAuthStateCookie(http.ResponseWriter, string) error { return nil }

func (s *ssoCookieStub) CreateSessionCookie(_ http.ResponseWriter, sessionID string) error {
	s.sessionID = sessionID
	return nil
}

func (s *ssoCookieStub) CreateUserUICookie(http.ResponseWriter, thunderdome.UserUICookie) error {
	return nil
}

func (s *ssoCookieStub) CreateCookie(_ http.ResponseWriter, name string, value string, _ int) error {
	if s.cookies == nil {
		s.cookies = make(map[string]string)
	}
	s.cookies[name] = value
	return nil
}

func (s *ssoCookieStub) GetCookie(_ http.ResponseWriter, _ *http.Request, name string) (string, error) {
	return s.cookies[name], nil
}

func (s *ssoCookieStub) DeleteCookie(_ http.ResponseWriter, name string) {
	s.deleted = append(s.deleted, name)
}

type ssoEmailStub struct {
	EmailService
	sent []string
	// identities are the identity emails named in mails sent to an account's own address
	identities []string
}

func (s *ssoEmailStub) SendOrgSSOLinkConfirmation(_ string, email string, _ string, identityEmail string, _ string) error {
	s.sent = append(s.sent, email)
	s.identities = append(s.identities, identityEmail)
	return nil
}

func (s *ssoEmailStub) SendOrgSSOConfirmation(_ string, email string, _ string, _ string) error {
	s.sent = append(s.sent, email)
	return nil
}

type ssoOrgStub struct {
	OrganizationDataSvc
	role       string
	subscribed bool
}

func (s ssoOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	return s.role, nil
}

func (s ssoOrgStub) OrganizationGetByID(context.Context, string) (*thunderdome.Organization, error) {
	return &thunderdome.Organization{Name: "Org"}, nil
}

func (s ssoOrgStub) OrganizationIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type ssoUserStub struct{ UserDataSvc }

func (ssoUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType, Email: ssoAccountEmail}, nil
}

func TestHandleOrgSSOCallback(t *testing.T) {
	validate = validator.New()
	idp := orgssotest.New(t)
	providers := &orgsso.Providers{
		Client: orgsso.NewClient(orgssotest.Loopback, idp.TLSConfig()), BaseURL: "https://thunderdome.test",
	}
	newCfg := func() *thunderdome.OrgSSOProviderConfig {
		return &thunderdome.OrgSSOProviderConfig{
			OrganizationID: ssoOrgID, IssuerURL: idp.URL(), ClientID: orgssotest.ClientID,
			ClientSecret: orgssotest.ClientSecret, Version: 1, Enabled: true,
		}
	}
	newFlow := func(purpose string, userID string) *thunderdome.OrgSSOFlow {
		return &thunderdome.OrgSSOFlow{
			OrganizationID: ssoOrgID, Purpose: purpose, UserID: userID, ConfigVersion: 1, Nonce: "nonce-1",
			CodeVerifier: "verifier",
		}
	}
	loginFailed := "/login?ssoError=failed"
	settings := "/organization/" + ssoOrgID + "/settings?ssoTest="

	tests := []struct {
		name         string
		flow         *thunderdome.OrgSSOFlow
		flowErr      error
		cfg          func(cfg *thunderdome.OrgSSOProviderConfig)
		stateErr     error
		query        string
		shape        func(idp *orgssotest.IdP)
		loginErr     error
		linkErr      error
		smtp         bool
		subscription bool
		orgRole      string
		wantLocation string
		wantLogins   int
		wantSession  bool
		wantPending  bool
		wantTests    int
		wantLinks    int
		// wantMailbox is the address a confirmation is mailed to, the asserted one when empty
		wantMailbox string
	}{
		{name: "signs in", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""), wantLocation: "/", wantLogins: 1,
			wantSession: true},
		{name: "state isn't this browser's", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			stateErr: errors.New("mismatch"), wantLocation: loginFailed},
		{name: "replayed state", flowErr: thunderdome.ErrOrgSSOFlowInvalid, wantLocation: loginFailed},
		{name: "state of another organization", flow: func() *thunderdome.OrgSSOFlow {
			f := newFlow(thunderdome.OrgSSOPurposeLogin, "")
			f.OrganizationID = "66666666-6666-4666-8666-666666666666"
			return f
		}(), wantLocation: loginFailed},
		{name: "identity provider error", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			query: "&error=access_denied", wantLocation: loginFailed},
		{name: "configuration changed since it started", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			cfg: func(cfg *thunderdome.OrgSSOProviderConfig) { cfg.Version = 2 }, wantLocation: loginFailed},
		{name: "SSO turned off since it started", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			cfg: func(cfg *thunderdome.OrgSSOProviderConfig) { cfg.Enabled = false }, wantLocation: loginFailed},
		{name: "subscription lapsed", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""), subscription: true,
			wantLocation: loginFailed},
		{name: "token for another nonce", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			shape: func(idp *orgssotest.IdP) { idp.Claims["nonce"] = "nonce-2" }, wantLocation: loginFailed},
		{name: "token for another client", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			shape: func(idp *orgssotest.IdP) { idp.Claims["aud"] = "other" }, wantLocation: loginFailed},
		{name: "token from another issuer", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			shape: func(idp *orgssotest.IdP) { idp.Claims["iss"] = "https://attacker.test" }, wantLocation: loginFailed},
		{name: "expired token", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			shape: func(idp *orgssotest.IdP) { idp.Claims["exp"] = 1 }, wantLocation: loginFailed},
		{name: "account exists is told so it can be linked", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			loginErr: thunderdome.ErrOrgSSOAccountExists, wantLocation: "/login?ssoError=account_exists", wantLogins: 1},
		{name: "another organization requires its SSO", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			loginErr: thunderdome.ErrSSORequired, wantLocation: loginFailed, wantLogins: 1},
		{name: "unverified email is refused without mail", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""),
			shape: func(idp *orgssotest.IdP) { idp.Claims["email_verified"] = false }, wantLocation: loginFailed,
			wantLogins: 1},
		{name: "unverified email is confirmed by mail", flow: newFlow(thunderdome.OrgSSOPurposeLogin, ""), smtp: true,
			shape: func(idp *orgssotest.IdP) { idp.Claims["email_verified"] = false }, wantLocation: "/login?sso=confirm",
			wantLogins: 1, wantPending: true},
		{name: "test by an admin", flow: newFlow(thunderdome.OrgSSOPurposeTest, ownerUserID), orgRole: "ADMIN",
			cfg: func(cfg *thunderdome.OrgSSOProviderConfig) { cfg.Enabled = false }, wantLocation: settings + "passed",
			wantTests: 1},
		{name: "test by someone no longer admin", flow: newFlow(thunderdome.OrgSSOPurposeTest, ownerUserID),
			orgRole: "MEMBER", wantLocation: settings + "failed"},
		{name: "link", flow: newFlow(thunderdome.OrgSSOPurposeLink, ownerUserID), wantLocation: "/profile?tab=connections&ssoLink=linked",
			wantLinks: 1},
		{name: "link pass links then signs in", flow: newFlow(thunderdome.OrgSSOPurposeLinkLogin, ownerUserID),
			wantLocation: "/", wantLinks: 1, wantLogins: 1, wantSession: true},
		{name: "link pass signing in someone else is refused", flow: newFlow(thunderdome.OrgSSOPurposeLinkLogin, otherUserID),
			wantLocation: loginFailed, wantLinks: 1, wantLogins: 1},
		{name: "link of another email is confirmed at the account's address",
			flow: newFlow(thunderdome.OrgSSOPurposeLink, ownerUserID), smtp: true,
			linkErr: thunderdome.ErrOrgSSOAccountEmailUnconfirmed, wantLocation: "/profile?tab=connections&ssoLink=confirm",
			wantLinks: 1, wantPending: true, wantMailbox: ssoAccountEmail},
		{name: "link pass of another email is confirmed at the account's address, with no session",
			flow: newFlow(thunderdome.OrgSSOPurposeLinkLogin, ownerUserID), smtp: true,
			linkErr: thunderdome.ErrOrgSSOAccountEmailUnconfirmed, wantLocation: "/login?sso=confirm",
			wantLinks: 1, wantPending: true, wantMailbox: ssoAccountEmail},
		{name: "link pass of another email is refused without mail",
			flow:    newFlow(thunderdome.OrgSSOPurposeLinkLogin, ownerUserID),
			linkErr: thunderdome.ErrOrgSSOAccountEmailUnconfirmed, wantLocation: loginFailed, wantLinks: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idp.Reset("nonce-1")
			if tt.shape != nil {
				idp.Set(tt.shape)
			}
			cfg := newCfg()
			if tt.cfg != nil {
				tt.cfg(cfg)
			}
			providers.Forget(ssoOrgID)
			data := &ssoDataStub{flow: tt.flow, flowErr: tt.flowErr, cfg: cfg, loginErr: tt.loginErr, linkErr: tt.linkErr}
			cookie := &ssoCookieStub{stateErr: tt.stateErr}
			email := &ssoEmailStub{}
			s := &Service{
				Config:              &Config{SMTPEnabled: tt.smtp, SubscriptionsEnabled: tt.subscription},
				Logger:              otelzap.New(zap.NewNop()),
				Cookie:              cookie,
				Email:               email,
				OrgSSODataSvc:       data,
				OrgSSOProviders:     providers,
				OrganizationDataSvc: ssoOrgStub{role: tt.orgRole},
				UserDataSvc:         ssoUserStub{},
				SubscriptionDataSvc: &magicLinkSubscriptionStub{},
			}
			r := httptest.NewRequest(http.MethodGet, "/oauth/org/"+ssoOrgID+"/callback?state=state-1&code="+
				orgssotest.Code+tt.query, nil)
			r.SetPathValue("orgId", ssoOrgID)
			w := httptest.NewRecorder()

			s.handleOrgSSOCallback()(w, r)

			assert.Equal(t, http.StatusFound, w.Code)
			assert.Equal(t, tt.wantLocation, w.Header().Get("Location"))
			assert.Len(t, data.logins, tt.wantLogins)
			assert.Equal(t, tt.wantSession, cookie.sessionID != "")
			assert.Equal(t, tt.wantPending, len(data.created) > 0)
			assert.Equal(t, tt.wantPending, len(email.sent) > 0)
			assert.Equal(t, tt.wantPending, cookie.cookies[orgSSOConfirmCookie] != "")
			assert.Len(t, data.tests, tt.wantTests)
			assert.Len(t, data.links, tt.wantLinks)
			for _, mailbox := range data.linked {
				assert.Empty(t, mailbox, "signing in at the identity provider proves no mailbox")
			}
			if tt.wantMailbox != "" {
				assert.Equal(t, []string{tt.wantMailbox}, email.sent, "the account's owner is asked, not the identity's")
				assert.Equal(t, tt.wantMailbox, data.created[0].Mailbox)
				assert.NotEqual(t, tt.wantMailbox, email.identities[0], "the mail names the identity's address")
			} else if tt.wantPending {
				assert.Equal(t, data.created[0].Assertion.Email, data.created[0].Mailbox)
				assert.Empty(t, email.identities)
			}
			if tt.flow != nil && tt.flow.Purpose == thunderdome.OrgSSOPurposeLogin {
				for _, mailbox := range data.mailbox {
					assert.False(t, mailbox, "only an opened emailed link proves the mailbox")
				}
			}
			assert.NotContains(t, w.Body.String(), "attacker", "details stay in the log")
		})
	}
}

func TestHandleOrgSSOConfirm(t *testing.T) {
	validate = validator.New()
	login := &thunderdome.OrgSSOPending{
		OrganizationID: ssoOrgID, Purpose: thunderdome.OrgSSOPurposeLogin, ConfigVersion: 1,
		Assertion: thunderdome.OrgSSOAssertion{Issuer: "https://idp.test", Subject: "sub", Email: "a@example.org"},
		Mailbox:   "A@example.org",
	}

	linkLogin := &thunderdome.OrgSSOPending{
		OrganizationID: ssoOrgID, Purpose: thunderdome.OrgSSOPurposeLinkLogin, UserID: ownerUserID, ConfigVersion: 1,
		Assertion: login.Assertion, Mailbox: login.Mailbox,
	}
	// mailed to the account's own address, for an identity of another email
	renamedLinkLogin := &thunderdome.OrgSSOPending{
		OrganizationID: ssoOrgID, Purpose: thunderdome.OrgSSOPurposeLinkLogin, UserID: ownerUserID, ConfigVersion: 1,
		Assertion: login.Assertion, Mailbox: ssoAccountEmail,
	}
	renamedLink := &thunderdome.OrgSSOPending{
		OrganizationID: ssoOrgID, Purpose: thunderdome.OrgSSOPurposeLink, UserID: ownerUserID, ConfigVersion: 1,
		Assertion: login.Assertion, Mailbox: ssoAccountEmail,
	}
	// a link mailed anywhere but the asserted address proves nothing for a sign in
	loginElsewhere := &thunderdome.OrgSSOPending{
		OrganizationID: ssoOrgID, Purpose: thunderdome.OrgSSOPurposeLogin, ConfigVersion: 1,
		Assertion: login.Assertion, Mailbox: ssoAccountEmail,
	}

	tests := []struct {
		name        string
		pending     *thunderdome.OrgSSOPending
		browser     string
		loginErr    error
		linkErr     error
		wantStatus  int
		wantSession bool
		wantLinks   int
		// wantLogins are whether each sign in was told its asserted email is proved
		wantLogins []bool
	}{
		{name: "signs in from the browser that started", pending: login, browser: "browser-secret",
			wantStatus: http.StatusOK, wantSession: true, wantLogins: []bool{true}},
		{name: "link pass links then signs in", pending: linkLogin, browser: "browser-secret",
			wantStatus: http.StatusOK, wantSession: true, wantLinks: 1, wantLogins: []bool{true}},
		{name: "link pass of another email links once the account's address is proved", pending: renamedLinkLogin,
			browser: "browser-secret", wantStatus: http.StatusOK, wantSession: true, wantLinks: 1, wantLogins: []bool{true}},
		{name: "link pass whose link is refused doesn't sign in", pending: renamedLinkLogin, browser: "browser-secret",
			linkErr: thunderdome.ErrOrgSSOAccountEmailUnconfirmed, wantStatus: http.StatusForbidden, wantLinks: 1},
		{name: "link of another email", pending: renamedLink, browser: "browser-secret", wantStatus: http.StatusOK,
			wantLinks: 1},
		{name: "sign in isn't proved by a link mailed elsewhere", pending: loginElsewhere, browser: "browser-secret",
			wantStatus: http.StatusForbidden, wantLogins: []bool{false}},
		{name: "another browser", pending: login, browser: "", wantStatus: http.StatusBadRequest},
		{name: "unknown token", browser: "browser-secret", wantStatus: http.StatusBadRequest},
		{name: "account exists", pending: login, browser: "browser-secret", loginErr: thunderdome.ErrOrgSSOAccountExists,
			wantStatus: http.StatusConflict, wantLogins: []bool{true}},
		{name: "refused", pending: login, browser: "browser-secret", loginErr: thunderdome.ErrOrgSSODomainNotAllowed,
			wantStatus: http.StatusForbidden, wantLogins: []bool{true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &ssoDataStub{pending: tt.pending, loginErr: tt.loginErr, linkErr: tt.linkErr}
			cookie := &ssoCookieStub{cookies: map[string]string{orgSSOConfirmCookie: tt.browser}}
			s := &Service{
				Config:              &Config{},
				Logger:              otelzap.New(zap.NewNop()),
				Cookie:              cookie,
				OrgSSODataSvc:       data,
				SubscriptionDataSvc: &magicLinkSubscriptionStub{},
			}
			w := httptest.NewRecorder()

			s.handleOrgSSOConfirm()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"token":"token-1"}`)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantSession, cookie.sessionID != "")
			assert.Len(t, data.links, tt.wantLinks)
			assert.Equal(t, tt.wantLogins, data.logins, "the opened link confirms the email it was sent to")
			assert.Equal(t, tt.wantLogins, data.mailbox, "and proves that mailbox")
			for _, mailbox := range data.linked {
				assert.Equal(t, tt.pending.Mailbox, mailbox, "linking is told which mailbox was proved")
			}
		})
	}
}

func TestHandleOrgSSOLinkStart(t *testing.T) {
	validate = validator.New()
	s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), OrgSSODataSvc: &ssoDataStub{}}
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r = r.WithContext(context.WithValue(r.Context(), contextKeyUserID, ownerUserID))
	r.SetPathValue("userId", otherUserID)
	r.SetPathValue("orgId", ssoOrgID)
	w := httptest.NewRecorder()

	s.handleOrgSSOLinkStart()(w, r)

	assert.Equal(t, http.StatusForbidden, w.Code, "nobody links another person's account, admins included")
}

func TestHandleOrgSSODiscover(t *testing.T) {
	validate = validator.New()
	route := &thunderdome.OrgSSORoute{OrganizationID: ssoOrgID, Required: true}

	tests := []struct {
		name         string
		route        *thunderdome.OrgSSORoute
		subscription bool
		subscribed   bool
		wantSSO      bool
	}{
		{name: "routes", route: route, wantSSO: true},
		{name: "no organization", wantSSO: false},
		{name: "subscribed", route: route, subscription: true, subscribed: true, wantSSO: true},
		{name: "subscription lapsed", route: route, subscription: true, wantSSO: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Config:              &Config{SubscriptionsEnabled: tt.subscription},
				Logger:              otelzap.New(zap.NewNop()),
				OrgSSODataSvc:       &ssoDataStub{route: tt.route},
				OrganizationDataSvc: ssoOrgStub{subscribed: tt.subscribed},
			}
			w := httptest.NewRecorder()

			s.handleOrgSSODiscover()(w, httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"email":"person@example.org"}`)))

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, tt.wantSSO, strings.Contains(w.Body.String(), `"sso":true`))
			if tt.wantSSO {
				assert.Contains(t, w.Body.String(), `"loginUrl":"/oauth/org/`+ssoOrgID+`/login"`)
			}
		})
	}
}

func TestOrgSSORoutes(t *testing.T) {
	newHandler := func(enabled bool) http.Handler {
		return New(Service{
			Config:              &Config{OrgSSOEnabled: enabled},
			Logger:              otelzap.New(zap.NewNop()),
			Cookie:              routeCookieStub{},
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
			OrganizationDataSvc: routeOrgStub{},
			OrgSSODataSvc:       &ssoDataStub{},
			PokerDataSvc:        routePokerStub{},
			RetroDataSvc:        routeRetroStub{},
			StoryboardDataSvc:   routeStoryboardStub{},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
	}
	do := func(handler http.Handler, method string, path string) int {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{}`)))
		return rec.Code
	}
	sso := "/api/organizations/" + scopeOrgID + "/sso"
	domain := sso + "/domains/" + scopeTeamID
	adminRoutes := []struct{ method, path string }{
		{http.MethodGet, sso},
		{http.MethodPut, sso},
		{http.MethodDelete, sso},
		{http.MethodPatch, sso + "/status"},
		{http.MethodPost, sso + "/test"},
		{http.MethodGet, sso + "/audit"},
		{http.MethodPost, sso + "/domains"},
		{http.MethodPost, domain + "/verify"},
		{http.MethodDelete, domain},
	}

	handler := newHandler(true)
	for _, route := range adminRoutes {
		t.Run("a member can't "+route.method+" "+route.path, func(t *testing.T) {
			// the data stub would panic on any call it doesn't implement, so reaching it fails the test too
			assert.Equal(t, http.StatusForbidden, do(handler, route.method, route.path))
		})
	}

	t.Run("nothing is served when it is off", func(t *testing.T) {
		off := newHandler(false)
		for _, route := range append(adminRoutes, struct{ method, path string }{http.MethodPost, "/api/auth/sso/discover"}) {
			code := do(off, route.method, route.path)
			assert.NotEqual(t, http.StatusOK, code, route.path)
			assert.NotEqual(t, http.StatusForbidden, code, route.path)
		}
	})
}

func TestHandleUserRegistrationOrgSSO(t *testing.T) {
	validate = validator.New()
	const body = `{"name":"Thor","email":"thor@example.org","password1":"secret123","password2":"secret123"}`

	tests := []struct {
		name       string
		route      *thunderdome.OrgSSORoute
		identity   bool
		wantStatus int
		wantCode   string
	}{
		{name: "a domain requiring SSO can't sign up another way",
			route: &thunderdome.OrgSSORoute{OrganizationID: ssoOrgID, Required: true}, wantStatus: http.StatusForbidden,
			wantCode: "SSO_REQUIRED"},
		{name: "an email SSO made an account for can't sign up again", identity: true, wantStatus: http.StatusConflict,
			wantCode: "ACCOUNT_EXISTS"},
		{name: "SSO that isn't required doesn't stop it",
			route: &thunderdome.OrgSSORoute{OrganizationID: ssoOrgID}, wantStatus: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &verifyAuthStub{}
			s := &Service{
				Config:        &Config{AllowRegistration: true},
				UserDataSvc:   &createAccountStub{},
				AuthDataSvc:   auth,
				Email:         newVerifyEmailStub(),
				Cookie:        &verifyCookieStub{},
				Logger:        otelzap.New(zap.NewNop()),
				OrgSSODataSvc: &ssoRegistrationStub{route: tt.route, identity: tt.identity},
			}
			w := httptest.NewRecorder()

			s.handleUserRegistration()(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantCode != "" {
				assert.Contains(t, w.Body.String(), tt.wantCode)
				assert.Zero(t, auth.createdSessions)
			}
		})
	}
}

type ssoRegistrationStub struct {
	OrgSSODataSvc
	route    *thunderdome.OrgSSORoute
	identity bool
}

func (s *ssoRegistrationStub) RouteEmail(context.Context, string) (*thunderdome.OrgSSORoute, error) {
	return s.route, nil
}

func (s *ssoRegistrationStub) EmailHasIdentity(context.Context, string) (bool, error) {
	return s.identity, nil
}
