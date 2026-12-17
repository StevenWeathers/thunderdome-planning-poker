package mcpoauth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
)

func TestValidClientID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{"https://claude.ai/oauth/mcp-oauth-client-metadata", true},
		{"https://chatgpt.com/oauth/client.json", true},
		{"http://app.example.com/client.json", false},
		{"https://app.example.com", false},
		{"https://app.example.com/", false},
		{"https://user@app.example.com/client.json", false},
		{"https://app.example.com/client.json#fragment", false},
		{"https://app.example.com/a/../client.json", false},
		{"https://app.example.com/" + strings.Repeat("a", maxClientIDBytes), false},
		{"not a url", false},
	}
	for _, tt := range tests {
		t.Run(tt.id[:min(len(tt.id), 60)], func(t *testing.T) {
			assert.Equal(t, tt.want, validClientID(tt.id))
		})
	}
}

func TestParseClient(t *testing.T) {
	const id = "https://app.example.com/client.json"
	const redirect = `"redirect_uris":["https://app.example.com/callback"]`

	tests := []struct {
		name     string
		document string
		wantName string // empty when the document is refused
	}{
		{"public client", `{"client_id":"` + id + `","client_name":"App","token_endpoint_auth_method":"none",` +
			redirect + `}`, "App"},
		{"prefers a key but can do without", `{"client_id":"` + id + `","client_name":"ChatGPT",` +
			`"token_endpoint_auth_method":"private_key_jwt",` +
			`"token_endpoint_auth_methods_supported":["none","private_key_jwt"],` + redirect + `}`, "ChatGPT"},
		{"unnamed", `{"client_id":"` + id + `",` + redirect + `}`, "app.example.com"},
		{"long name", `{"client_id":"` + id + `","client_name":"` + strings.Repeat("é", 200) + `",` + redirect + `}`,
			strings.Repeat("é", maxClientName)},
		{"only a key", `{"client_id":"` + id + `","token_endpoint_auth_method":"private_key_jwt",` + redirect + `}`, ""},
		{"another client's ID", `{"client_id":"https://claude.ai/x",` + redirect + `}`, ""},
		{"no redirects", `{"client_id":"` + id + `"}`, ""},
		{"only unsafe redirects", `{"client_id":"` + id + `","redirect_uris":["http://app.example.com/cb",` +
			`"javascript:alert(1)","https://app.example.com/cb#x"]}`, ""},
		{"not JSON", `<html>`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseClient(id, []byte(tt.document))
			if tt.wantName == "" {
				assert.ErrorIs(t, err, errInvalidClient)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantName, got.name)
			assert.Equal(t, []string{"https://app.example.com/callback"}, got.redirectURIs)
		})
	}
}

func TestMetadataClientRefusesPrivateAddresses(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("a loopback address was reached")
	}))
	defer server.Close()

	documents := &clientDocuments{http: newMetadataClient()}
	_, err := documents.get(t.Context(), server.URL+"/client.json")

	assert.ErrorIs(t, err, httpx.ErrAddressNotAllowed)
}

func TestRedirectAllowed(t *testing.T) {
	registered := []string{
		"https://app.example.com/callback", "http://localhost/callback", "http://127.0.0.1:8000/oauth?x=1",
	}
	tests := []struct {
		uri  string
		want bool
	}{
		{"https://app.example.com/callback", true},
		{"http://localhost/callback", true},
		{"http://localhost:51234/callback", true},
		{"http://127.0.0.1:9/oauth?x=1", true},
		{"https://app.example.com:8443/callback", false},
		{"http://localhost:51234/other", false},
		{"http://localhost:51234/callback?y=2", false},
		{"https://localhost:51234/callback", false},
		{"http://127.0.0.1:51234/callback", false},
		{"http://[::1]:51234/callback", false},
		{"http://user@localhost:51234/callback", false},
		{"http://localhost:51234/callback#x", false},
		{"http://localhost.example.com/callback", false},
	}
	for _, tt := range tests {
		t.Run(tt.uri, func(t *testing.T) {
			assert.Equal(t, tt.want, redirectAllowed(registered, tt.uri))
		})
	}
}
