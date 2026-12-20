package authapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso/orgssotest"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type linkPassAuthStub struct {
	AuthDataSvc
	err      error
	passcode string
	checked  []string
}

func (s *linkPassAuthStub) AuthUser(context.Context, string, string) (*thunderdome.User, *thunderdome.Credential, string, error) {
	return nil, nil, "", s.err
}

func (s *linkPassAuthStub) CheckMFAPasscode(_ context.Context, userID string, passcode string) error {
	s.checked = append(s.checked, userID)
	if passcode != s.passcode {
		return errors.New("INVALID_AUTHENTICATOR_TOKEN")
	}
	return nil
}

func TestHandleLoginOrgSSOLinkPass(t *testing.T) {
	validate = validator.New()
	required := &thunderdome.SSORequiredError{UserID: ownerUserID, Email: "thor@example.org"}
	route := &thunderdome.OrgSSORoute{OrganizationID: ssoOrgID, Required: true}

	tests := []struct {
		name         string
		err          error
		mfa          bool
		route        *thunderdome.OrgSSORoute
		linked       bool
		off          bool
		subscription bool
		wantCode     string
		wantPass     bool
	}{
		{name: "a right password gets a link pass", err: required, route: route, wantCode: ssoLinkRequired,
			wantPass: true},
		{name: "the pass waits for the passcode", err: required, mfa: true, route: route, wantCode: ssoLinkMFARequired,
			wantPass: true},
		{name: "an account already linked signs in through SSO", err: required, route: route, linked: true,
			wantCode: "SSO_REQUIRED"},
		{name: "SSO that isn't required issues none", err: required,
			route: &thunderdome.OrgSSORoute{OrganizationID: ssoOrgID}, wantCode: "SSO_REQUIRED"},
		{name: "another organization's requirement issues none", err: required, wantCode: "SSO_REQUIRED"},
		{name: "subscription lapsed", err: required, route: route, subscription: true, wantCode: "SSO_REQUIRED"},
		{name: "SSO off on the server", err: required, route: route, off: true, wantCode: "SSO_REQUIRED"},
		{name: "a wrong password gets nothing", err: errors.New("INVALID_PASSWORD"), route: route,
			wantCode: "INVALID_LOGIN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if r, ok := tt.err.(*thunderdome.SSORequiredError); ok {
				copied := *r
				copied.MFARequired = tt.mfa
				tt.err = &copied
			}
			data := &ssoDataStub{route: tt.route}
			if tt.linked {
				data.pass = &thunderdome.OrgSSOLinkPass{}
			}
			cookie := &ssoCookieStub{}
			s := &Service{
				Config:              &Config{OrgSSOEnabled: !tt.off, SubscriptionsEnabled: tt.subscription},
				Logger:              otelzap.New(zap.NewNop()),
				Cookie:              cookie,
				AuthDataSvc:         &linkPassAuthStub{err: tt.err},
				OrgSSODataSvc:       data,
				OrganizationDataSvc: ssoOrgStub{},
			}
			w := httptest.NewRecorder()

			s.handleLogin()(w, httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"email":"thor@example.org","password":"secret123"}`)))

			assert.Contains(t, w.Body.String(), tt.wantCode)
			assert.NotEqual(t, http.StatusOK, w.Code)
			assert.Empty(t, cookie.sessionID, "no session either way")
			assert.Equal(t, tt.wantPass, cookie.cookies[orgSSOLinkPassCookie] != "")
			if tt.wantPass {
				assert.Equal(t, []thunderdome.OrgSSOLinkPass{
					{UserID: ownerUserID, OrganizationID: ssoOrgID, MFAPending: tt.mfa},
				}, data.passes)
			}
		})
	}
}

func TestHandleOrgSSOLinkPassMFA(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name        string
		pass        *thunderdome.OrgSSOLinkPass
		cookie      string
		passcode    string
		wantStatus  int
		wantCleared int
	}{
		{name: "the right passcode clears the pass", pass: &thunderdome.OrgSSOLinkPass{UserID: ownerUserID, MFAPending: true},
			cookie: "pass-token", passcode: "123456", wantStatus: http.StatusOK, wantCleared: 1},
		{name: "a wrong passcode doesn't", pass: &thunderdome.OrgSSOLinkPass{UserID: ownerUserID, MFAPending: true},
			cookie: "pass-token", passcode: "000000", wantStatus: http.StatusUnauthorized},
		{name: "no pass", cookie: "", passcode: "123456", wantStatus: http.StatusBadRequest},
		{name: "a pass that needs no passcode", pass: &thunderdome.OrgSSOLinkPass{UserID: ownerUserID},
			cookie: "pass-token", passcode: "123456", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &ssoDataStub{pass: tt.pass}
			auth := &linkPassAuthStub{passcode: "123456"}
			s := &Service{
				Config:        &Config{},
				Logger:        otelzap.New(zap.NewNop()),
				Cookie:        &ssoCookieStub{cookies: map[string]string{orgSSOLinkPassCookie: tt.cookie}},
				AuthDataSvc:   auth,
				OrgSSODataSvc: data,
			}
			w := httptest.NewRecorder()

			s.handleOrgSSOLinkPassMFA()(w, httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"passcode":"`+tt.passcode+`"}`)))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCleared, data.cleared)
			if tt.pass != nil && tt.pass.MFAPending {
				assert.Equal(t, []string{ownerUserID}, auth.checked, "the passcode is the pass owner's")
			}
		})
	}
}

func TestHandleOrgSSOLinkPassStart(t *testing.T) {
	validate = validator.New()
	idp := orgssotest.New(t)
	providers := &orgsso.Providers{
		Client: orgsso.NewClient(orgssotest.Loopback, idp.TLSConfig()), BaseURL: "https://thunderdome.test",
	}
	cfg := &thunderdome.OrgSSOProviderConfig{
		OrganizationID: ssoOrgID, IssuerURL: idp.URL(), ClientID: orgssotest.ClientID,
		ClientSecret: orgssotest.ClientSecret, Version: 1, Enabled: true,
	}

	tests := []struct {
		name       string
		pass       *thunderdome.OrgSSOLinkPass
		enabled    bool
		wantStatus int
		wantFlow   bool
	}{
		{name: "starts linking the pass owner", pass: &thunderdome.OrgSSOLinkPass{UserID: ownerUserID,
			OrganizationID: ssoOrgID}, enabled: true, wantStatus: http.StatusOK, wantFlow: true},
		{name: "a pass awaiting its passcode", pass: &thunderdome.OrgSSOLinkPass{UserID: ownerUserID,
			OrganizationID: ssoOrgID, MFAPending: true}, enabled: true, wantStatus: http.StatusBadRequest},
		{name: "no pass", enabled: true, wantStatus: http.StatusBadRequest},
		{name: "SSO turned off since", pass: &thunderdome.OrgSSOLinkPass{UserID: ownerUserID,
			OrganizationID: ssoOrgID}, wantStatus: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := *cfg
			c.Enabled = tt.enabled
			data := &ssoDataStub{pass: tt.pass, cfg: &c}
			cookie := &ssoCookieStub{cookies: map[string]string{orgSSOLinkPassCookie: "pass-token"}}
			s := &Service{
				Config:          &Config{},
				Logger:          otelzap.New(zap.NewNop()),
				Cookie:          cookie,
				OrgSSODataSvc:   data,
				OrgSSOProviders: providers,
			}
			w := httptest.NewRecorder()

			s.handleOrgSSOLinkPassStart()(w, httptest.NewRequest(http.MethodPost, "/", nil))

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantFlow {
				assert.Contains(t, w.Body.String(), `"authorizeUrl"`)
				assert.Equal(t, thunderdome.OrgSSOPurposeLinkLogin, data.flow.Purpose)
				assert.Equal(t, ownerUserID, data.flow.UserID)
				assert.Contains(t, cookie.deleted, orgSSOLinkPassCookie)
				assert.Nil(t, data.pass, "the pass works once")
			} else {
				assert.Nil(t, data.flow)
			}
		})
	}
}
