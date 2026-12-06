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
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/gitlab"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// gitlabServer is a self-managed GitLab with one project in a subgroup, which has one issue
func gitlabServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer glpat-token" {
			http.Error(w, `{"message":"401 Unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch r.URL.EscapedPath() {
		case "/api/v4/user":
			_, _ = w.Write([]byte(`{"id": 5, "username": "tanuki"}`))
		case "/api/v4/projects/acme%2Fteam%2Fwidgets/issues/7":
			_, _ = w.Write([]byte(`{"id": 70, "iid": 7, "title": "Crash", "state": "opened", "description": "Crashes",
				"web_url": "http://h/acme/team/widgets/-/issues/7", "references": {"full": "acme/team/widgets#7"}}`))
		case "/api/v4/projects/acme%2Fteam%2Fwidgets/wikis":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"slug": "Sprint-4", "title": "Sprint 4"}`))
		case "/api/v4/markdown":
			_, _ = w.Write([]byte(`{"html": "<p>Crashes</p>"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func gitlabService(s *store, subscribed bool) *integration.Service {
	return &integration.Service{
		Registry: integration.NewRegistry(gitlab.Provider{}), Store: s,
		Subscriptions: subscriptions{subscribed}, SubscriptionsEnabled: true,
		HTTPClient: httpx.New(httpx.Options{}), Logger: otelzap.New(zap.NewNop()),
	}
}

func TestGitLabThroughTheService(t *testing.T) {
	server := gitlabServer(t)
	ctx := context.Background()
	actor := integration.Actor{UserID: owner}

	t.Run("a person connects with a token and no account", func(t *testing.T) {
		s := &store{}
		conn, err := gitlabService(s, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitLab, Address: server.URL, Token: "glpat-token",
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProviderGitLab, conn.Provider)
		assert.Equal(t, "glpat-token", s.secret.Token)
	})

	t.Run("a rejected token is refused", func(t *testing.T) {
		_, err := gitlabService(&store{}, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitLab, Address: server.URL, Token: "wrong",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("it needs a subscription like any other tool", func(t *testing.T) {
		_, err := gitlabService(&store{}, false).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitLab, Address: server.URL, Token: "glpat-token",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)
	})

	t.Run("a person can allow it to make wiki pages", func(t *testing.T) {
		conn, err := gitlabService(&store{}, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderGitLab, Address: server.URL, Token: "glpat-token", AllowWrite: true,
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ConnectionAccessWrite, conn.Access)
	})

	conn := thunderdome.Connection{ID: "c1", UserID: owner, Provider: thunderdome.ProviderGitLab, BaseURL: server.URL, APIURL: server.URL}
	s := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "glpat-token"}}
	service := gitlabService(s, true)

	t.Run("issues are fetched by group/subgroup/project#number", func(t *testing.T) {
		_, issues, err := service.Issues(ctx, actor, "c1", []string{"acme/team/widgets#7"})
		require.NoError(t, err)
		require.Len(t, issues, 1)
		assert.Equal(t, "acme/team/widgets", issues[0].ContainerKey)
		assert.Equal(t, "<p>Crashes</p>", issues[0].DescriptionHTML)
		assert.Equal(t, integration.UsedForPokerImport, s.used)
	})

	t.Run("nested groups are containers the service lets through", func(t *testing.T) {
		types, err := service.ProjectIssueTypes(ctx, actor, "c1", "acme/team/sub/widgets.js")
		require.NoError(t, err)
		assert.NotEmpty(t, types)

		for _, key := range []string{"../etc", "acme/", "/widgets", "acme widgets", "acme//widgets"} {
			_, err := service.ProjectIssueTypes(ctx, actor, "c1", key)
			assert.ErrorIs(t, err, thunderdome.ErrIssueInvalid, key)
		}
	})
}
