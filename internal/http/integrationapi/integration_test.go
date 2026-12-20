package integrationapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type integrationStub struct {
	IntegrationSvc
	err      error
	input    integration.NewConnection
	actor    integration.Actor
	rejected string
	used     string
}

func (s *integrationStub) Create(_ context.Context, actor integration.Actor, ownerID string, input integration.NewConnection,
) (thunderdome.Connection, error) {
	s.actor, s.input = actor, input
	return thunderdome.Connection{ID: childID, UserID: ownerID, APIURL: "https://internal"}, s.err
}

func (s *integrationStub) Rejected(_ context.Context, connectionID string) { s.rejected = connectionID }

func (s *integrationStub) Used(_ context.Context, connectionID string, _ string) {
	s.used = connectionID
}

func createConnection(stub *integrationStub, body string) *httptest.ResponseRecorder {
	validate = validator.New()
	s := &Service{IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop())}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.SetPathValue("userId", ownerUserID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
	res := httptest.NewRecorder()
	s.handleCreateUserConnection()(res, req.WithContext(ctx))

	return res
}

func TestHandleCreateUserConnection(t *testing.T) {
	const body = `{"provider":"jira_cloud","address":"https://a.atlassian.net","account":"a@example.com",
		"token":"secret-token","expiresAt":"2027-03-01"}`

	stub := &integrationStub{}
	res := createConnection(stub, body)

	assert.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, ownerUserID, stub.actor.UserID)
	assert.False(t, stub.actor.IsAdmin)
	assert.Equal(t, "secret-token", stub.input.Token)
	assert.Equal(t, time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), *stub.input.ExpiresAt)
	assert.NotContains(t, res.Body.String(), "secret-token")
	assert.NotContains(t, res.Body.String(), "https://internal")

	tests := []struct {
		name   string
		err    error
		body   string
		status int
		code   string
	}{
		{name: "rejected by the tool", err: thunderdome.ErrConnectionUnauthorized, body: body,
			status: http.StatusBadRequest, code: "CONNECTION_UNAUTHORIZED"},
		{name: "no subscription", err: thunderdome.ErrConnectionSubscriptionNeeded, body: body,
			status: http.StatusForbidden, code: "REQUIRES_SUBSCRIBED_USER"},
		{name: "storage failure is not described", err: errors.New("database detail"), body: body,
			status: http.StatusInternalServerError, code: "Internal error."},
		{name: "a bad date", body: `{"provider":"jira_cloud","address":"x","token":"secret-token","expiresAt":"soon"}`,
			status: http.StatusBadRequest, code: "CONNECTION_INVALID"},
		{name: "not JSON", body: `secret-token`, status: http.StatusBadRequest, code: "CONNECTION_INVALID"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := createConnection(&integrationStub{err: tt.err}, tt.body)

			assert.Equal(t, tt.status, res.Code)
			var result web.Response
			assert.NoError(t, json.Unmarshal(res.Body.Bytes(), &result))
			assert.Equal(t, tt.code, result.Error)
			assert.NotContains(t, res.Body.String(), "secret-token")
			assert.NotContains(t, res.Body.String(), "database detail")
		})
	}
}

func TestSignedInOnly(t *testing.T) {
	s := &Service{Logger: otelzap.New(zap.NewNop())}
	next := s.Guard.SignedInOnly(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })

	for name, tt := range map[string]struct {
		apiKey any
		status int
	}{
		"signed in":        {apiKey: false, status: http.StatusNoContent},
		"an API key":       {apiKey: true, status: http.StatusForbidden},
		"outside userOnly": {apiKey: nil, status: http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyAPIKeyAuth, tt.apiKey))
			res := httptest.NewRecorder()

			next(res, req)

			assert.Equal(t, tt.status, res.Code)
		})
	}
}

// the jira-instances search keeps the connection's status up to date and respects it
func TestJiraSearchAndConnectionStatus(t *testing.T) {
	status := http.StatusOK
	calls := 0
	jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"issues":[]}`))
	}))
	defer jiraServer.Close()

	for _, dataCenter := range []bool{false, true} {
		stub := &integrationStub{}
		s := jiraSearchService(jiraServer.URL, dataCenter)
		s.IntegrationSvc = stub

		status = http.StatusOK
		searchJira(s, ownerUserID, ownerUserID)
		assert.NotEmpty(t, stub.used)
		assert.Empty(t, stub.rejected)

		status = http.StatusUnauthorized
		res := searchJira(s, ownerUserID, ownerUserID)
		assert.NotEmpty(t, stub.rejected)
		assert.Contains(t, res.Body.String(), "replace it on your profile")
	}

	// a connection waiting to be reconnected isn't called again
	calls = 0
	s := jiraSearchService(jiraServer.URL, false)
	s.JiraDataSvc.(*jiraSearchStub).instance.Status = thunderdome.ConnectionStatusReconnect
	res := searchJira(s, ownerUserID, ownerUserID)
	assert.Zero(t, calls)
	assert.Contains(t, res.Body.String(), "replace it on your profile")
}
