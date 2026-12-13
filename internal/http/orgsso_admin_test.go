package http

import (
	"context"
	"encoding/json"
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

func TestHandleAdminGetOrgSSO(t *testing.T) {
	validate = validator.New()
	overview := []*thunderdome.OrgSSOOverview{
		{OrganizationID: ssoOrgID, OrganizationName: "Org", Enabled: true, Enforced: true, UnlinkedAccounts: 3},
	}

	t.Run("says why it is unavailable without reading any organization", func(t *testing.T) {
		s := &Service{
			Config: &Config{OrgSSOUnavailable: []string{"aes_key"}, SMTPEnabled: true},
			Logger: otelzap.New(zap.NewNop()),
		}
		w := httptest.NewRecorder()

		s.handleAdminGetOrgSSO()(w, httptest.NewRequest(http.MethodGet, "/", nil))

		require.Equal(t, http.StatusOK, w.Code)
		var res struct {
			Data orgSSOAdminResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.False(t, res.Data.Status.Available)
		assert.Equal(t, []string{"aes_key"}, res.Data.Status.Reasons)
		assert.True(t, res.Data.Status.EmailConfirmation)
		assert.Empty(t, res.Data.Organizations)
		assert.Contains(t, w.Body.String(), `"organizations":[]`, "an empty list, not null")
	})

	t.Run("lists the organizations with whether each may use it", func(t *testing.T) {
		data := &ssoAdminStub{overview: overview}
		s := &Service{
			Config: &Config{
				OrgSSOEnabled: true, SubscriptionsEnabled: true,
				OrgSSOAllowedPrefixes: nil,
			},
			Logger:              otelzap.New(zap.NewNop()),
			OrgSSODataSvc:       data,
			OrganizationDataSvc: ssoOrgStub{subscribed: false},
		}
		w := httptest.NewRecorder()

		s.handleAdminGetOrgSSO()(w, httptest.NewRequest(http.MethodGet, "/?limit=500&offset=40", nil))

		require.Equal(t, http.StatusOK, w.Code)
		var res struct {
			Data orgSSOAdminResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.True(t, res.Data.Status.Available)
		assert.Empty(t, res.Data.Status.Reasons)
		assert.True(t, res.Data.Status.SubscriptionRequired)
		require.Len(t, res.Data.Organizations, 1)
		assert.False(t, res.Data.Organizations[0].Subscribed, "a lapsed subscription is shown")
		assert.Equal(t, 3, res.Data.Organizations[0].UnlinkedAccounts)
		assert.Equal(t, maxOrgSSOAdminPage, data.limit, "one page can't ask for everything")
		assert.Equal(t, 40, data.offset)
	})

	t.Run("without subscriptions every organization may", func(t *testing.T) {
		s := &Service{
			Config:        &Config{OrgSSOEnabled: true},
			Logger:        otelzap.New(zap.NewNop()),
			OrgSSODataSvc: &ssoAdminStub{overview: []*thunderdome.OrgSSOOverview{{OrganizationID: ssoOrgID}}},
		}
		w := httptest.NewRecorder()

		s.handleAdminGetOrgSSO()(w, httptest.NewRequest(http.MethodGet, "/", nil))

		assert.Contains(t, w.Body.String(), `"subscribed":true`)
	})
}

func TestHandleAdminOrgSSOStop(t *testing.T) {
	validate = validator.New()
	const adminID = "99999999-9999-4999-8999-999999999999"

	tests := []struct {
		name         string
		disable      bool
		orgID        string
		cfg          *thunderdome.OrgSSOConfig
		cfgErr       error
		statusErr    error
		unavailable  bool
		wantStatus   int
		wantStatuses []string
		wantAudits   []string
	}{
		{name: "turns it off", disable: true, orgID: ssoOrgID,
			cfg:        &thunderdome.OrgSSOConfig{Enabled: true, Enforced: true},
			wantStatus: http.StatusOK,
			// it can't turn anything on, keep a break-glass admin or revoke API keys
			wantStatuses: []string{ssoOrgID + " " + adminID + " false false  false"},
			wantAudits:   []string{adminID + " admin_action disable"}},
		{name: "stops requiring it, leaving it on", orgID: ssoOrgID,
			cfg:          &thunderdome.OrgSSOConfig{Enabled: true, Enforced: true},
			wantStatus:   http.StatusOK,
			wantStatuses: []string{ssoOrgID + " " + adminID + " true false  false"},
			wantAudits:   []string{adminID + " admin_action unenforce"}},
		{name: "off already", disable: true, orgID: ssoOrgID,
			cfg: &thunderdome.OrgSSOConfig{Enabled: false}, wantStatus: http.StatusConflict},
		{name: "not required already", orgID: ssoOrgID,
			cfg: &thunderdome.OrgSSOConfig{Enabled: true, Enforced: false}, wantStatus: http.StatusConflict},
		{name: "no SSO set up", disable: true, orgID: ssoOrgID, cfgErr: thunderdome.ErrOrgSSONotFound,
			wantStatus: http.StatusNotFound},
		{name: "not an organization ID", disable: true, orgID: "not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "SSO unavailable on this server", disable: true, orgID: ssoOrgID, unavailable: true,
			wantStatus: http.StatusBadRequest},
		{name: "a failure is not told", disable: true, orgID: ssoOrgID,
			cfg: &thunderdome.OrgSSOConfig{Enabled: true}, statusErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &ssoAdminStub{cfg: tt.cfg, cfgErr: tt.cfgErr, statusErr: tt.statusErr}
			s := &Service{
				Config: &Config{OrgSSOEnabled: !tt.unavailable},
				Logger: otelzap.New(zap.NewNop()),
			}
			if !tt.unavailable {
				s.OrgSSODataSvc = data
			}
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			r.SetPathValue("orgId", tt.orgID)
			r = r.WithContext(context.WithValue(r.Context(), contextKeyUserID, adminID))
			w := httptest.NewRecorder()

			s.adminOrgSSOStop(tt.disable)(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantStatuses, data.statuses)
			assert.Equal(t, tt.wantAudits, data.audits)
			assert.NotContains(t, w.Body.String(), "db down")
		})
	}
}

type routeAdminAuthStub struct{ AuthDataSvc }

func (routeAdminAuthStub) GetSessionUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: ownerUserID, Type: thunderdome.AdminUserType}, nil
}

func TestOrgSSOAdminRoutes(t *testing.T) {
	newHandler := func(auth AuthDataSvc) http.Handler {
		return New(Service{
			Config:              &Config{},
			Logger:              otelzap.New(zap.NewNop()),
			Cookie:              routeCookieStub{},
			AuthDataSvc:         auth,
			AlertDataSvc:        routeAlertStub{},
			OrganizationDataSvc: routeOrgStub{},
			OrgSSODataSvc:       &ssoAdminStub{},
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
