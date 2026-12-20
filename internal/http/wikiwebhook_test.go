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

type wikiWebhookStub struct {
	WikiDataSvc
	scope   thunderdome.WikiScope
	created []string
	pinged  string
}

func (s *wikiWebhookStub) ListWikiWebhooks(_ context.Context, scope thunderdome.WikiScope,
) ([]*thunderdome.ProjectWebhook, error) {
	s.scope = scope
	return []*thunderdome.ProjectWebhook{{ID: "w1", URL: "https://example.com/hook"}}, nil
}

func (s *wikiWebhookStub) CreateWikiWebhook(_ context.Context, scope thunderdome.WikiScope, _ string, url string,
	_ []string,
) (*thunderdome.ProjectWebhook, error) {
	s.scope = scope
	s.created = append(s.created, url)
	return &thunderdome.ProjectWebhook{ID: "w1", URL: url, Secret: "whsec_x"}, nil
}

func (s *wikiWebhookStub) PingWikiWebhook(_ context.Context, scope thunderdome.WikiScope, id string) error {
	s.scope = scope
	s.pinged = id
	return nil
}

type wikiWebhookTeamStub struct {
	TeamDataSvc
	role       string
	subscribed bool
}

func (s wikiWebhookTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return &thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: ptr(s.role)}, nil
}

func (s wikiWebhookTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type wikiWebhookOrgStub struct {
	routeOrgStub
	role       string
	subscribed bool
}

func (s wikiWebhookOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	return s.role, nil
}

func (s wikiWebhookOrgStub) DepartmentUserRole(context.Context, string, string, string) (string, string, error) {
	return "MEMBER", s.role, nil
}

func (s wikiWebhookOrgStub) OrganizationIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func TestWikiWebhookRoutes(t *testing.T) {
	org := "/api/organizations/" + scopeOrgID
	scopes := []struct {
		name  string
		path  string
		scope thunderdome.WikiScope
	}{
		{"organization", org + "/wiki", thunderdome.WikiScope{OrganizationID: scopeOrgID}},
		{"department", org + "/departments/" + scopeDeptID + "/wiki", thunderdome.WikiScope{DepartmentID: scopeDeptID}},
		{"team", "/api/teams/" + scopeTeamID + "/wiki", thunderdome.WikiScope{TeamID: scopeTeamID}},
		{"organization team", org + "/teams/" + scopeTeamID + "/wiki", thunderdome.WikiScope{TeamID: scopeTeamID}},
		{"department team", org + "/departments/" + scopeDeptID + "/teams/" + scopeTeamID + "/wiki",
			thunderdome.WikiScope{TeamID: scopeTeamID}},
	}
	body := `{"url":" https://example.com/hook ","events":["wiki.page_created"]}`

	tests := []struct {
		name          string
		method        string
		suffix        string
		body          string
		role          string
		enabled       bool
		subscriptions bool
		subscribed    bool
		status        int
	}{
		{"admin lists", http.MethodGet, "", "", "ADMIN", true, false, false, http.StatusOK},
		{"admin creates", http.MethodPost, "", body, "ADMIN", true, false, false, http.StatusOK},
		{"admin pings", http.MethodPost, "/" + scopeLookupID + "/ping", "", "ADMIN", true, false, false, http.StatusOK},
		{"a member can't list", http.MethodGet, "", "", "MEMBER", true, false, false, http.StatusForbidden},
		{"a member can't create", http.MethodPost, "", body, "MEMBER", true, false, false, http.StatusForbidden},
		{"not set up", http.MethodGet, "", "", "ADMIN", false, false, false, http.StatusNotFound},
		{"unsubscribed can't create", http.MethodPost, "", body, "ADMIN", true, true, false, http.StatusForbidden},
		{"unsubscribed can't ping", http.MethodPost, "/" + scopeLookupID + "/ping", "", "ADMIN", true, true, false,
			http.StatusForbidden},
		{"unsubscribed can still list", http.MethodGet, "", "", "ADMIN", true, true, false, http.StatusOK},
		{"subscribed creates", http.MethodPost, "", body, "ADMIN", true, true, true, http.StatusOK},
		{"bad webhook ID", http.MethodPost, "/nope/ping", "", "ADMIN", true, false, false, http.StatusBadRequest},
	}

	for _, sc := range scopes {
		for _, tt := range tests {
			t.Run(sc.name+" "+tt.name, func(t *testing.T) {
				stub := &wikiWebhookStub{}
				handler := New(Service{
					Config: &Config{
						FeatureWiki: true, FeatureProjectWebhooks: tt.enabled, SubscriptionsEnabled: tt.subscriptions,
						OrganizationsEnabled: true,
					},
					Logger: otelzap.New(zap.NewNop()),
					Cookie: routeCookieStub{},
					AccountServices: AccountServices{
						AuthDataSvc:  routeAuthStub{},
						AlertDataSvc: routeAlertStub{},
					},
					TeamServices: TeamServices{
						TeamDataSvc:         wikiWebhookTeamStub{role: tt.role, subscribed: tt.subscribed},
						OrganizationDataSvc: wikiWebhookOrgStub{role: tt.role, subscribed: tt.subscribed},
					},
					SessionServices: SessionServices{
						PokerDataSvc:      routePokerStub{},
						RetroDataSvc:      routeRetroStub{},
						StoryboardDataSvc: routeStoryboardStub{},
					},
					ProjectServices: ProjectServices{WikiDataSvc: stub},
				}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
				rec := httptest.NewRecorder()
				req := httptest.NewRequest(tt.method, sc.path+"/outbound-webhooks"+tt.suffix, strings.NewReader(tt.body))

				handler.ServeHTTP(rec, req)

				assert.Equal(t, tt.status, rec.Code, rec.Body.String())
				if tt.status == http.StatusOK {
					assert.Equal(t, sc.scope, stub.scope)
				}
				if tt.method == http.MethodPost && tt.suffix == "" && tt.status == http.StatusOK {
					assert.Equal(t, []string{"https://example.com/hook"}, stub.created)
				}
			})
		}
	}
}
