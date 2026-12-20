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

// ssoAdminStub is the organization SSO data an instance admin sees and changes
type ssoAdminStub struct {
	OrgSSODataSvc
	overview  []*thunderdome.OrgSSOOverview
	cfg       *thunderdome.OrgSSOConfig
	cfgErr    error
	statusErr error

	limit, offset int
	listed        int
	statuses      []string
	audits        []string
}

func (s *ssoAdminStub) ListOverview(_ context.Context, limit int, offset int) ([]*thunderdome.OrgSSOOverview, int, error) {
	s.listed++
	s.limit, s.offset = limit, offset
	return s.overview, len(s.overview), nil
}

func (s *ssoAdminStub) GetConfig(context.Context, string) (*thunderdome.OrgSSOConfig, error) {
	return s.cfg, s.cfgErr
}

func (s *ssoAdminStub) SetStatus(_ context.Context, orgID string, actorID string, enabled bool, enforced bool, breakGlass string, revokeKeys bool) ([]string, error) {
	if s.statusErr != nil {
		return nil, s.statusErr
	}
	s.statuses = append(s.statuses, strings.Join([]string{orgID, actorID, boolText(enabled), boolText(enforced),
		breakGlass, boolText(revokeKeys)}, " "))
	s.cfg = &thunderdome.OrgSSOConfig{OrganizationID: orgID, Enabled: enabled, Enforced: enforced}
	return nil, nil
}

func (s *ssoAdminStub) Audit(_ context.Context, _ string, userID string, event string, detail map[string]string) error {
	s.audits = append(s.audits, userID+" "+event+" "+detail["action"])
	return nil
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

type routeAdminAuthStub struct{ AuthDataSvc }

func (routeAdminAuthStub) GetSessionUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: ownerUserID, Type: thunderdome.AdminUserType}, nil
}

func TestOrgSSOAdminRoutes(t *testing.T) {
	newHandler := func(auth AuthDataSvc) http.Handler {
		return New(Service{
			Config: &Config{},
			Logger: otelzap.New(zap.NewNop()),
			Cookie: routeCookieStub{},
			AccountServices: AccountServices{
				AuthDataSvc:   auth,
				AlertDataSvc:  routeAlertStub{},
				OrgSSODataSvc: &ssoAdminStub{},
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
	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/admin/organization-sso"},
		{http.MethodPost, "/api/admin/organizations/" + scopeOrgID + "/sso/unenforce"},
		{http.MethodPost, "/api/admin/organizations/" + scopeOrgID + "/sso/disable"},
	}

	for _, route := range routes {
		t.Run("a member can't "+route.method+" "+route.path, func(t *testing.T) {
			assert.Equal(t, http.StatusForbidden, do(newHandler(routeAuthStub{}), route.method, route.path))
		})
	}
	t.Run("an admin reaches the overview, even when SSO is off", func(t *testing.T) {
		assert.Equal(t, http.StatusOK, do(newHandler(routeAdminAuthStub{}), routes[0].method, routes[0].path))
	})
	t.Run("an admin reaches the actions, which answer that SSO is off", func(t *testing.T) {
		for _, route := range routes[1:] {
			assert.Equal(t, http.StatusBadRequest, do(newHandler(routeAdminAuthStub{}), route.method, route.path))
		}
	})
}
