package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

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

func TestOrgSSORoutes(t *testing.T) {
	newHandler := func(enabled bool) http.Handler {
		return New(Service{
			Config: &Config{OrgSSOEnabled: enabled},
			Logger: otelzap.New(zap.NewNop()),
			Cookie: routeCookieStub{},
			AccountServices: AccountServices{
				AuthDataSvc:   routeAuthStub{},
				AlertDataSvc:  routeAlertStub{},
				OrgSSODataSvc: &ssoDataStub{},
			},
			TeamServices: TeamServices{OrganizationDataSvc: routeOrgStub{}},
			SessionServices: SessionServices{
				PokerDataSvc:      routePokerStub{},
				RetroDataSvc:      routeRetroStub{},
				StoryboardDataSvc: routeStoryboardStub{},
			},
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
