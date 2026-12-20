package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type organizationOverviewStub struct {
	wikiWebhookOrgStub
}

func (s organizationOverviewStub) OrganizationAttention(context.Context, string) (*thunderdome.OrganizationAttention, error) {
	return &thunderdome.OrganizationAttention{}, nil
}

func (s organizationOverviewStub) OrganizationSetup(context.Context, string) (*thunderdome.OrganizationSetup, error) {
	return &thunderdome.OrganizationSetup{}, nil
}

func (s organizationOverviewStub) OrganizationSetupDismiss(context.Context, string) error {
	return nil
}

// what the Organization page shows admins is refused to everyone else
func TestOrganizationAdminOverviewRoutes(t *testing.T) {
	path := "/api/organizations/" + scopeOrgID

	tests := []struct {
		name   string
		method string
		suffix string
		role   string
		status int
	}{
		{"an admin sees what needs attention", http.MethodGet, "/needs-attention", "ADMIN", http.StatusOK},
		{"a member is refused", http.MethodGet, "/needs-attention", "MEMBER", http.StatusForbidden},
		{"a viewer is refused", http.MethodGet, "/needs-attention", "VIEWER", http.StatusForbidden},
		{"an admin sees the setup checklist", http.MethodGet, "/setup-checklist", "ADMIN", http.StatusOK},
		{"an admin dismisses it", http.MethodDelete, "/setup-checklist", "ADMIN", http.StatusOK},
		{"a member can't see it", http.MethodGet, "/setup-checklist", "MEMBER", http.StatusForbidden},
		{"a member can't dismiss it", http.MethodDelete, "/setup-checklist", "MEMBER", http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := New(Service{
				Config: &Config{OrganizationsEnabled: true},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  routeAuthStub{},
					AlertDataSvc: routeAlertStub{},
				},
				TeamServices: TeamServices{
					OrganizationDataSvc: organizationOverviewStub{wikiWebhookOrgStub{role: tt.role}},
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, path+tt.suffix, nil))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}
