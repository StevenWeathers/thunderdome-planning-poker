package integration_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/forgejo"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// forgejoServer is an instance with one repository, which has one issue
func forgejoServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token fj-token" {
			http.Error(w, `{"message":"bad"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id": 5, "login": "tea"}`))
	})
	mux.HandleFunc("/api/v1/repos/acme/widgets/issues/7", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id": 70, "number": 7, "title": "Crash", "state": "open", "body": "Crashes",
			"html_url": "http://h/acme/widgets/issues/7"}`))
	})
	mux.HandleFunc("/api/v1/markdown", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<p>Crashes</p>"))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

func forgejoService(s *store, subscribed bool) *integration.Service {
	return &integration.Service{
		Registry: integration.NewRegistry(forgejo.Provider{}), Store: s,
		Subscriptions: subscriptions{subscribed}, SubscriptionsEnabled: true,
		HTTPClient: httpx.New(httpx.Options{}), Logger: otelzap.New(zap.NewNop()),
	}
}

func TestForgejoThroughTheService(t *testing.T) {
	server := forgejoServer(t)
	ctx := context.Background()
	actor := integration.Actor{UserID: owner}

	t.Run("a person connects with a token and no account", func(t *testing.T) {
		s := &store{}
		conn, err := forgejoService(s, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderForgejo, Address: server.URL, Token: "fj-token",
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProviderForgejo, conn.Provider)
		assert.Equal(t, "fj-token", s.secret.Token)
	})

	t.Run("a rejected token is refused", func(t *testing.T) {
		_, err := forgejoService(&store{}, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderForgejo, Address: server.URL, Token: "wrong",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("it needs a subscription, and is only read from", func(t *testing.T) {
		_, err := forgejoService(&store{}, false).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderForgejo, Address: server.URL, Token: "fj-token",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)

		_, err = forgejoService(&store{}, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderForgejo, Address: server.URL, Token: "fj-token", AllowWrite: true,
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnsupported)
	})

	conn := thunderdome.Connection{ID: "c1", UserID: owner, Provider: thunderdome.ProviderForgejo, BaseURL: server.URL, APIURL: server.URL}
	s := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "fj-token"}}
	service := forgejoService(s, true)

	t.Run("issues are fetched by owner/repo#number", func(t *testing.T) {
		_, issues, err := service.Issues(ctx, actor, "c1", []string{"acme/widgets#7"})
		require.NoError(t, err)
		require.Len(t, issues, 1)
		assert.Equal(t, "acme/widgets", issues[0].ContainerKey)
		assert.Equal(t, "<p>Crashes</p>", issues[0].DescriptionHTML)
	})
}
