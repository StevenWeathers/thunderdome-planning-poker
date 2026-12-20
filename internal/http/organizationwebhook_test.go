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

type organizationWebhookStub struct {
	OrganizationWebhookDataSvc
	calls []string
}

func (s *organizationWebhookStub) ListOrganizationWebhooks(_ context.Context, orgID string,
) ([]*thunderdome.ProjectWebhook, error) {
	s.calls = append(s.calls, "list "+orgID)
	return []*thunderdome.ProjectWebhook{}, nil
}

func (s *organizationWebhookStub) CreateOrganizationWebhook(_ context.Context, orgID string, _ string, url string,
	_ []string,
) (*thunderdome.ProjectWebhook, error) {
	s.calls = append(s.calls, "create "+orgID+" "+url)
	return &thunderdome.ProjectWebhook{ID: "w1", URL: url}, nil
}

func (s *organizationWebhookStub) UpdateOrganizationWebhook(_ context.Context, orgID string, id string, _ string,
	_ []string, _ bool,
) (*thunderdome.ProjectWebhook, error) {
	s.calls = append(s.calls, "update "+orgID+" "+id)
	return &thunderdome.ProjectWebhook{ID: id}, nil
}

func (s *organizationWebhookStub) DeleteOrganizationWebhook(_ context.Context, orgID string, id string) error {
	s.calls = append(s.calls, "delete "+orgID+" "+id)
	return nil
}

func (s *organizationWebhookStub) PingOrganizationWebhook(_ context.Context, orgID string, id string) error {
	s.calls = append(s.calls, "ping "+orgID+" "+id)
	return nil
}

func (s *organizationWebhookStub) RedeliverOrganizationWebhook(_ context.Context, orgID string, id string,
	delivery string,
) error {
	s.calls = append(s.calls, "redeliver "+orgID+" "+id+" "+delivery)
	return nil
}

func TestOrganizationWebhookRoutes(t *testing.T) {
	path := "/api/organizations/" + scopeOrgID + "/outbound-webhooks"
	hook := "/" + scopeLookupID
	body := `{"url":" https://example.com/hook ","events":["member.joined"]}`

	tests := []struct {
		name          string
		method        string
		suffix        string
		role          string
		enabled       bool
		subscriptions bool
		subscribed    bool
		status        int
		call          string
	}{
		{"admin lists", http.MethodGet, "", "ADMIN", true, false, false, http.StatusOK, "list " + scopeOrgID},
		{"admin creates", http.MethodPost, "", "ADMIN", true, false, false, http.StatusOK,
			"create " + scopeOrgID + " https://example.com/hook"},
		{"admin redelivers", http.MethodPost, hook + "/deliveries" + hook + "/redeliver", "ADMIN", true, false, false,
			http.StatusOK, "redeliver " + scopeOrgID + " " + scopeLookupID + " " + scopeLookupID},
		{"a member can't list", http.MethodGet, "", "MEMBER", true, false, false, http.StatusForbidden, ""},
		{"a member can't create", http.MethodPost, "", "MEMBER", true, false, false, http.StatusForbidden, ""},
		{"a member can't delete", http.MethodDelete, hook, "MEMBER", true, false, false, http.StatusForbidden, ""},
		{"not set up", http.MethodGet, "", "ADMIN", false, false, false, http.StatusNotFound, ""},
		{"unsubscribed can't create", http.MethodPost, "", "ADMIN", true, true, false, http.StatusForbidden, ""},
		{"unsubscribed can't ping", http.MethodPost, hook + "/ping", "ADMIN", true, true, false, http.StatusForbidden, ""},
		{"unsubscribed can still list", http.MethodGet, "", "ADMIN", true, true, false, http.StatusOK,
			"list " + scopeOrgID},
		{"unsubscribed can still delete", http.MethodDelete, hook, "ADMIN", true, true, false, http.StatusOK,
			"delete " + scopeOrgID + " " + scopeLookupID},
		{"subscribed pings", http.MethodPost, hook + "/ping", "ADMIN", true, true, true, http.StatusOK,
			"ping " + scopeOrgID + " " + scopeLookupID},
		{"bad webhook ID", http.MethodPost, "/nope/ping", "ADMIN", true, false, false, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &organizationWebhookStub{}
			handler := New(Service{
				Config: &Config{
					FeatureProjectWebhooks: tt.enabled, SubscriptionsEnabled: tt.subscriptions, OrganizationsEnabled: true,
				},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  routeAuthStub{},
					AlertDataSvc: routeAlertStub{},
				},
				TeamServices: TeamServices{
					OrganizationDataSvc:        wikiWebhookOrgStub{role: tt.role, subscribed: tt.subscribed},
					OrganizationWebhookDataSvc: stub,
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, path+tt.suffix, strings.NewReader(body))

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.call == "" {
				assert.Empty(t, stub.calls)
			} else {
				assert.Equal(t, []string{tt.call}, stub.calls)
			}
		})
	}
}
