package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/confluence"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func confluenceService(s *store, subscribed bool) *integration.Service {
	return &integration.Service{
		Registry: integration.NewRegistry(confluence.DataCenter{}), Store: s,
		Subscriptions: subscriptions{subscribed}, SubscriptionsEnabled: true,
		HTTPClient: httpx.New(httpx.Options{}), Logger: otelzap.New(zap.NewNop()),
	}
}

func TestConfluenceThroughTheService(t *testing.T) {
	var created map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/user/current", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer cf-token" {
			http.Error(w, `{"message":"bad"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"userKey":"k1","displayName":"Ana"}`))
	})
	mux.HandleFunc("/rest/api/space", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"results":[{"key":"ENG","name":"Engineering"}]}`))
	})
	mux.HandleFunc("/rest/api/content", func(w http.ResponseWriter, r *http.Request) {
		created = nil
		_ = json.NewDecoder(r.Body).Decode(&created)
		if created["title"] == "Taken" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"A page with this title already exists"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"7","title":"Sprint","_links":{"webui":"/spaces/ENG/pages/7"}}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	ctx := context.Background()
	actor := integration.Actor{UserID: owner}

	t.Run("a person connects with a token that can publish", func(t *testing.T) {
		s := &store{}
		conn, err := confluenceService(s, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderConfluenceDataCenter, Address: server.URL, Token: "cf-token", AllowWrite: true,
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ConnectionAccessWrite, conn.Access)
	})

	t.Run("a rejected token is refused", func(t *testing.T) {
		_, err := confluenceService(&store{}, true).Create(ctx, actor, owner, integration.NewConnection{
			Provider: thunderdome.ProviderConfluenceDataCenter, Address: server.URL, Token: "wrong",
		})
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	conn := thunderdome.Connection{
		ID: "c1", UserID: owner, Provider: thunderdome.ProviderConfluenceDataCenter, BaseURL: server.URL,
		Access: thunderdome.ConnectionAccessWrite,
	}
	s := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "cf-token"}}
	service := confluenceService(s, true)
	page := thunderdome.NewPage{
		SpaceKey: "ENG", Title: "  Sprint \n 4 ",
		Sections: []thunderdome.PageSection{{Heading: "Went well", Items: []thunderdome.PageItem{{Text: "CI"}}}},
	}

	t.Run("spaces are listed", func(t *testing.T) {
		spaces, err := service.Spaces(ctx, actor, "c1", "")
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.Container{{Key: "ENG", Name: "Engineering"}}, spaces)
	})

	t.Run("a page is published, with its title tidied", func(t *testing.T) {
		published, err := service.PublishPage(ctx, actor, "c1", page)
		require.NoError(t, err)
		assert.Equal(t, server.URL+"/spaces/ENG/pages/7", published.URL)
		assert.Equal(t, "Sprint 4", created["title"])
	})

	t.Run("the wiki's reason for a refusal is kept", func(t *testing.T) {
		taken := page
		taken.Title = "Taken"
		_, err := service.PublishPage(ctx, actor, "c1", taken)
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, err, &refused)
		assert.Equal(t, "A page with this title already exists", refused.Message)
	})

	t.Run("a connection that can only read doesn't publish", func(t *testing.T) {
		readOnly := conn
		readOnly.Access = thunderdome.ConnectionAccessRead
		_, err := confluenceService(&store{conn: readOnly, secret: s.secret}, true).PublishPage(ctx, actor, "c1", page)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionReadOnly)
	})

	t.Run("someone else's connection is not found", func(t *testing.T) {
		_, err := service.PublishPage(ctx, integration.Actor{UserID: "someone-else"}, "c1", page)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionNotFound)
	})

	t.Run("it needs a subscription", func(t *testing.T) {
		_, err := confluenceService(s, false).PublishPage(ctx, actor, "c1", page)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)
	})

	t.Run("what can't be a page is refused before the wiki is asked", func(t *testing.T) {
		created = map[string]any{"untouched": true}
		for name, bad := range map[string]thunderdome.NewPage{
			"no title":     {SpaceKey: "ENG"},
			"odd space":    {SpaceKey: `E"NG`, Title: "T"},
			"odd parent":   {SpaceKey: "ENG", Title: "T", ParentID: "1; drop"},
			"long title":   {SpaceKey: "ENG", Title: string(make([]rune, 300))},
			"many section": {SpaceKey: "ENG", Title: "T", Sections: make([]thunderdome.PageSection, 31)},
		} {
			_, err := service.PublishPage(ctx, actor, "c1", bad)
			assert.ErrorIs(t, err, thunderdome.ErrPageInvalid, name)
		}
		_, err := service.Pages(ctx, actor, "c1", `E"NG`, "")
		assert.ErrorIs(t, err, thunderdome.ErrPageInvalid)
		assert.Equal(t, map[string]any{"untouched": true}, created)
	})
}
