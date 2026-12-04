package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/linear"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// linearServer is a Linear with one issue
func linearServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "lin_api_token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"message":"no","extensions":{"code":"AUTHENTICATION_ERROR"}}]}`))
			return
		}
		var asked struct{ Query string }
		_ = json.NewDecoder(r.Body).Decode(&asked)
		switch {
		case strings.Contains(asked.Query, "viewer"):
			_, _ = w.Write([]byte(`{"data": {"viewer": {"id": "u1", "name": "Ann", "displayName": "ann"}}}`))
		case strings.Contains(asked.Query, "issue(id"):
			_, _ = w.Write([]byte(`{"data": {"issue": {"id": "a0000000-0000-4000-8000-000000000001", "identifier": "ENG-7",
				"title": "Crash", "url": "https://linear.app/a/issue/ENG-7", "team": {"key": "ENG"}, "description": "Crashes"}}}`))
		default:
			http.Error(w, "unexpected", http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func linearService(s *store, subscribed bool, server *httptest.Server) *integration.Service {
	return &integration.Service{
		Registry: integration.NewRegistry(linear.Provider{APIURL: server.URL}), Store: s,
		Subscriptions: subscriptions{subscribed}, SubscriptionsEnabled: true,
		HTTPClient: httpx.New(httpx.Options{}), Logger: otelzap.New(zap.NewNop()),
	}
}

func TestLinearThroughTheService(t *testing.T) {
	server := linearServer(t)
	ctx := context.Background()
	actor := integration.Actor{UserID: owner}
	address := "https://linear.app"

	t.Run("a person connects with a key and no account, and may allow updates", func(t *testing.T) {
		s := &store{}
		conn, err := linearService(s, true, server).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderLinear, Address: address, Token: "lin_api_token", AllowWrite: true,
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProviderLinear, conn.Provider)
		assert.Equal(t, thunderdome.ConnectionAccessWrite, conn.Access)
		assert.Equal(t, "lin_api_token", s.secret.Token)
	})

	t.Run("a rejected key is refused", func(t *testing.T) {
		_, err := linearService(&store{}, true, server).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderLinear, Address: address, Token: "wrong",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("another site is refused, so the key can't be sent there", func(t *testing.T) {
		s := &store{}
		_, err := linearService(s, true, server).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderLinear, Address: "https://example.com", Token: "lin_api_token",
		})
		require.Error(t, err)
		assert.Empty(t, s.secret.Token, "nothing is kept")
	})

	t.Run("it needs a subscription like any other tool", func(t *testing.T) {
		_, err := linearService(&store{}, false, server).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderLinear, Address: address, Token: "lin_api_token",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)
	})

	conn := thunderdome.Connection{ID: "c1", UserID: owner, Provider: thunderdome.ProviderLinear, BaseURL: address, APIURL: address}
	s := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "lin_api_token"}}
	service := linearService(s, true, server)

	t.Run("issues are fetched by key", func(t *testing.T) {
		_, issues, err := service.Issues(ctx, actor, "c1", []string{"ENG-7"})
		require.NoError(t, err)
		require.Len(t, issues, 1)
		assert.Equal(t, "ENG", issues[0].ContainerKey)
		assert.Equal(t, "<p>Crashes</p>", issues[0].DescriptionHTML)
	})

	t.Run("a team is a container the service lets through", func(t *testing.T) {
		types, err := service.ProjectIssueTypes(ctx, actor, "c1", "ENG")
		require.NoError(t, err)
		assert.NotEmpty(t, types)
	})
}
