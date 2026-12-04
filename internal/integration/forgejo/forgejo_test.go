package forgejo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// serve starts an instance served from its own address
func serve(t *testing.T, routes map[string]http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, handler)
	}
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	opened, err := Provider{}.Open(thunderdome.Connection{Provider: thunderdome.ProviderForgejo, BaseURL: server.URL},
		integration.StaticToken("secret-token"), server.Client())
	require.NoError(t, err)

	return opened.(*client), server
}

func reply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

func TestEndpoints(t *testing.T) {
	tests := []struct{ name, address, api, web string }{
		{"an instance", "https://codeberg.org", "https://codeberg.org/api/v1", "https://codeberg.org"},
		{"typed with its API", "https://git.example.com:3000/api/v1/", "https://git.example.com:3000/api/v1", "https://git.example.com:3000"},
		{"under a path", "http://example.com/forge/", "http://example.com/forge/api/v1", "http://example.com/forge"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, web, err := endpoints(tt.address)
			require.NoError(t, err)
			assert.Equal(t, tt.api, api)
			assert.Equal(t, tt.web, web)
		})
	}

	_, _, err := endpoints("not an address")
	assert.ErrorIs(t, err, thunderdome.ErrConnectionAddressInvalid)
}

func TestVerify(t *testing.T) {
	t.Run("who the token is", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v1/user": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "token secret-token", r.Header.Get("Authorization"))
			reply(`{"id": 42, "login": "tea"}`)(w, r)
		}})

		account, err := c.Verify(context.Background())
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ExternalAccount{ID: "42", Name: "tea"}, account)
	})

	t.Run("a rejected token", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v1/user": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"user does not exist"}`, http.StatusUnauthorized)
		}})

		_, err := c.Verify(context.Background())
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("a rate limit", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v1/user": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "30")
			http.Error(w, `{}`, http.StatusTooManyRequests)
		}})

		_, err := c.Verify(context.Background())
		var limited *thunderdome.RateLimitedError
		require.ErrorAs(t, err, &limited)
		assert.Equal(t, "30s", limited.After.String())
	})
}

const issueJSON = `{
	"id": 1001, "number": 7, "title": " Crash on save ", "state": "open", "body": "It **crashes**",
	"html_url": "https://git.example.com/acme/widgets/issues/7", "comments": 0,
	"labels": [{"name": "kind/bug"}, {"name": "priority/high"}]
}`

func TestParseSearch(t *testing.T) {
	f, err := parseSearch("repo=acme/widgets")
	require.NoError(t, err)
	assert.Equal(t, "open", f.state)

	for _, query := range []string{
		"", "state=open", "repo=widgets", "repo=acme/widgets/x", "repo=acme/../x", "repo=acme/widgets&state=merged",
		"repo=acme/widgets&assignee=none", "repo=acme/widgets&sort=asc",
	} {
		_, err := parseSearch(query)
		var bad *thunderdome.IssueQueryError
		assert.ErrorAs(t, err, &bad, query)
	}
}

func TestSearch(t *testing.T) {
	var seen url.Values
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v1/user": reply(`{"id": 1, "login": "tea"}`),
		"/api/v1/repos/acme/widgets/issues": func(w http.ResponseWriter, r *http.Request) {
			seen = r.URL.Query()
			w.Header().Set("Link", `<https://x/issues?page=2>; rel="next"`)
			reply(`[`+issueJSON+`, {"id": 2, "number": 8, "title": "PR", "pull_request": {}}]`)(w, r)
		},
	})

	page, err := c.Search(context.Background(), "repo=acme/widgets&assignee=me&labels=bug,ui&text=crash&milestone=v1", "")
	require.NoError(t, err)
	assert.Equal(t, "issues", seen.Get("type"))
	assert.Equal(t, "tea", seen.Get("assigned_by"))
	assert.Equal(t, "bug,ui", seen.Get("labels"))
	assert.Equal(t, "crash", seen.Get("q"))
	assert.Equal(t, "v1", seen.Get("milestones"))
	assert.Equal(t, "2", page.NextCursor)
	require.Len(t, page.Issues, 1, "pull requests are left out")
	assert.Equal(t, thunderdome.ExternalIssue{
		ID: "1001", Key: "acme/widgets#7", ContainerKey: "acme/widgets", Title: "Crash on save", Type: "Bug",
		Priority: "High", URL: "https://git.example.com/acme/widgets/issues/7",
	}, page.Issues[0], "a search gives no descriptions")

	_, err = c.Search(context.Background(), "repo=acme/widgets", "x")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	_, err = c.Search(context.Background(), "repo=acme/missing", "")
	var rejected *thunderdome.IssueQueryError
	assert.ErrorAs(t, err, &rejected)
}

func TestGet(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v1/repos/acme/widgets/issues/7": reply(issueJSON),
		"/api/v1/repos/acme/widgets/issues/8": reply(`{"id": 2, "number": 8, "title": "PR", "pull_request": {}}`),
		"/api/v1/repos/acme/widgets/issues/9": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"not found"}`, http.StatusNotFound)
		},
		"/api/v1/markdown": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			// the answer is HTML itself, not JSON
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<p>It <strong>crashes</strong> <a href="/acme/widgets/issues/9">#9</a></p>`))
		},
	})

	issues, err := c.Get(context.Background(), []string{"acme/widgets#7"})
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t,
		`<p>It <strong>crashes</strong> <a href="`+c.web+`/acme/widgets/issues/9">#9</a></p>`, issues[0].DescriptionHTML)

	for _, key := range []string{"acme/widgets#9", "acme/widgets#8"} {
		_, err = c.Get(context.Background(), []string{key})
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
	}
	for _, key := range []string{"widgets#7", "acme/widgets", "acme/widgets#7/../../x", "a/b/c#1", "#7"} {
		_, err := c.Get(context.Background(), []string{key})
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
	}
}

func TestGetFallsBackToTheMarkdown(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v1/repos/acme/widgets/issues/7": reply(`{"id": 1, "number": 7, "title": "x", "body": "a <b>\nc"}`),
		"/api/v1/markdown": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"no"}`, http.StatusBadRequest)
		},
	})

	issues, err := c.Get(context.Background(), []string{"acme/widgets#7"})
	require.NoError(t, err)
	assert.Equal(t, "<p>a &lt;b&gt;<br/>c</p>", issues[0].DescriptionHTML)
}

func TestProjects(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v1/user": reply(`{"id": 42, "login": "tea"}`),
		"/api/v1/repos/search": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "wid", r.URL.Query().Get("q"))
			assert.Equal(t, "42", r.URL.Query().Get("uid"), "only the repositories the person owns or contributes to")
			reply(`{"ok": true, "data": [{"full_name": "acme/widgets", "has_issues": true}, {"full_name": "acme/off", "has_issues": false}]}`)(w, r)
		},
		"/api/v1/repos/acme/other": reply(`{"full_name": "acme/other", "has_issues": true}`),
	})

	found, err := c.Projects(context.Background(), "wid")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "acme/widgets", Name: "acme/widgets"}}, found)

	found, err = c.Projects(context.Background(), "acme/other")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "acme/other", Name: "acme/other"}}, found)

	found, err = c.Projects(context.Background(), "acme/missing")
	require.NoError(t, err)
	assert.Empty(t, found)

	_, err = c.ProjectIssueTypes(context.Background(), "a/b/c")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}

func TestContainerKeys(t *testing.T) {
	c := &client{}
	for _, key := range []string{"acme/widgets", "no-slash"} {
		assert.True(t, c.ValidContainerKey(key), key)
	}
	for _, key := range []string{"a/b/c", "../x", "acme/"} {
		assert.False(t, c.ValidContainerKey(key), key)
	}
}

func TestExport(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v1/repos/acme/widgets/issues": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "all", r.URL.Query().Get("state"))
			w.Header().Set("Link", `<https://x/issues?page=3>; rel="next"`)
			reply(`[{
				"id": 1001, "number": 7, "title": "Crash", "state": "closed", "closed_at": "2026-01-05T10:00:00Z",
				"html_url": "https://h/acme/widgets/issues/7", "labels": [{"name": "P1"}], "body": "text", "comments": 2,
				"user": {"id": 1, "login": "ann", "full_name": "Ann A"}, "assignees": [{"id": 2, "login": "bob"}],
				"milestone": {"id": 9, "title": "v1", "state": "closed", "due_on": "2026-02-01T00:00:00Z"}
			}, {"id": 2, "number": 8, "title": "PR", "pull_request": {}}]`)(w, r)
		},
		"/api/v1/repos/acme/widgets/issues/7/comments": reply(`[{"id": 2, "body": "first", "user": {"id": 1, "login": "ann"}}]`),
		"/api/v1/markdown": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("<p>rendered</p>"))
		},
	})

	page, err := c.Export(context.Background(), "acme/widgets", "2")
	require.NoError(t, err)
	assert.Equal(t, "3", page.NextCursor)
	require.Len(t, page.Items, 1, "pull requests are left out")
	item := page.Items[0]
	assert.Equal(t, "acme/widgets#7", item.Key)
	assert.Equal(t, "Closed", item.Status)
	assert.Equal(t, thunderdome.ItemCategoryDone, item.StatusCategory)
	assert.Equal(t, "High", item.Priority)
	assert.Equal(t, "<p>rendered</p>", item.DescriptionHTML)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "bob", Name: "bob"}, item.Assignee)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "ann", Name: "Ann A"}, item.Reporter)
	require.Len(t, item.Releases, 1)
	assert.True(t, item.Releases[0].Released)
	require.Len(t, item.Comments, 1)
	assert.Equal(t, 1, item.CommentsOver, "the comment that was counted but not given")

	_, err = c.Export(context.Background(), "a/b/c", "")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}

func TestFetch(t *testing.T) {
	offsite := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"), "the token never goes off the site")
		_, _ = w.Write([]byte("x"))
	}))
	t.Cleanup(offsite.Close)

	c, server := serve(t, map[string]http.HandlerFunc{
		"/attachments/a": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "token secret-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte("png"))
		},
		"/attachments/big": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("0123456789")) },
		"/attachments/moved": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, offsite.URL+"/x", http.StatusFound)
		},
		"/attachments/busy": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) },
	})
	ctx := context.Background()

	data, err := c.Fetch(ctx, server.URL+"/attachments/a", 100)
	require.NoError(t, err)
	assert.Equal(t, "png", string(data))

	_, err = c.Fetch(ctx, server.URL+"/attachments/big", 5)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
	_, err = c.Fetch(ctx, offsite.URL+"/x", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchForeign)
	_, err = c.Fetch(ctx, server.URL+"/attachments/moved", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)
	_, err = c.Fetch(ctx, server.URL+"/attachments/gone", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)

	_, err = c.Fetch(ctx, server.URL+"/attachments/busy", 100)
	require.Error(t, err)
	assert.True(t, c.IsTemporary(err))
}

func TestHTML(t *testing.T) {
	const site = "https://git.example.com"
	rendered := `<p><a href="/acme/widgets">repo</a> <img src="/attachments/abc" alt="shot"> ` +
		`<img src="https://elsewhere.test/b.png" alt="away"></p><ul><li><input type="checkbox" checked disabled> done</li></ul>`

	out := portableHTML(rendered, site)
	assert.NotContains(t, out, "<img")
	assert.Contains(t, out, `<a href="`+site+`/acme/widgets">repo</a>`)
	assert.Contains(t, out, "☑ done")

	kept, n := imagesOf(rendered, site)
	assert.Equal(t, 1, n)
	assert.Contains(t, kept, `<img src="`+site+`/attachments/abc" alt="shot"`)
	assert.NotContains(t, kept, `<img src="https://elsewhere`)
}
