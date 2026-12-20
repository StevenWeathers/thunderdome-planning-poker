package integrationapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type jiraSearchStub struct {
	JiraDataSvc
	instance thunderdome.JiraInstance
	err      error
}

func (s *jiraSearchStub) GetInstanceByID(context.Context, string) (thunderdome.JiraInstance, error) {
	return s.instance, s.err
}

// a failure before Jira is searched must end the request with one error response
func TestHandleJiraStoryJQLSearchSetupFailure(t *testing.T) {
	const userID = "d8c9c1a4-6f43-4b5e-9b0e-0c6d9a1f2b11"
	const instanceID = "b3a1f6de-2b1c-4a57-8f1e-5a0f3c9e7d22"
	// a host that neither client can parse
	const badHost = "://jira"

	tests := []struct {
		name string
		stub *jiraSearchStub
	}{
		{
			name: "instance lookup fails",
			stub: &jiraSearchStub{err: errors.New("lookup failed")},
		},
		{
			name: "cloud client cannot be created",
			stub: &jiraSearchStub{instance: thunderdome.JiraInstance{UserID: userID, Host: badHost}},
		},
		{
			name: "data center client cannot be created",
			stub: &jiraSearchStub{instance: thunderdome.JiraInstance{UserID: userID, Host: badHost, JiraDataCenter: true}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop()), JiraDataSvc: tt.stub}

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"jql":"project = X"}`))
			req.SetPathValue("userId", userID)
			req.SetPathValue("instanceId", instanceID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, userID))
			res := httptest.NewRecorder()

			s.handleJiraStoryJQLSearch().ServeHTTP(res, req)

			assert.Equal(t, http.StatusInternalServerError, res.Code)
			var result web.Response
			require.NoError(t, json.Unmarshal(res.Body.Bytes(), &result))
			assert.False(t, result.Success)
		})
	}
}

func TestHandleJiraStoryJQLSearchPaging(t *testing.T) {
	const userID = "d8c9c1a4-6f43-4b5e-9b0e-0c6d9a1f2b11"
	const instanceID = "b3a1f6de-2b1c-4a57-8f1e-5a0f3c9e7d22"

	tests := []struct {
		name           string
		dataCenter     bool
		body           string
		jiraStatus     int
		jiraResponse   string
		wantSent       []string
		wantStatus     int
		wantSuccess    bool
		wantNextToken  string
		wantTotal      float64
		wantIssueCount int
	}{
		{
			name:           "cloud first page returns the next page token",
			body:           `{"jql":"project = X","maxResults":100}`,
			jiraStatus:     http.StatusOK,
			jiraResponse:   `{"issues":[{"key":"X-1"}],"nextPageToken":"page-2"}`,
			wantSent:       []string{`"maxResults":100`},
			wantStatus:     http.StatusOK,
			wantSuccess:    true,
			wantNextToken:  "page-2",
			wantIssueCount: 1,
		},
		{
			name:           "cloud later page sends the token to Jira",
			body:           `{"jql":"project = X","maxResults":100,"nextPageToken":"page-2"}`,
			jiraStatus:     http.StatusOK,
			jiraResponse:   `{"issues":[{"key":"X-2"}]}`,
			wantSent:       []string{`"nextPageToken":"page-2"`},
			wantStatus:     http.StatusOK,
			wantSuccess:    true,
			wantIssueCount: 1,
		},
		{
			name:           "data center sends the offset to Jira and returns the total",
			dataCenter:     true,
			body:           `{"jql":"project = X","startAt":100,"maxResults":100}`,
			jiraStatus:     http.StatusOK,
			jiraResponse:   `{"issues":[{"key":"X-101"}],"startAt":100,"maxResults":100,"total":101}`,
			wantSent:       []string{"startAt=100", "maxResults=100"},
			wantStatus:     http.StatusOK,
			wantSuccess:    true,
			wantTotal:      101,
			wantIssueCount: 1,
		},
		{
			name:         "cloud error is returned as a single response",
			body:         `{"jql":"project = X","maxResults":100}`,
			jiraStatus:   http.StatusBadRequest,
			jiraResponse: `{}`,
			wantStatus:   http.StatusInternalServerError,
		},
		{
			name:         "data center error is returned as a single response",
			dataCenter:   true,
			body:         `{"jql":"project = X","maxResults":100}`,
			jiraStatus:   http.StatusBadRequest,
			jiraResponse: `{}`,
			wantStatus:   http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent string
			jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				sent = r.URL.RawQuery + string(body)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.jiraStatus)
				_, _ = w.Write([]byte(tt.jiraResponse))
			}))
			defer jiraServer.Close()

			s := &Service{
				Logger: otelzap.New(zap.NewNop()),
				JiraDataSvc: &jiraSearchStub{instance: thunderdome.JiraInstance{
					UserID: userID, Host: jiraServer.URL, ClientMail: "a@example.com",
					AccessToken: "token", JiraDataCenter: tt.dataCenter,
				}},
			}

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("userId", userID)
			req.SetPathValue("instanceId", instanceID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, userID))
			res := httptest.NewRecorder()

			s.handleJiraStoryJQLSearch().ServeHTTP(res, req)

			assert.Equal(t, tt.wantStatus, res.Code)
			for _, want := range tt.wantSent {
				assert.Contains(t, sent, want)
			}

			// Unmarshal fails if the handler wrote a second response after the first
			var result struct {
				Success bool           `json:"success"`
				Data    map[string]any `json:"data"`
			}
			require.NoError(t, json.Unmarshal(res.Body.Bytes(), &result))
			assert.Equal(t, tt.wantSuccess, result.Success)
			if !tt.wantSuccess {
				return
			}

			assert.Len(t, result.Data["issues"], tt.wantIssueCount)
			assert.Equal(t, tt.wantTotal, result.Data["total"])
			token, _ := result.Data["nextPageToken"].(string)
			assert.Equal(t, tt.wantNextToken, token)
		})
	}
}

// searchJira runs a search as sessionUserID, under userID's path, with the given instance
func searchJira(s *Service, sessionUserID string, userID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"jql":"project = X","maxResults":10}`))
	req.SetPathValue("userId", userID)
	req.SetPathValue("instanceId", "b3a1f6de-2b1c-4a57-8f1e-5a0f3c9e7d22")
	req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, sessionUserID))
	res := httptest.NewRecorder()
	s.handleJiraStoryJQLSearch().ServeHTTP(res, req)
	return res
}

func jiraSearchService(host string, dataCenter bool) *Service {
	validate = validator.New()
	return &Service{
		Logger: otelzap.New(zap.NewNop()),
		JiraDataSvc: &jiraSearchStub{instance: thunderdome.JiraInstance{
			UserID: ownerUserID, Host: host, ClientMail: "a@example.com",
			AccessToken: "secret-token", JiraDataCenter: dataCenter,
		}},
	}
}

// global admins pass the route middleware for any user, but a stored token is only for its owner to use
func TestHandleJiraStoryJQLSearchRejectsAdminUsingOwnersToken(t *testing.T) {
	called := false
	jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"issues":[]}`))
	}))
	defer jiraServer.Close()

	res := searchJira(jiraSearchService(jiraServer.URL, false), otherUserID, ownerUserID)

	assert.Equal(t, http.StatusNotFound, res.Code)
	assert.False(t, called)
}

func TestHandleJiraStoryJQLSearchKeepsTokenOnItsHost(t *testing.T) {
	for name, dataCenter := range map[string]bool{"cloud": false, "data center": true} {
		t.Run(name, func(t *testing.T) {
			leaked := ""
			elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				leaked = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"issues":[]}`))
			}))
			defer elsewhere.Close()
			jiraServer := httptest.NewServer(http.RedirectHandler(elsewhere.URL, http.StatusTemporaryRedirect))
			defer jiraServer.Close()

			res := searchJira(jiraSearchService(jiraServer.URL, dataCenter), ownerUserID, ownerUserID)

			assert.Empty(t, leaked)
			assert.Equal(t, http.StatusInternalServerError, res.Code)
		})
	}
}

// what answers at the typed address must not be handed back to the browser
func TestHandleJiraStoryJQLSearchDoesNotEchoResponses(t *testing.T) {
	for name, dataCenter := range map[string]bool{"cloud": false, "data center": true} {
		t.Run(name, func(t *testing.T) {
			jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte("internal-only-content"))
			}))
			defer jiraServer.Close()

			res := searchJira(jiraSearchService(jiraServer.URL, dataCenter), ownerUserID, ownerUserID)

			assert.Equal(t, http.StatusInternalServerError, res.Code)
			assert.NotContains(t, res.Body.String(), "internal-only-content")
			assert.NotContains(t, res.Body.String(), jiraServer.URL[len("http://"):])
		})
	}
}

// Jira's explanation of a bad query is what lets someone correct it
func TestHandleJiraStoryJQLSearchExplainsBadQuery(t *testing.T) {
	jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorMessages":["The field projct does not exist."],"errors":{}}`))
	}))
	defer jiraServer.Close()

	res := searchJira(jiraSearchService(jiraServer.URL, true), ownerUserID, ownerUserID)

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	assert.Contains(t, res.Body.String(), "The field projct does not exist.")
}

func TestHandleJiraStoryJQLSearchPrivateAddresses(t *testing.T) {
	for name, dataCenter := range map[string]bool{"cloud": false, "data center": true} {
		t.Run(name, func(t *testing.T) {
			called := false
			jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
			}))
			defer jiraServer.Close()
			s := jiraSearchService(jiraServer.URL, dataCenter)
			s.Config = &Config{IntegrationsBlockPrivateAddresses: true}

			res := searchJira(s, ownerUserID, ownerUserID)

			assert.False(t, called)
			assert.Contains(t, res.Body.String(), "does not allow connecting")
		})
	}
}
