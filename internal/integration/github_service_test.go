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
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/github"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// githubServer is a GitHub Enterprise Server with one repository, which has one issue
func githubServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ghp_token" {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id": 5, "login": "octocat"}`))
	})
	mux.HandleFunc("/api/v3/repos/acme/widgets/issues/7", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id": 70, "number": 7, "title": "Crash", "state": "open", "html_url": "http://h/acme/widgets/issues/7",
			"repository_url": "http://h/api/v3/repos/acme/widgets", "body_html": "<p>Crashes</p>"}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

func githubService(s *store, subscribed bool) *integration.Service {
	return &integration.Service{
		Registry: integration.NewRegistry(github.Provider{}), Store: s,
		Subscriptions: subscriptions{subscribed}, SubscriptionsEnabled: true,
		HTTPClient: httpx.New(httpx.Options{}), Logger: otelzap.New(zap.NewNop()),
	}
}

func TestGitHubThroughTheService(t *testing.T) {
	server := githubServer(t)
	ctx := context.Background()
	actor := integration.Actor{UserID: owner}

	t.Run("a person connects with a token and no account", func(t *testing.T) {
		s := &store{}
		conn, err := githubService(s, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitHub, Address: server.URL, Token: "ghp_token",
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProviderGitHub, conn.Provider)
		assert.Equal(t, server.URL, conn.BaseURL)
		assert.Equal(t, "ghp_token", s.secret.Token)
	})

	t.Run("a rejected token is refused", func(t *testing.T) {
		_, err := githubService(&store{}, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitHub, Address: server.URL, Token: "wrong",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("it needs a subscription like any other tool", func(t *testing.T) {
		_, err := githubService(&store{}, false).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitHub, Address: server.URL, Token: "ghp_token",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)
	})

	t.Run("it is only read from, so updates can't be allowed", func(t *testing.T) {
		s := &store{}
		_, err := githubService(s, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitHub, Address: server.URL, Token: "ghp_token", AllowWrite: true,
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnsupported)

		existing := thunderdome.Connection{ID: "c1", UserID: owner, Provider: thunderdome.ProviderGitHub, BaseURL: server.URL}
		_, err = githubService(&store{conn: existing}, true).SetAllowWrite(ctx, actor, "c1", true)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnsupported)
	})

	conn := thunderdome.Connection{ID: "c1", UserID: owner, Provider: thunderdome.ProviderGitHub, BaseURL: server.URL, APIURL: server.URL}
	s := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "ghp_token"}}
	service := githubService(s, true)

	t.Run("issues are fetched by owner/repo#number", func(t *testing.T) {
		_, issues, err := service.Issues(ctx, actor, "c1", []string{"acme/widgets#7"})
		require.NoError(t, err)
		require.Len(t, issues, 1)
		assert.Equal(t, "acme/widgets", issues[0].ContainerKey)
		assert.Equal(t, "<p>Crashes</p>", issues[0].DescriptionHTML)
		assert.Equal(t, integration.UsedForPokerImport, s.used)
	})

	t.Run("a repository is a container the service lets through", func(t *testing.T) {
		types, err := service.ProjectIssueTypes(ctx, actor, "c1", "acme/widgets.js")
		require.NoError(t, err)
		assert.NotEmpty(t, types)

		for _, key := range []string{"../etc", "acme/widgets/extra", "acme/", "/widgets", "acme widgets"} {
			_, err := service.ProjectIssueTypes(ctx, actor, "c1", key)
			assert.ErrorIs(t, err, thunderdome.ErrIssueInvalid, key)
		}
	})
}
