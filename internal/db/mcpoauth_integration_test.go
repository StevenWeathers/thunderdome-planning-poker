package db_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	mcpoauthdb "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestMCPOAuthFlow drives the authorization server against the database, as an app would
func TestMCPOAuthFlow(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	const issuer = "https://thunderdome.example.com/td"
	const resource = issuer + "/api/mcp"
	const redirectURI = "https://app.example.com/callback"
	const verifier = "0123456789012345678901234567890123456789012345678901234567890123"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	var documents *httptest.Server
	documents = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"client_id": documents.URL + r.URL.Path, "client_name": "Test App",
			"redirect_uris": []string{redirectURI}, "token_endpoint_auth_method": "none",
		})
	}))
	defer documents.Close()
	clientID := documents.URL + "/client.json"

	server, err := mcpoauth.New(mcpoauth.Config{
		Issuer: issuer, Resource: resource, Secret: "test secret",
		Data: &mcpoauthdb.Service{DB: d.DB, Logger: d.Logger}, HTTPClient: documents.Client(),
	})
	require.NoError(t, err)

	authorize := func(t *testing.T, change func(url.Values)) *httptest.ResponseRecorder {
		t.Helper()
		query := url.Values{
			"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirectURI}, "state": {"xyz"},
			"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {resource},
		}
		if change != nil {
			change(query)
		}
		rec := httptest.NewRecorder()
		server.Authorize(rec, httptest.NewRequest(http.MethodGet, "/oauth2/authorize?"+query.Encode(), nil))
		return rec
	}
	post := func(t *testing.T, handler http.HandlerFunc, form url.Values) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		handler(rec, req)
		body := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body
	}
	// consent starts a request and approves it, returning its code
	consent := func(t *testing.T, userID string) string {
		t.Helper()
		rec := authorize(t, nil)
		require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())
		location := rec.Header().Get("Location")
		require.True(t, strings.HasPrefix(location, issuer+"/authorize-app/"), location)
		redirect, err := server.Approve(ctx, location[strings.LastIndex(location, "/")+1:], userID, "")
		require.NoError(t, err)
		u, err := url.Parse(redirect)
		require.NoError(t, err)
		assert.Equal(t, "app.example.com", u.Host)
		assert.Equal(t, "xyz", u.Query().Get("state"))
		assert.Equal(t, issuer, u.Query().Get("iss"))
		return u.Query().Get("code")
	}
	codeForm := func(code string) url.Values {
		return url.Values{
			"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {code},
			"redirect_uri": {redirectURI}, "code_verifier": {verifier}, "resource": {resource},
		}
	}
	connect := func(t *testing.T, userID string) (string, string) {
		t.Helper()
		status, body := post(t, server.Token, codeForm(consent(t, userID)))
		require.Equal(t, http.StatusOK, status, body)
		assert.Equal(t, "Bearer", body["token_type"])
		assert.NotContains(t, body, "id_token")
		return body["access_token"].(string), body["refresh_token"].(string)
	}
	refresh := func(t *testing.T, token string) (int, map[string]any) {
		t.Helper()
		return post(t, server.Token, url.Values{
			"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {token},
		})
	}
	works := func(token string) bool {
		_, err := server.User(ctx, token)
		return err == nil
	}

	t.Run("authorization request checks", func(t *testing.T) {
		tests := []struct {
			name      string
			change    func(url.Values)
			wantError string // sent to the redirect URI, empty when it isn't redirected
		}{
			{"unregistered redirect", func(q url.Values) { q.Set("redirect_uri", redirectURI+"/other") }, ""},
			{"client id not a document address", func(q url.Values) { q.Set("client_id", "http://app.example.com/c") }, ""},
			{"no PKCE", func(q url.Values) { q.Del("code_challenge") }, "invalid_request"},
			{"plain PKCE", func(q url.Values) { q.Set("code_challenge_method", "plain") }, "invalid_request"},
			{"another resource", func(q url.Values) { q.Set("resource", issuer+"/api") }, "invalid_target"},
			{"implicit flow", func(q url.Values) { q.Set("response_type", "token") }, "unauthorized_client"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rec := authorize(t, tt.change)
				if tt.wantError == "" {
					assert.Equal(t, http.StatusBadRequest, rec.Code)
					assert.Empty(t, rec.Header().Get("Location"))
					return
				}
				require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())
				u, err := url.Parse(rec.Header().Get("Location"))
				require.NoError(t, err)
				assert.Equal(t, "app.example.com", u.Host)
				got := u.Query()
				if u.Fragment != "" {
					got, err = url.ParseQuery(u.Fragment)
					require.NoError(t, err)
				}
				assert.Equal(t, tt.wantError, got.Get("error"))
				assert.Equal(t, issuer, got.Get("iss"))
			})
		}
	})

	t.Run("codes are exchanged once and with their verifier", func(t *testing.T) {
		code := consent(t, insertAccount(t, d, "code@example.com"))
		wrong := codeForm(code)
		wrong.Set("code_verifier", strings.Repeat("a", 64))
		status, _ := post(t, server.Token, wrong)
		assert.Equal(t, http.StatusBadRequest, status)

		status, body := post(t, server.Token, codeForm(code))
		require.Equal(t, http.StatusOK, status, body)
		status, body = post(t, server.Token, codeForm(code))
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Equal(t, "invalid_grant", body["error"])
	})

	t.Run("refresh tokens rotate, and reuse ends the connection", func(t *testing.T) {
		userID := insertAccount(t, d, "rotate@example.com")
		access, first := connect(t, userID)
		got, err := server.User(ctx, access)
		require.NoError(t, err)
		assert.Equal(t, userID, got.ID)

		status, body := refresh(t, first)
		require.Equal(t, http.StatusOK, status, body)
		second := body["refresh_token"].(string)
		assert.NotEqual(t, first, second)
		newAccess := body["access_token"].(string)
		assert.True(t, works(newAccess))

		status, body = refresh(t, first)
		assert.Equal(t, http.StatusBadRequest, status, body)
		assert.False(t, works(newAccess))
		status, _ = refresh(t, second)
		assert.Equal(t, http.StatusBadRequest, status)
	})

	t.Run("revocation", func(t *testing.T) {
		userID := insertAccount(t, d, "revoke@example.com")
		access, refreshToken := connect(t, userID)

		status, _ := post(t, server.Revoke, url.Values{"client_id": {clientID}, "token": {access}})
		assert.Equal(t, http.StatusOK, status)
		assert.False(t, works(access))

		status, body := refresh(t, refreshToken)
		require.Equal(t, http.StatusOK, status, body)
		status, _ = post(t, server.Revoke, url.Values{
			"client_id": {clientID}, "token": {body["refresh_token"].(string)}, "token_type_hint": {"refresh_token"},
		})
		assert.Equal(t, http.StatusOK, status)
		assert.False(t, works(body["access_token"].(string)))
		status, _ = post(t, server.Revoke, url.Values{"client_id": {clientID}, "token": {"unknown"}})
		assert.Equal(t, http.StatusOK, status)
	})

	t.Run("tokens aren't stored as they are", func(t *testing.T) {
		_, refreshToken := connect(t, insertAccount(t, d, "hashed@example.com"))
		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.mcp_oauth_token WHERE hash = $1`, refreshToken).Scan(&count))
		assert.Zero(t, count)
	})

	t.Run("disabling a user ends their tokens for good", func(t *testing.T) {
		userID := insertAccount(t, d, "disabled@example.com")
		access, refreshToken := connect(t, userID)
		users := &user.Service{DB: d.DB, Logger: d.Logger}
		require.NoError(t, users.DisableUser(ctx, userID))
		require.NoError(t, users.EnableUser(ctx, userID))
		assert.False(t, works(access))
		status, _ := refresh(t, refreshToken)
		assert.Equal(t, http.StatusBadRequest, status)
	})

	t.Run("a password reset ends tokens", func(t *testing.T) {
		email := "reset@example.com"
		access, _ := connect(t, insertAccount(t, d, email))
		auths := &auth.Service{DB: d.DB, Logger: d.Logger}
		resetID, _, err := auths.UserResetRequest(ctx, email)
		require.NoError(t, err)
		_, _, err = auths.UserResetPassword(ctx, resetID, "a new password")
		require.NoError(t, err)
		assert.False(t, works(access))
	})

	t.Run("deleting a user ends their tokens", func(t *testing.T) {
		userID := insertAccount(t, d, "deleted@example.com")
		access, _ := connect(t, userID)
		_, err := d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, userID)
		require.NoError(t, err)
		assert.False(t, works(access))
	})

	t.Run("a denied request can't be approved", func(t *testing.T) {
		location := authorize(t, nil).Header().Get("Location")
		requestID := location[strings.LastIndex(location, "/")+1:]
		redirect, err := server.Deny(ctx, requestID)
		require.NoError(t, err)
		assert.Contains(t, redirect, "error=access_denied")
		assert.Contains(t, redirect, "state=xyz")
		assert.Contains(t, redirect, "iss=")
		_, err = server.Approve(ctx, requestID, insertAccount(t, d, "denied@example.com"), "")
		assert.True(t, mcpoauth.IsNotFound(err))
	})

	t.Run("a person sees and disconnects only their own apps", func(t *testing.T) {
		data := &mcpoauthdb.Service{DB: d.DB, Logger: d.Logger}
		userID := insertAccount(t, d, "apps@example.com")
		otherID := insertAccount(t, d, "other@example.com")
		access, refreshToken := connect(t, userID)
		kept, _ := connect(t, userID)

		apps, err := data.ListConnections(ctx, userID)
		require.NoError(t, err)
		require.Len(t, apps, 2)
		assert.Equal(t, "Test App", apps[0].ClientName)
		assert.Equal(t, redirectURI, apps[0].RedirectURI)
		others, err := data.ListConnections(ctx, otherID)
		require.NoError(t, err)
		assert.Empty(t, others)

		// the older of the two is the first that was connected
		first := apps[1].ID
		assert.ErrorIs(t, data.Disconnect(ctx, otherID, first), thunderdome.ErrMCPOAuthNotFound)
		assert.True(t, works(access))

		require.NoError(t, data.Disconnect(ctx, userID, first))
		assert.False(t, works(access))
		status, _ := refresh(t, refreshToken)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.True(t, works(kept))
		apps, err = data.ListConnections(ctx, userID)
		require.NoError(t, err)
		assert.Len(t, apps, 1)
		assert.ErrorIs(t, data.Disconnect(ctx, userID, first), thunderdome.ErrMCPOAuthNotFound)
	})

	t.Run("using a token records when the app was last used", func(t *testing.T) {
		data := &mcpoauthdb.Service{DB: d.DB, Logger: d.Logger}
		userID := insertAccount(t, d, "lastused@example.com")
		access, _ := connect(t, userID)
		_, err := d.DB.Exec(
			`UPDATE thunderdome.mcp_oauth_grant SET last_used_date = NOW() - INTERVAL '1 day' WHERE user_id = $1`, userID)
		require.NoError(t, err)

		require.True(t, works(access))

		apps, err := data.ListConnections(ctx, userID)
		require.NoError(t, err)
		require.Len(t, apps, 1)
		assert.WithinDuration(t, time.Now(), apps[0].LastUsedDate, time.Minute)
	})

	t.Run("expired tokens are refused", func(t *testing.T) {
		access, refreshToken := connect(t, insertAccount(t, d, "expired@example.com"))
		_, err := d.DB.Exec(`UPDATE thunderdome.mcp_oauth_token SET expire_date = NOW() - INTERVAL '1 second'`)
		require.NoError(t, err)
		assert.False(t, works(access))
		status, _ := refresh(t, refreshToken)
		assert.Equal(t, http.StatusBadRequest, status)
		// nor listed, though they are only deleted later
		var expiredUser string
		require.NoError(t, d.DB.QueryRow(
			`SELECT id FROM thunderdome.users WHERE email = 'expired@example.com'`).Scan(&expiredUser))
		apps, err := (&mcpoauthdb.Service{DB: d.DB, Logger: d.Logger}).ListConnections(ctx, expiredUser)
		require.NoError(t, err)
		assert.Empty(t, apps)
	})
}

// TestMCPOAuthRegisteredClient drives an app that registers itself and listens on a loopback port
func TestMCPOAuthRegisteredClient(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	data := &mcpoauthdb.Service{DB: d.DB, Logger: d.Logger}
	const issuer = "https://thunderdome.example.com"
	const verifier = "0123456789012345678901234567890123456789012345678901234567890123"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	server, err := mcpoauth.New(mcpoauth.Config{
		Issuer: issuer, Resource: issuer + "/api/mcp", Secret: "test secret", Data: data,
	})
	require.NoError(t, err)

	register := func(t *testing.T) string {
		t.Helper()
		rec := httptest.NewRecorder()
		server.Register(rec, httptest.NewRequest(http.MethodPost, mcpoauth.RegisterPath, strings.NewReader(
			`{"client_name":"CLI","redirect_uris":["http://localhost:1111/oauth/callback"]}`)))
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		body := map[string]any{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		return body["client_id"].(string)
	}
	token := func(form url.Values) (int, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		server.Token(rec, req)
		body := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body
	}
	authorize := func(clientID string, redirectURI string) *httptest.ResponseRecorder {
		query := url.Values{
			"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirectURI},
			"code_challenge": {challenge}, "code_challenge_method": {"S256"},
		}
		rec := httptest.NewRecorder()
		server.Authorize(rec, httptest.NewRequest(http.MethodGet, "/oauth2/authorize?"+query.Encode(), nil))
		return rec
	}
	exists := func(t *testing.T, clientID string) bool {
		t.Helper()
		_, err := data.GetClient(ctx, clientID)
		if errors.Is(err, thunderdome.ErrMCPOAuthNotFound) {
			return false
		}
		require.NoError(t, err)
		return true
	}
	age := func(t *testing.T, clientID string, column string, days int) {
		t.Helper()
		_, err := d.DB.Exec(`UPDATE thunderdome.mcp_oauth_client SET `+column+
			` = NOW() - make_interval(days => $2) WHERE id = $1`, clientID, days)
		require.NoError(t, err)
	}

	clientID := register(t)
	var accessToken string

	t.Run("connects on another loopback port", func(t *testing.T) {
		userID := insertAccount(t, d, "cli@example.com")
		const redirectURI = "http://localhost:52000/oauth/callback"
		rec := authorize(clientID, redirectURI)
		require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())
		location := rec.Header().Get("Location")
		redirect, err := server.Approve(ctx, location[strings.LastIndex(location, "/")+1:], userID, "")
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(redirect, redirectURI+"?"), redirect)
		u, err := url.Parse(redirect)
		require.NoError(t, err)

		status, body := token(url.Values{
			"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {u.Query().Get("code")},
			"redirect_uri": {redirectURI}, "code_verifier": {verifier},
		})
		require.Equal(t, http.StatusOK, status, body)
		status, body = token(url.Values{
			"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {body["refresh_token"].(string)},
		})
		require.Equal(t, http.StatusOK, status, body)
		accessToken = body["access_token"].(string)
		_, err = server.User(ctx, accessToken)
		assert.NoError(t, err)
	})

	t.Run("another path or host is refused without redirecting", func(t *testing.T) {
		for _, uri := range []string{"http://localhost:52000/other", "http://127.0.0.1:52000/oauth/callback"} {
			rec := authorize(clientID, uri)
			assert.Equal(t, http.StatusBadRequest, rec.Code, uri)
			assert.Empty(t, rec.Header().Get("Location"), uri)
		}
	})

	t.Run("only unused apps are removed", func(t *testing.T) {
		neverUsed, recent := register(t), register(t)
		age(t, neverUsed, "created_date", 2)
		age(t, clientID, "created_date", 200)
		register(t) // which is when the unused are removed

		assert.False(t, exists(t, neverUsed))
		assert.True(t, exists(t, recent))
		assert.True(t, exists(t, clientID), "it is connected")

		age(t, clientID, "used_date", 100)
		register(t)
		assert.True(t, exists(t, clientID), "idle, but still connected")

		_, err := d.DB.Exec(`DELETE FROM thunderdome.mcp_oauth_grant WHERE client_id = $1`, clientID)
		require.NoError(t, err)
		age(t, clientID, "used_date", 30)
		register(t)
		assert.True(t, exists(t, clientID), "disconnected not long ago")

		age(t, clientID, "used_date", 100)
		register(t)
		assert.False(t, exists(t, clientID))
	})
}
