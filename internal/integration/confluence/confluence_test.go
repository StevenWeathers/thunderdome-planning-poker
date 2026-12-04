package confluence

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestStorageFormat(t *testing.T) {
	done, open := true, false
	sections := []thunderdome.PageSection{
		{Heading: "Went <well>", Items: []thunderdome.PageItem{
			{Text: "Shipped & \"celebrated\"\nwith cake", Tags: []string{"team"}},
		}},
		{Heading: "Empty"},
		{Heading: "Action Items", Items: []thunderdome.PageItem{
			{Text: "Fix CI", Done: &done, Assignees: []string{"Ana", "Bo"}},
			{Text: "Write docs\x00", Done: &open},
		}},
	}

	assert.Equal(t,
		`<h2>Went &lt;well&gt;</h2><ul><li>Shipped &amp; &#34;celebrated&#34;<br />with cake <em>[team]</em></li></ul>`+
			`<h2>Empty</h2>`+
			`<h2>Action Items</h2><ac:task-list>`+
			`<ac:task><ac:task-id>1</ac:task-id><ac:task-status>complete</ac:task-status><ac:task-body>Fix CI &mdash; Ana, Bo</ac:task-body></ac:task>`+
			`<ac:task><ac:task-id>2</ac:task-id><ac:task-status>incomplete</ac:task-status><ac:task-body>Write docs</ac:task-body></ac:task>`+
			`</ac:task-list>`,
		storageFormat(sections))
}

// wiki is a Confluence that records what it is asked
type wiki struct {
	auth    string
	created map[string]any
	query   string
}

func (w *wiki) handler(t *testing.T, prefix string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+"/rest/api/user/current", func(rw http.ResponseWriter, r *http.Request) {
		w.auth = r.Header.Get("Authorization")
		if r.Header.Get("X-Atlassian-Token") != "no-check" {
			t.Error("the cross site check should be turned off")
		}
		_, _ = rw.Write([]byte(`{"accountId":"a1","displayName":"Ana"}`))
	})
	mux.HandleFunc(prefix+"/rest/api/space", func(rw http.ResponseWriter, r *http.Request) {
		_, _ = rw.Write([]byte(`{"results":[{"key":"ENG","name":"Engineering"},{"key":"~ana","name":"Ana"},{"key":"OPS","name":"Operations"}]}`))
	})
	mux.HandleFunc(prefix+"/rest/api/content/search", func(rw http.ResponseWriter, r *http.Request) {
		w.query = r.URL.Query().Get("cql")
		_, _ = rw.Write([]byte(`{"results":[{"id":"11","title":"Retros"},{"id":"12","title":"Archive"}]}`))
	})
	mux.HandleFunc(prefix+"/rest/api/content", func(rw http.ResponseWriter, r *http.Request) {
		w.created = nil
		require.NoError(t, json.NewDecoder(r.Body).Decode(&w.created))
		if w.created["title"] == "Taken" {
			rw.WriteHeader(http.StatusBadRequest)
			_, _ = rw.Write([]byte(`{"statusCode":400,"message":"A page with this title already exists"}`))
			return
		}
		_, _ = rw.Write([]byte(`{"id":"99","title":"Sprint 4","_links":{"base":"BASE","webui":"/spaces/ENG/pages/99/Sprint+4"}}`))
	})

	return mux
}

func open(t *testing.T, provider integration.Provider, address string, account string) integration.PagePublisher {
	t.Helper()
	c, err := provider.Open(
		thunderdome.Connection{BaseURL: address, Account: account}, integration.StaticToken("tok"), http.DefaultClient)
	require.NoError(t, err)
	publisher, ok := c.(integration.PagePublisher)
	require.True(t, ok)

	return publisher
}

func TestDataCenter(t *testing.T) {
	w := &wiki{}
	server := httptest.NewServer(w.handler(t, "/confluence"))
	defer server.Close()
	ctx := context.Background()
	publisher := open(t, DataCenter{}, server.URL+"/confluence/", "")

	t.Run("a personal access token is sent as a bearer", func(t *testing.T) {
		account, err := publisher.(integration.Client).Verify(ctx)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ExternalAccount{ID: "a1", Name: "Ana"}, account)
		assert.Equal(t, "Bearer tok", w.auth)
	})

	t.Run("spaces are found by key or name", func(t *testing.T) {
		spaces, err := publisher.Spaces(ctx, "oper")
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.Container{{Key: "OPS", Name: "Operations"}}, spaces)

		spaces, err = publisher.Spaces(ctx, "")
		require.NoError(t, err)
		assert.Len(t, spaces, 3)
	})

	t.Run("pages are searched by title in the space, quoted", func(t *testing.T) {
		pages, err := publisher.Pages(ctx, "ENG", `re"tro`)
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.PageParent{{ID: "11", Title: "Retros"}, {ID: "12", Title: "Archive"}}, pages)
		assert.Equal(t, `type = page AND space = "ENG" AND title ~ "re\"tro" ORDER BY title`, w.query)
	})

	t.Run("a page is made under its parent", func(t *testing.T) {
		page, err := publisher.CreatePage(ctx, thunderdome.NewPage{
			SpaceKey: "ENG", ParentID: "11", Title: "Sprint 4",
			Sections: []thunderdome.PageSection{{Heading: "Went well", Items: []thunderdome.PageItem{{Text: "CI"}}}},
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PublishedPage{
			ID: "99", Title: "Sprint 4", URL: server.URL + "/confluence/spaces/ENG/pages/99/Sprint+4",
		}, page)

		assert.Equal(t, "page", w.created["type"])
		assert.Equal(t, map[string]any{"key": "ENG"}, w.created["space"])
		assert.Equal(t, []any{map[string]any{"id": "11"}}, w.created["ancestors"])
		storage := w.created["body"].(map[string]any)["storage"].(map[string]any)
		assert.Equal(t, "storage", storage["representation"])
		assert.Equal(t, "<h2>Went well</h2><ul><li>CI</li></ul>", storage["value"])
	})

	t.Run("a page at the top of a space has no ancestors", func(t *testing.T) {
		_, err := publisher.CreatePage(ctx, thunderdome.NewPage{SpaceKey: "ENG", Title: "Sprint 5"})
		require.NoError(t, err)
		assert.NotContains(t, w.created, "ancestors")
	})

	t.Run("a refusal says why", func(t *testing.T) {
		_, err := publisher.CreatePage(ctx, thunderdome.NewPage{SpaceKey: "ENG", Title: "Taken"})
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, err, &refused)
		assert.Equal(t, "A page with this title already exists", refused.Message)
	})
}

func TestCloud(t *testing.T) {
	w := &wiki{}
	server := httptest.NewServer(w.handler(t, "/wiki"))
	defer server.Close()
	ctx := context.Background()

	for _, address := range []string{server.URL, server.URL + "/wiki/"} {
		publisher := open(t, Cloud{}, address, "ana@example.com")

		_, err := publisher.(integration.Client).Verify(ctx)
		require.NoError(t, err)
		assert.Equal(t, "Basic YW5hQGV4YW1wbGUuY29tOnRvaw==", w.auth, "the email and token sign in")

		page, err := publisher.CreatePage(ctx, thunderdome.NewPage{SpaceKey: "ENG", Title: "Sprint 4"})
		require.NoError(t, err)
		assert.Equal(t, "99", page.ID)
	}
}

func TestRefusals(t *testing.T) {
	answer := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(answer)
	}))
	defer server.Close()
	publisher := open(t, DataCenter{}, server.URL, "")

	answer = http.StatusUnauthorized
	_, err := publisher.(integration.Client).Verify(context.Background())
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)

	answer = http.StatusTooManyRequests
	_, err = publisher.CreatePage(context.Background(), thunderdome.NewPage{SpaceKey: "ENG", Title: "T"})
	var limited *thunderdome.RateLimitedError
	require.ErrorAs(t, err, &limited)
	assert.Equal(t, 30, int(limited.After.Seconds()))

	answer = http.StatusBadGateway
	_, err = publisher.CreatePage(context.Background(), thunderdome.NewPage{SpaceKey: "ENG", Title: "T"})
	require.Error(t, err)
	var refused *thunderdome.WriteRefusedError
	assert.False(t, errors.As(err, &refused), "a server error isn't known to have made nothing")
}

func TestPageURL(t *testing.T) {
	c := &client{web: "https://acme.atlassian.net/wiki"}

	assert.Equal(t, "https://acme.atlassian.net/wiki/spaces/ENG/pages/1",
		c.pageURL("1", "https://acme.atlassian.net/wiki", "/spaces/ENG/pages/1"))
	assert.Equal(t, "https://acme.atlassian.net/wiki/spaces/ENG/pages/1",
		c.pageURL("1", "https://evil.example", "/spaces/ENG/pages/1"), "only the site's own address is used")
	assert.Equal(t, "https://acme.atlassian.net/wiki/pages/viewpage.action?pageId=1", c.pageURL("1", "", ""))
}
