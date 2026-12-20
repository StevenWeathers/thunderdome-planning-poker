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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectWebhookStub struct {
	WorkItemDataSvc
	err       error
	created   []string
	updated   []bool
	deleted   string
	pinged    string
	redeliver string
	limit     int
}

func (s *projectWebhookStub) ListProjectWebhooks(context.Context, string) ([]*thunderdome.ProjectWebhook, error) {
	return []*thunderdome.ProjectWebhook{{ID: "w1", URL: "https://example.com/hook"}}, s.err
}

func (s *projectWebhookStub) CreateProjectWebhook(_ context.Context, _ string, _ string, url string, _ []string,
) (*thunderdome.ProjectWebhook, error) {
	s.created = append(s.created, url)
	return &thunderdome.ProjectWebhook{ID: "w1", URL: url, Secret: "whsec_x"}, s.err
}

func (s *projectWebhookStub) UpdateProjectWebhook(_ context.Context, _ string, _ string, url string, _ []string,
	active bool,
) (*thunderdome.ProjectWebhook, error) {
	s.updated = append(s.updated, active)
	return &thunderdome.ProjectWebhook{ID: "w1", URL: url, Active: active}, s.err
}

func (s *projectWebhookStub) DeleteProjectWebhook(_ context.Context, _ string, id string) error {
	s.deleted = id
	return s.err
}

func (s *projectWebhookStub) RotateProjectWebhookSecret(context.Context, string, string,
) (*thunderdome.ProjectWebhook, error) {
	return &thunderdome.ProjectWebhook{ID: "w1", Secret: "whsec_new"}, s.err
}

func (s *projectWebhookStub) PingProjectWebhook(_ context.Context, _ string, id string) error {
	s.pinged = id
	return s.err
}

func (s *projectWebhookStub) ListWebhookDeliveries(_ context.Context, _ string, _ string, limit int, _ int,
) ([]*thunderdome.WebhookDelivery, int, error) {
	s.limit = limit
	return []*thunderdome.WebhookDelivery{{ID: "d1"}}, 1, s.err
}

func (s *projectWebhookStub) RedeliverWebhook(_ context.Context, _ string, _ string, id string) error {
	s.redeliver = id
	return s.err
}

func projectWebhookHandler(role string, enabled bool, subscriptions bool, subscribed bool,
	stub *projectWebhookStub,
) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true, FeatureProjectWebhooks: enabled, SubscriptionsEnabled: subscriptions},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			SubscriptionDataSvc: imageSubscriptionStub{subscribed: subscribed},
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  codeLinkProjectStub{role: role},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestProjectWebhookRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/outbound-webhooks"
	hook := base + "/" + scopeLookupID
	body := `{"url":" https://example.com/hook ","events":["item.created"]}`

	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		role          string
		enabled       bool
		subscriptions bool
		subscribed    bool
		status        int
	}{
		{"admin lists", http.MethodGet, base, "", "ADMIN", true, false, false, http.StatusOK},
		{"admin creates", http.MethodPost, base, body, "ADMIN", true, false, false, http.StatusOK},
		{"admin updates", http.MethodPut, hook, body, "ADMIN", true, false, false, http.StatusOK},
		{"admin deletes", http.MethodDelete, hook, "", "ADMIN", true, false, false, http.StatusOK},
		{"admin rotates", http.MethodPost, hook + "/secret", "", "ADMIN", true, false, false, http.StatusOK},
		{"admin pings", http.MethodPost, hook + "/ping", "", "ADMIN", true, false, false, http.StatusOK},
		{"admin reads deliveries", http.MethodGet, hook + "/deliveries", "", "ADMIN", true, false, false, http.StatusOK},
		{"admin redelivers", http.MethodPost, hook + "/deliveries/" + scopeLookupID + "/redeliver", "", "ADMIN", true,
			false, false, http.StatusOK},
		{"a member can't list", http.MethodGet, base, "", "MEMBER", true, false, false, http.StatusForbidden},
		{"a member can't create", http.MethodPost, base, body, "MEMBER", true, false, false, http.StatusForbidden},
		{"an outsider can't list", http.MethodGet, base, "", "", true, false, false, http.StatusForbidden},
		{"not set up", http.MethodGet, base, "", "ADMIN", false, false, false, http.StatusNotFound},
		{"an unsubscribed project can't create", http.MethodPost, base, body, "ADMIN", true, true, false,
			http.StatusForbidden},
		{"a subscribed project creates", http.MethodPost, base, body, "ADMIN", true, true, true, http.StatusOK},
		{"an unsubscribed project can't ping", http.MethodPost, hook + "/ping", "", "ADMIN", true, true, false,
			http.StatusForbidden},
		{"an unsubscribed project can't redeliver", http.MethodPost, hook + "/deliveries/" + scopeLookupID + "/redeliver",
			"", "ADMIN", true, true, false, http.StatusForbidden},
		{"an unsubscribed project can still list", http.MethodGet, base, "", "ADMIN", true, true, false, http.StatusOK},
		{"an unsubscribed project can still delete", http.MethodDelete, hook, "", "ADMIN", true, true, false,
			http.StatusOK},
		{"a bad ID", http.MethodDelete, base + "/nope", "", "ADMIN", true, false, false, http.StatusBadRequest},
		{"bad JSON", http.MethodPost, base, "{", "ADMIN", true, false, false, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &projectWebhookStub{}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			projectWebhookHandler(tt.role, tt.enabled, tt.subscriptions, tt.subscribed, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}

func TestProjectWebhookCreate(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/outbound-webhooks"

	t.Run("the address is trimmed and the secret returned once", func(t *testing.T) {
		stub := &projectWebhookStub{}
		req := httptest.NewRequest(http.MethodPost, base,
			strings.NewReader(`{"url":"  https://example.com/hook ","events":["item.created"]}`))
		rec := httptest.NewRecorder()
		projectWebhookHandler("ADMIN", true, false, false, stub).ServeHTTP(rec, req)

		assert.Equal(t, []string{"https://example.com/hook"}, stub.created)
		assert.Contains(t, rec.Body.String(), "whsec_x")
	})

	t.Run("what the data layer refuses is answered", func(t *testing.T) {
		tests := []struct {
			err    error
			status int
		}{
			{thunderdome.ErrWebhookInvalid, http.StatusBadRequest},
			{thunderdome.ErrWebhookLimitReached, http.StatusConflict},
			{thunderdome.ErrWebhookNotFound, http.StatusNotFound},
		}
		for _, tt := range tests {
			stub := &projectWebhookStub{err: tt.err}
			req := httptest.NewRequest(http.MethodPost, base, strings.NewReader(`{"url":"x","events":[]}`))
			rec := httptest.NewRecorder()
			projectWebhookHandler("ADMIN", true, false, false, stub).ServeHTTP(rec, req)
			assert.Equal(t, tt.status, rec.Code, tt.err.Error())
			assert.Contains(t, rec.Body.String(), tt.err.Error())
		}
	})

	t.Run("turning one off needs no subscription, on does", func(t *testing.T) {
		hook := base + "/" + scopeLookupID
		stub := &projectWebhookStub{}
		off := httptest.NewRequest(http.MethodPut, hook,
			strings.NewReader(`{"url":"https://example.com/hook","events":["item.created"],"active":false}`))
		rec := httptest.NewRecorder()
		projectWebhookHandler("ADMIN", true, true, false, stub).ServeHTTP(rec, off)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, []bool{false}, stub.updated)

		on := httptest.NewRequest(http.MethodPut, hook,
			strings.NewReader(`{"url":"https://example.com/hook","events":["item.created"],"active":true}`))
		rec = httptest.NewRecorder()
		projectWebhookHandler("ADMIN", true, true, false, stub).ServeHTTP(rec, on)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Equal(t, []bool{false}, stub.updated)
	})

	t.Run("a page of deliveries is limited", func(t *testing.T) {
		stub := &projectWebhookStub{}
		req := httptest.NewRequest(http.MethodGet, base+"/"+scopeLookupID+"/deliveries?limit=500", nil)
		rec := httptest.NewRecorder()
		projectWebhookHandler("ADMIN", true, false, false, stub).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, web.WebhookDeliveriesMaxLimit, stub.limit)
	})
}
