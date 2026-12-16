package notion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func open(t *testing.T, address string, token string, api string) (integration.Client, error) {
	t.Helper()

	return Provider{APIURL: api}.Open(thunderdome.Connection{BaseURL: address}, integration.StaticToken(token), http.DefaultClient)
}

func TestProviderIsOnlyNotion(t *testing.T) {
	descriptor := Provider{}.Descriptor()
	assert.Equal(t, "notion", descriptor.ID)
	assert.True(t, descriptor.ReadOnly)

	_, err := open(t, "https://api.notion.com/", "secret", "")
	assert.NoError(t, err)
	for _, address := range []string{"https://evil.example.com", "http://api.notion.com", "https://api.notion.com.evil.test", ""} {
		_, err := open(t, address, "secret", "")
		assert.ErrorIs(t, err, thunderdome.ErrConnectionAddressInvalid, address)
	}
}

func TestClientReads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/v1/users/me":
			_, _ = w.Write([]byte(`{"id":"bot-1","name":"Docs bot"}`))
		case "/v1/search":
			_, _ = w.Write([]byte(`{"results":[{"id":"p1","archived":false,"parent":{"type":"workspace"},` +
				`"properties":{"Name":{"type":"title","title":[{"type":"text","plain_text":"Roadmap","annotations":{}}]}}}],` +
				`"has_more":false}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client, err := open(t, "https://api.notion.com", "secret", server.URL)
	require.NoError(t, err)
	account, err := client.Verify(context.Background())
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ExternalAccount{ID: "bot-1", Name: "Docs bot"}, account)

	pages, err := client.(integration.WikiPagesReader).WikiPages(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []wikiimport.NotionPage{{ID: "p1", Title: "Roadmap"}}, pages)

	// a token Notion won't take is a connection to be made again
	wrong, err := open(t, "https://api.notion.com", "wrong", server.URL)
	require.NoError(t, err)
	_, err = wrong.Verify(context.Background())
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	_, err = wrong.(integration.WikiPagesReader).WikiPages(context.Background())
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
}
