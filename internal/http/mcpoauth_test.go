package http

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	oauthTestIssuer   = "https://thunderdome.example.com/td"
	oauthTestRedirect = "https://app.example.com/callback"
	oauthTestUserID   = "d7f5e8a2-9c1b-4f3e-8a6d-2b4c6e8f0a12"
	oauthTestRequest  = "0b8f3b1c-6a2e-4d5f-9e7a-1c3b5d7f9a11"
)

// oauthSessionCookie signs the test person in to the app
type oauthSessionCookie struct{ routeCookieStub }

func (oauthSessionCookie) ValidateSessionCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "session", nil
}

// noCookie is a request from something other than the signed in app
type noCookie struct{ routeCookieStub }

func (noCookie) ValidateSessionCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "", errors.New("COOKIE_NOT_FOUND")
}

func (noCookie) ValidateUserCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "", errors.New("COOKIE_NOT_FOUND")
}

type oauthAuthStub struct {
	AuthDataSvc
	user thunderdome.User
}

func (s oauthAuthStub) GetSessionUserByID(context.Context, string) (*thunderdome.User, error) {
	return &s.user, nil
}

// oauthStoreStub keeps one request and the last tokens issued
type oauthStoreStub struct {
	thunderdome.MCPOAuthDataSvc
	user          thunderdome.User
	request       thunderdome.MCPOAuthRequest
	code          string
	accessTokenID string
	disconnected  bool
}

func (s *oauthStoreStub) CreateRequest(_ context.Context, r thunderdome.MCPOAuthRequest) (string, error) {
	r.ID = oauthTestRequest
	s.request = r
	return r.ID, nil
}

func (s *oauthStoreStub) GetRequest(_ context.Context, id string) (*thunderdome.MCPOAuthRequest, error) {
	if id != s.request.ID || s.request.UserID != "" {
		return nil, thunderdome.ErrMCPOAuthNotFound
	}
	r := s.request
	return &r, nil
}

func (s *oauthStoreStub) ApproveRequest(
	_ context.Context, _ string, userID string, _ string,
) (*thunderdome.MCPOAuthRequest, error) {
	s.request.UserID = userID
	r := s.request
	return &r, nil
}

func (s *oauthStoreStub) SaveCode(_ context.Context, _ string, code string) error {
	s.code = code
	return nil
}

func (s *oauthStoreStub) GetRequestByCode(_ context.Context, code string) (*thunderdome.MCPOAuthRequest, error) {
	if code != s.code {
		return nil, thunderdome.ErrMCPOAuthNotFound
	}
	r := s.request
	return &r, nil
}

func (s *oauthStoreStub) CreateGrant(_ context.Context, _ string, accessTokenID string, _ string) error {
	s.accessTokenID = accessTokenID
	return nil
}

func (s *oauthStoreStub) GetAccessTokenUser(_ context.Context, id string, userID string) (*thunderdome.User, error) {
	if id != s.accessTokenID || userID != s.user.ID {
		return nil, thunderdome.ErrMCPOAuthNotFound
	}
	u := s.user
	return &u, nil
}

// the connected app of the test person
const oauthTestApp = "5c1d9e3a-7b2f-4a6c-8d0e-9f1a2b3c4d5e"

func (s *oauthStoreStub) ListConnections(_ context.Context, userID string) ([]*thunderdome.MCPOAuthConnection, error) {
	if userID != s.user.ID {
		return []*thunderdome.MCPOAuthConnection{}, nil
	}
	return []*thunderdome.MCPOAuthConnection{{ID: oauthTestApp, ClientName: "Test App"}}, nil
}

func (s *oauthStoreStub) Disconnect(_ context.Context, userID string, id string) error {
	if userID != s.user.ID || id != oauthTestApp {
		return thunderdome.ErrMCPOAuthNotFound
	}
	s.disconnected = true
	return nil
}

type oauthTest struct {
	handler http.Handler
	store   *oauthStoreStub
}

func newOAuthTest(t *testing.T, user thunderdome.User, change func(*Config)) oauthTest {
	t.Helper()
	var documents *httptest.Server
	documents = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"client_id": documents.URL + r.URL.Path, "client_name": "Test App",
			"redirect_uris": []string{oauthTestRedirect},
		})
	}))
	t.Cleanup(documents.Close)

	config := Config{
		FeatureProject: true, FeatureMCP: true, FeatureMCPOAuth: true, ExternalAPIEnabled: true, SecureProtocol: true,
		AppDomain: "thunderdome.example.com", PathPrefix: "/td", MCPOAuthSecret: "test secret",
	}
	if change != nil {
		change(&config)
	}
	store := &oauthStoreStub{user: user}
	handler := New(Service{
		Config:             &config,
		Logger:             otelzap.New(zap.NewNop()),
		Cookie:             oauthSessionCookie{},
		mcpOAuthHTTPClient: documents.Client(),
		AccountServices: AccountServices{
			AuthDataSvc:         oauthAuthStub{user: user},
			AlertDataSvc:        routeAlertStub{},
			ApiKeyDataSvc:       mcpAPIKeyStub{user: user},
			SubscriptionDataSvc: mcpSubscriptionStub{},
			UserDataSvc:         mcpUserStub{user: user},
			MCPOAuthDataSvc:     store,
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  routeProjectStub{member: true},
			WorkItemDataSvc: &mcpItemStub{},
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler

	test := oauthTest{handler: handler, store: store}
	store.request.ClientID = documents.URL + "/client.json"

	return test
}

func (o oauthTest) serve(method string, target string, body io.Reader, header http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, body)
	for name, values := range header {
		req.Header[name] = values
	}
	rec := httptest.NewRecorder()
	o.handler.ServeHTTP(rec, req)

	return rec
}

// connect signs an app in as the test person and returns its access token
func (o oauthTest) connect(t *testing.T) string {
	t.Helper()
	const verifier = "0123456789012345678901234567890123456789012345678901234567890123"
	sum := sha256.Sum256([]byte(verifier))
	clientID := o.store.request.ClientID

	authorize := o.serve(http.MethodGet, "/td/oauth2/authorize?"+url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {oauthTestRedirect}, "state": {"xyz"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
	}.Encode(), nil, nil)
	require.Equal(t, http.StatusFound, authorize.Code, authorize.Body.String())
	require.Equal(t, oauthTestIssuer+"/authorize-app/"+oauthTestRequest, authorize.Header().Get("Location"))

	approve := o.serve(http.MethodPost, "/td/api/oauth-requests/"+oauthTestRequest+"/approve", nil, nil)
	require.Equal(t, http.StatusOK, approve.Code, approve.Body.String())
	var approved struct {
		Data mcpOAuthRedirectResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(approve.Body.Bytes(), &approved))
	redirect, err := url.Parse(approved.Data.RedirectURL)
	require.NoError(t, err)

	token := o.serve(http.MethodPost, "/td/oauth2/token", strings.NewReader(url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {redirect.Query().Get("code")},
		"redirect_uri": {oauthTestRedirect}, "code_verifier": {verifier},
	}.Encode()), http.Header{"Content-Type": {"application/x-www-form-urlencoded"}})
	require.Equal(t, http.StatusOK, token.Code, token.Body.String())
	var issued struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	require.NoError(t, json.Unmarshal(token.Body.Bytes(), &issued))
	assert.InDelta(t, thunderdome.MCPOAuthAccessTokenTTL.Seconds(), issued.ExpiresIn, 2)

	return issued.AccessToken
}

func registeredOAuthUser() thunderdome.User {
	return thunderdome.User{ID: oauthTestUserID, Type: thunderdome.RegisteredUserType, Verified: true}
}

func bearer(token string) http.Header {
	return http.Header{"Authorization": {"Bearer " + token}, "Content-Type": {"application/json"}}
}

func TestMCPOAuthDiscovery(t *testing.T) {
	o := newOAuthTest(t, registeredOAuthUser(), nil)

	for _, path := range []string{
		"/.well-known/oauth-protected-resource/td/api/mcp", "/.well-known/oauth-protected-resource",
		"/td/.well-known/oauth-protected-resource",
	} {
		t.Run(path, func(t *testing.T) {
			// the Host header must have no say in the addresses
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Host = "evil.example.com"
			rec := httptest.NewRecorder()
			o.handler.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)
			var doc map[string]any
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
			assert.Equal(t, oauthTestIssuer+"/api/mcp", doc["resource"])
			assert.Equal(t, []any{oauthTestIssuer}, doc["authorization_servers"])
		})
	}
	for _, path := range []string{
		"/.well-known/oauth-authorization-server/td", "/td/.well-known/oauth-authorization-server",
	} {
		t.Run(path, func(t *testing.T) {
			rec := o.serve(http.MethodGet, path, nil, nil)
			require.Equal(t, http.StatusOK, rec.Code)
			var doc map[string]any
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
			assert.Equal(t, oauthTestIssuer, doc["issuer"])
			assert.Equal(t, oauthTestIssuer+"/oauth2/token", doc["token_endpoint"])
			assert.Equal(t, []any{"S256"}, doc["code_challenge_methods_supported"])
			assert.Equal(t, true, doc["client_id_metadata_document_supported"])
			assert.Equal(t, true, doc["authorization_response_iss_parameter_supported"])
		})
	}
}

func TestMCPOAuthChallenge(t *testing.T) {
	o := newOAuthTest(t, registeredOAuthUser(), nil)
	challenge := `Bearer resource_metadata="` + oauthTestIssuer + `/.well-known/oauth-protected-resource", scope="mcp"`

	tests := []struct {
		name   string
		header http.Header
		want   string
	}{
		{"no credentials", nil, challenge},
		{"a bad token", bearer("nonsense"), challenge + `, error="invalid_token"`},
		{"a bad API key", http.Header{"X-Api-Key": {"nonsense"}}, challenge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := o.serve(http.MethodPost, "/td/api/mcp", strings.NewReader("{}"), tt.header)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Equal(t, tt.want, rec.Header().Get("WWW-Authenticate"))
		})
	}
}

func TestMCPOAuthToken(t *testing.T) {
	o := newOAuthTest(t, registeredOAuthUser(), nil)
	token := o.connect(t)

	t.Run("calls tools as the person", func(t *testing.T) {
		server := httptest.NewServer(o.handler)
		defer server.Close()
		session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(),
			&mcp.StreamableClientTransport{
				Endpoint:             server.URL + "/td/api/mcp",
				HTTPClient:           &http.Client{Transport: bearerTransport{token: token}},
				DisableStandaloneSSE: true,
				MaxRetries:           -1,
			}, nil)
		require.NoError(t, err)
		defer session.Close()

		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "list_work_items", Arguments: map[string]any{"projectId": scopeProjectID},
		})
		require.NoError(t, err)
		text := result.Content[0].(*mcp.TextContent).Text
		assert.False(t, result.IsError, text)
		assert.Contains(t, text, "Fix login")
	})

	t.Run("is refused by the REST API", func(t *testing.T) {
		o := newOAuthTest(t, registeredOAuthUser(), nil)
		token := o.connect(t)
		// without the session cookie the consent used
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/td/api/users/"+oauthTestUserID+"/projects", nil)
		req.Header = bearer(token)
		anonymous := New(Service{
			Config: &Config{FeatureProject: true, ExternalAPIEnabled: true, PathPrefix: "/td"},
			Logger: otelzap.New(zap.NewNop()),
			Cookie: noCookie{},
			AccountServices: AccountServices{
				AuthDataSvc:         routeAuthStub{},
				AlertDataSvc:        routeAlertStub{},
				SubscriptionDataSvc: mcpSubscriptionStub{},
			},
			SessionServices: SessionServices{
				PokerDataSvc:      routePokerStub{},
				RetroDataSvc:      routeRetroStub{},
				StoryboardDataSvc: routeStoryboardStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
		anonymous.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

type bearerTransport struct{ token string }

func (t bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+t.token)

	return http.DefaultTransport.RoundTrip(r)
}

// TestMCPOAuthTokenFollowsTheRules checks a token stops working when its person no longer may use it
func TestMCPOAuthTokenFollowsTheRules(t *testing.T) {
	o := newOAuthTest(t, registeredOAuthUser(), func(c *Config) { c.ExternalAPIVerifyRequired = true })
	token := o.connect(t)
	o.store.user.Verified = false

	rec := o.serve(http.MethodPost, "/td/api/mcp", strings.NewReader("{}"), bearer(token))
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Contains(t, rec.Body.String(), "REQUIRES_VERIFIED_USER")
}

func TestMCPOAuthConsentRules(t *testing.T) {
	tests := []struct {
		name   string
		user   thunderdome.User
		config func(*Config)
		want   string
	}{
		{"guest", thunderdome.User{ID: oauthTestUserID, Type: thunderdome.GuestUserType}, nil, "REGISTERED_USER"},
		{"admin", thunderdome.User{ID: oauthTestUserID, Type: thunderdome.AdminUserType}, nil, "ADMIN_NOT_ALLOWED"},
		{"unverified", thunderdome.User{ID: oauthTestUserID, Type: thunderdome.RegisteredUserType},
			func(c *Config) { c.ExternalAPIVerifyRequired = true }, "REQUIRES_VERIFIED_USER"},
		{"no subscription", registeredOAuthUser(),
			func(c *Config) { c.SubscriptionsEnabled = true }, "REQUIRES_SUBSCRIBED_USER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newOAuthTest(t, tt.user, tt.config)
			o.store.request.ID = oauthTestRequest

			rec := o.serve(http.MethodPost, "/td/api/oauth-requests/"+oauthTestRequest+"/approve", nil, nil)
			assert.Equal(t, http.StatusForbidden, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.want)
			assert.Empty(t, o.store.request.UserID)
		})
	}

	t.Run("an API key can't consent", func(t *testing.T) {
		o := newOAuthTest(t, registeredOAuthUser(), nil)
		o.store.request.ID = oauthTestRequest

		rec := o.serve(http.MethodPost, "/td/api/oauth-requests/"+oauthTestRequest+"/approve", nil,
			http.Header{"X-Api-Key": {mcpTestKey}})
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Empty(t, o.store.request.UserID)
	})
}

func TestMCPOAuthIsOffByDefault(t *testing.T) {
	o := newOAuthTest(t, registeredOAuthUser(), func(c *Config) { c.FeatureMCPOAuth = false })

	rec := o.serve(http.MethodGet, "/td/oauth2/authorize", nil, nil)
	assert.NotEqual(t, http.StatusFound, rec.Code)
	rec = o.serve(http.MethodPost, "/td/api/mcp", strings.NewReader("{}"), bearer("nonsense"))
	assert.Empty(t, rec.Header().Get("WWW-Authenticate"))
	rec = o.serve(http.MethodGet, "/.well-known/oauth-authorization-server/td", nil, nil)
	assert.NotContains(t, rec.Body.String(), "authorization_endpoint")
}

func TestMCPOAuthApps(t *testing.T) {
	const otherUserID = "1a2b3c4d-5e6f-4a1b-9c2d-3e4f5a6b7c8d"
	admin := thunderdome.User{ID: otherUserID, Type: thunderdome.AdminUserType, Verified: true}
	own := "/td/api/oauth-apps"
	theirs := "/td/api/admin/users/" + oauthTestUserID + "/oauth-apps"

	tests := []struct {
		name             string
		user             thunderdome.User
		method           string
		path             string
		header           http.Header
		wantStatus       int
		wantDisconnected bool
	}{
		{"lists their own", registeredOAuthUser(), http.MethodGet, own, nil, http.StatusOK, false},
		{"disconnects their own", registeredOAuthUser(), http.MethodDelete, own + "/" + oauthTestApp, nil,
			http.StatusOK, true},
		{"an app that isn't theirs", registeredOAuthUser(), http.MethodDelete, own + "/" + otherUserID, nil,
			http.StatusNotFound, false},
		{"a bad ID", registeredOAuthUser(), http.MethodDelete, own + "/nope", nil, http.StatusBadRequest, false},
		{"not with an API key", registeredOAuthUser(), http.MethodGet, own,
			http.Header{"X-Api-Key": {mcpTestKey}}, http.StatusForbidden, false},
		{"a user isn't an admin", registeredOAuthUser(), http.MethodDelete, theirs + "/" + oauthTestApp, nil,
			http.StatusForbidden, false},
		{"a guest has none", thunderdome.User{ID: oauthTestUserID, Type: thunderdome.GuestUserType}, http.MethodGet,
			own, nil, http.StatusForbidden, false},
		{"an admin lists a user's", admin, http.MethodGet, theirs, nil, http.StatusOK, false},
		{"an admin's own route doesn't reach a user's app", admin, http.MethodDelete, own + "/" + oauthTestApp, nil,
			http.StatusNotFound, false},
		{"an admin disconnects a user's", admin, http.MethodDelete, theirs + "/" + oauthTestApp, nil,
			http.StatusOK, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newOAuthTest(t, tt.user, nil)
			// the app belongs to the test person, whoever is asking
			o.store.user = registeredOAuthUser()

			rec := o.serve(tt.method, tt.path, nil, tt.header)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantDisconnected, o.store.disconnected)
		})
	}
}

func TestMCPOAuthRegistrationRoute(t *testing.T) {
	o := newOAuthTest(t, registeredOAuthUser(), nil)

	rec := o.serve(http.MethodGet, "/td/.well-known/oauth-authorization-server", nil, nil)
	assert.Contains(t, rec.Body.String(), `"registration_endpoint":"https://thunderdome.example.com/td/oauth2/register"`)

	// an app has no session, so its bad request is answered by registration itself
	rec = o.serve(http.MethodPost, "/td/oauth2/register", nil, nil)
	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "invalid_client_metadata")
}

type mcpOAuthRedirectResponse struct {
	RedirectURL string `json:"redirectUrl"`
}
