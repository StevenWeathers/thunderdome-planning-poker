package mcpoauth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type registrationStore struct {
	thunderdome.MCPOAuthDataSvc
	stored []thunderdome.MCPOAuthClient
	err    error
}

func (s *registrationStore) CreateClient(
	_ context.Context, c thunderdome.MCPOAuthClient,
) (*thunderdome.MCPOAuthClient, error) {
	if s.err != nil {
		return nil, s.err
	}
	c.ID, c.CreatedDate = "dcr_new", time.Unix(1000, 0)
	s.stored = append(s.stored, c)
	return &c, nil
}

func TestRegister(t *testing.T) {
	const loopback = `"redirect_uris":["http://localhost:7777/oauth/callback"]`
	tests := []struct {
		name      string
		body      string
		wantError string // empty when it registers
		wantName  string
	}{
		{"loopback", `{"client_name":"Gemini CLI",` + loopback + `}`, "", "Gemini CLI"},
		{"asks for a secret, gets a public client", `{"client_name":"App","token_endpoint_auth_method":` +
			`"client_secret_post","redirect_uris":["https://app.example.com/cb"]}`, "", "App"},
		{"unnamed", `{` + loopback + `}`, "", "localhost"},
		{"long name", `{"client_name":"` + strings.Repeat("é", 200) + `",` + loopback + `}`, "",
			strings.Repeat("é", maxClientName)},
		{"not JSON", `nope`, "invalid_client_metadata", ""},
		{"too large", `{"client_name":"` + strings.Repeat("a", registrationMaxBytes) + `",` + loopback + `}`,
			"invalid_client_metadata", ""},
		{"no redirects", `{}`, "invalid_redirect_uri", ""},
		{"too many redirects", `{"redirect_uris":[` + strings.Repeat(`"https://a.example/cb",`, 5) +
			`"https://a.example/cb"]}`, "invalid_redirect_uri", ""},
		{"plain HTTP elsewhere", `{"redirect_uris":["http://app.example.com/cb"]}`, "invalid_redirect_uri", ""},
		{"custom scheme", `{"redirect_uris":["myapp://cb"]}`, "invalid_redirect_uri", ""},
		{"long redirect", `{"redirect_uris":["https://a.example/` + strings.Repeat("a", registrationMaxURIBytes) +
			`"]}`, "invalid_redirect_uri", ""},
		{"only client credentials", `{"grant_types":["client_credentials"],` + loopback + `}`,
			"invalid_client_metadata", ""},
		{"implicit only", `{"response_types":["token"],` + loopback + `}`, "invalid_client_metadata", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &registrationStore{}
			server := &Server{config: Config{Data: store}}
			rec := httptest.NewRecorder()

			server.Register(rec, httptest.NewRequest(http.MethodPost, RegisterPath, strings.NewReader(tt.body)))

			body := map[string]any{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			if tt.wantError != "" {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.Equal(t, tt.wantError, body["error"])
				assert.Empty(t, store.stored)
				return
			}
			require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
			assert.Equal(t, "dcr_new", body["client_id"])
			assert.Equal(t, "none", body["token_endpoint_auth_method"])
			assert.NotContains(t, body, "client_secret")
			require.Len(t, store.stored, 1)
			assert.Equal(t, tt.wantName, store.stored[0].Name)
		})
	}

	t.Run("a failure to store is reported", func(t *testing.T) {
		var reported error
		server := &Server{config: Config{
			Data:    &registrationStore{err: errors.New("database gone")},
			OnError: func(_ context.Context, err error) { reported = err },
		}}
		rec := httptest.NewRecorder()

		server.Register(rec, httptest.NewRequest(http.MethodPost, RegisterPath, strings.NewReader(`{`+loopback+`}`)))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.NotContains(t, rec.Body.String(), "database gone")
		assert.Error(t, reported)
	})
}
