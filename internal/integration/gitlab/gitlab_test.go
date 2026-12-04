package gitlab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// serve starts a self-managed GitLab, which answers by the escaped path of a request as project paths are in them
func serve(t *testing.T, routes map[string]http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, ok := routes[r.URL.EscapedPath()]
		if !ok {
			http.Error(w, `{"message":"404 Not Found"}`, http.StatusNotFound)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	opened, err := Provider{}.Open(thunderdome.Connection{Provider: thunderdome.ProviderGitLab, BaseURL: server.URL},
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
		{"gitlab.com", "https://gitlab.com", "https://gitlab.com/api/v4", "https://gitlab.com"},
		{"gitlab.com typed with its API", "https://gitlab.com/api/v4/", "https://gitlab.com/api/v4", "https://gitlab.com"},
		{"self-managed", "https://git.example.com", "https://git.example.com/api/v4", "https://git.example.com"},
		{"self-managed typed with its API", "https://git.example.com:8443/api/v4", "https://git.example.com:8443/api/v4", "https://git.example.com:8443"},
		{"self-managed under a path", "http://example.com/gitlab/", "http://example.com/gitlab/api/v4", "http://example.com/gitlab"},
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
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v4/user": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer secret-token", r.Header.Get("Authorization"))
			assert.NotEmpty(t, r.Header.Get("User-Agent"))
			reply(`{"id": 42, "username": "tanuki"}`)(w, r)
		}})

		account, err := c.Verify(context.Background())
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ExternalAccount{ID: "42", Name: "tanuki"}, account)
	})

	t.Run("a rejected token", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v4/user": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"401 Unauthorized"}`, http.StatusUnauthorized)
		}})

		_, err := c.Verify(context.Background())
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("a rate limit", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v4/user": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "30")
			http.Error(w, `{"message":"Retry later"}`, http.StatusTooManyRequests)
		}})

		_, err := c.Verify(context.Background())
		var limited *thunderdome.RateLimitedError
		require.ErrorAs(t, err, &limited)
		assert.Equal(t, "30s", limited.After.String())
	})

	t.Run("a refusal for lacking access is not a rate limit", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v4/user": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"403 Forbidden"}`, http.StatusForbidden)
		}})

		_, err := c.Verify(context.Background())
		var limited *thunderdome.RateLimitedError
		require.Error(t, err)
		assert.NotErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
		assert.False(t, errors.As(err, &limited))
	})
}

const issueJSON = `{
	"id": 1001, "iid": 7, "project_id": 5, "title": " Crash on save ", "state": "opened", "issue_type": "incident",
	"web_url": "https://git.example.com/acme/team/widgets/-/issues/7",
	"references": {"full": "acme/team/widgets#7"},
	"labels": ["bug", "priority::2"], "description": "It **crashes**", "user_notes_count": 0
}`

func TestParseSearch(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		f, err := parseSearch("project=acme/team/widgets")
		require.NoError(t, err)
		assert.Equal(t, "opened", f.state)
		assert.Equal(t, "created_at", f.sort)
	})

	rejected := []string{
		"", "state=opened", "project=acme/widgets&group=acme", "project=widgets", "project=acme/../x",
		"project=acme/widgets&state=merged", "project=acme/widgets&assignee=bob", "project=acme/widgets&sort=weight",
		"project=acme/widgets&scope=all", "group=a b",
	}
	for _, query := range rejected {
		_, err := parseSearch(query)
		var bad *thunderdome.IssueQueryError
		assert.ErrorAs(t, err, &bad, query)
	}

	t.Run("a group may be one name", func(t *testing.T) {
		_, err := parseSearch("group=acme")
		assert.NoError(t, err)
	})
}

func TestSearch(t *testing.T) {
	var seen url.Values
	c, _ := serve(t, map[string]http.HandlerFunc{"/api/v4/projects/acme%2Fteam%2Fwidgets/issues": func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.Query()
		w.Header().Set("X-Next-Page", "2")
		reply(`[`+issueJSON+`]`)(w, r)
	}})

	page, err := c.Search(context.Background(), "project=acme/team/widgets&assignee=none&labels=bug,ui&text=crash", "")
	require.NoError(t, err)
	assert.Equal(t, "None", seen.Get("assignee_id"))
	assert.Equal(t, "bug,ui", seen.Get("labels"))
	assert.Equal(t, "crash", seen.Get("search"))
	assert.Equal(t, "opened", seen.Get("state"))
	assert.Equal(t, "1", seen.Get("page"))
	assert.Equal(t, "2", page.NextCursor)
	require.Len(t, page.Issues, 1)
	assert.Equal(t, thunderdome.ExternalIssue{
		ID: "1001", Key: "acme/team/widgets#7", ContainerKey: "acme/team/widgets", Title: "Crash on save",
		Type: "Incident", Priority: "High", URL: "https://git.example.com/acme/team/widgets/-/issues/7",
	}, page.Issues[0], "a search gives no descriptions")

	_, err = c.Search(context.Background(), "project=acme/team/widgets&assignee=me", "2")
	require.NoError(t, err)
	assert.Equal(t, "assigned_to_me", seen.Get("scope"))
	assert.Equal(t, "2", seen.Get("page"))

	t.Run("a project that isn't there", func(t *testing.T) {
		_, err := c.Search(context.Background(), "project=acme/missing", "")
		var rejected *thunderdome.IssueQueryError
		assert.ErrorAs(t, err, &rejected)
	})
	t.Run("a cursor that isn't a page", func(t *testing.T) {
		_, err := c.Search(context.Background(), "project=acme/team/widgets", "x")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
}

func TestSearchAGroup(t *testing.T) {
	called := false
	c, _ := serve(t, map[string]http.HandlerFunc{"/api/v4/groups/acme%2Fteam/issues": func(w http.ResponseWriter, r *http.Request) {
		called = true
		reply(`[]`)(w, r)
	}})

	page, err := c.Search(context.Background(), "group=acme/team&state=all", "")
	require.NoError(t, err)
	assert.True(t, called)
	assert.Empty(t, page.Issues)
	assert.Empty(t, page.NextCursor)
}

func TestGet(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects/acme%2Fteam%2Fwidgets/issues/7": reply(issueJSON),
		"/api/v4/projects/acme%2Fteam%2Fwidgets/issues/9": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"404 Not found"}`, http.StatusNotFound)
		},
		"/api/v4/markdown": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			reply(`{"html": "<p>It <strong>crashes</strong> <a href=\"/acme/team/widgets/-/issues/9\">#9</a></p>"}`)(w, r)
		},
	})

	t.Run("with a rendered description", func(t *testing.T) {
		issues, err := c.Get(context.Background(), []string{"acme/team/widgets#7"})
		require.NoError(t, err)
		require.Len(t, issues, 1)
		assert.Equal(t, "acme/team/widgets#7", issues[0].Key)
		assert.Equal(t,
			`<p>It <strong>crashes</strong> <a href="`+c.web+`/acme/team/widgets/-/issues/9">#9</a></p>`,
			issues[0].DescriptionHTML)
	})
	t.Run("an issue that isn't there", func(t *testing.T) {
		_, err := c.Get(context.Background(), []string{"acme/team/widgets#7", "acme/team/widgets#9"})
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
	t.Run("what isn't a key", func(t *testing.T) {
		for _, key := range []string{"widgets#7", "acme/widgets", "acme/widgets#7/../../x", "acme/widgets#", "#7", "../x/y#1"} {
			_, err := c.Get(context.Background(), []string{key})
			assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
		}
	})
}

func TestGetFallsBackToTheMarkdown(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects/acme%2Fwidgets/issues/7": reply(`{"id": 1, "iid": 7, "title": "x", "description": "a <b>\nc"}`),
		"/api/v4/markdown": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"400 Bad request"}`, http.StatusBadRequest)
		},
	})

	issues, err := c.Get(context.Background(), []string{"acme/widgets#7"})
	require.NoError(t, err)
	assert.Equal(t, "<p>a &lt;b&gt;<br/>c</p>", issues[0].DescriptionHTML)
	assert.Equal(t, "acme/widgets#7", issues[0].Key)
}

func TestProjects(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "wid", r.URL.Query().Get("search"))
			assert.Equal(t, "true", r.URL.Query().Get("membership"))
			reply(`[{"path_with_namespace": "acme/team/widgets", "issues_enabled": true}]`)(w, r)
		},
		"/api/v4/projects/acme%2Fother": reply(`{"path_with_namespace": "acme/other", "issues_enabled": true}`),
		"/api/v4/projects/acme%2Foff":   reply(`{"path_with_namespace": "acme/off", "issues_enabled": false}`),
	})

	found, err := c.Projects(context.Background(), "wid")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "acme/team/widgets", Name: "acme/team/widgets"}}, found)

	found, err = c.Projects(context.Background(), "acme/other")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "acme/other", Name: "acme/other"}}, found)

	for _, query := range []string{"acme/off", "acme/missing"} {
		found, err = c.Projects(context.Background(), query)
		require.NoError(t, err)
		assert.Empty(t, found, query)
	}

	_, err = c.ProjectIssueTypes(context.Background(), "../x")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	types, err := c.ProjectIssueTypes(context.Background(), "acme/team/widgets")
	require.NoError(t, err)
	assert.NotEmpty(t, types)
}

func TestExport(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects/acme%2Fwidgets/issues": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "asc", r.URL.Query().Get("sort"))
			assert.Equal(t, "all", r.URL.Query().Get("state"))
			w.Header().Set("X-Next-Page", "3")
			reply(`[{
				"id": 1001, "iid": 7, "title": "Crash", "state": "closed", "issue_type": "issue", "closed_at": "2026-01-05T10:00:00Z",
				"web_url": "https://h/acme/widgets/-/issues/7", "references": {"full": "acme/widgets#7"},
				"labels": ["P1"], "description": "text", "user_notes_count": 3, "weight": 5,
				"author": {"id": 1, "username": "ann", "name": "Ann A"},
				"assignees": [{"id": 2, "username": "bob", "name": ""}],
				"milestone": {"id": 9, "title": "v1", "state": "closed", "due_date": "2026-02-01"}
			}]`)(w, r)
		},
		"/api/v4/projects/acme%2Fwidgets/issues/7/notes": reply(`[
			{"id": 1, "body": "moved to v1", "system": true},
			{"id": 2, "body": "first", "author": {"id": 1, "username": "ann", "name": "Ann A"}},
			{"id": 3, "body": "secret", "internal": true, "author": {"id": 2, "username": "bob"}}
		]`),
		"/api/v4/markdown": func(w http.ResponseWriter, r *http.Request) {
			reply(`{"html": "<p>rendered</p>"}`)(w, r)
		},
	})

	page, err := c.Export(context.Background(), "acme/widgets", "2")
	require.NoError(t, err)
	assert.Equal(t, "3", page.NextCursor)
	require.Len(t, page.Items, 1)
	item := page.Items[0]
	assert.Equal(t, "acme/widgets#7", item.Key)
	assert.Equal(t, "Closed", item.Status)
	assert.Equal(t, thunderdome.ItemCategoryDone, item.StatusCategory)
	assert.Equal(t, "High", item.Priority)
	assert.Equal(t, "5", item.StoryPoints)
	assert.Equal(t, "<p>rendered</p>", item.DescriptionHTML)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "2", Name: "bob"}, item.Assignee)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "1", Name: "Ann A"}, item.Reporter)
	require.Len(t, item.Releases, 1)
	assert.True(t, item.Releases[0].Released)
	assert.Equal(t, 2026, item.Releases[0].ReleaseDate.Year())
	require.Len(t, item.Comments, 1, "what GitLab writes about changes isn't a comment")
	assert.Equal(t, "2", item.Comments[0].ID)
	assert.Equal(t, 1, item.CommentsRestricted, "an internal note would be seen by everyone here")
	assert.Equal(t, 1, item.CommentsOver, "the comment GitLab counts but didn't give")
	assert.Equal(t, 1, item.CommentCount)

	t.Run("what isn't a project", func(t *testing.T) {
		_, err := c.Export(context.Background(), "widgets", "")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
}

func TestFetch(t *testing.T) {
	offsite := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"), "the token never goes off the site")
		_, _ = w.Write([]byte("x"))
	}))
	t.Cleanup(offsite.Close)

	c, server := serve(t, map[string]http.HandlerFunc{
		"/uploads/a.png": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer secret-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte("png"))
		},
		"/uploads/big.png": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("0123456789")) },
		"/uploads/moved.png": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, offsite.URL+"/x.png", http.StatusFound)
		},
		"/uploads/busy.png": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) },
		"/uploads/gone.png": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
	})
	ctx := context.Background()

	data, err := c.Fetch(ctx, server.URL+"/uploads/a.png", 100)
	require.NoError(t, err)
	assert.Equal(t, "png", string(data))

	_, err = c.Fetch(ctx, server.URL+"/uploads/big.png", 5)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
	_, err = c.Fetch(ctx, offsite.URL+"/x.png", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchForeign)
	_, err = c.Fetch(ctx, server.URL+"/uploads/moved.png", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable, "a redirect off the site isn't followed")
	_, err = c.Fetch(ctx, server.URL+"/uploads/gone.png", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)

	_, err = c.Fetch(ctx, server.URL+"/uploads/busy.png", 100)
	require.Error(t, err)
	assert.True(t, c.IsTemporary(err))
	assert.False(t, c.IsTemporary(thunderdome.ErrFetchUnavailable))
}

func TestHTML(t *testing.T) {
	const site = "https://git.example.com"
	rendered := `<h2><a class="anchor" href="#t" aria-hidden="true"></a>Title</h2>` +
		`<p><gl-emoji data-name="smile">😄</gl-emoji> <a href="#t">here</a> <a href="/acme/widgets">repo</a></p>` +
		`<p><a class="no-attachment-icon" href="/uploads/abc/a.png"><img class="lazy" data-src="/uploads/abc/a.png" src="data:image/gif;base64,R0lG" alt="shot"></a></p>` +
		`<p><img src="https://elsewhere.test/b.png" alt="away"></p>` +
		`<ul><li><input type="checkbox" checked disabled> done</li></ul>`

	t.Run("images become links", func(t *testing.T) {
		out := portableHTML(rendered, site)
		assert.NotContains(t, out, "<img")
		assert.NotContains(t, out, "anchor")
		assert.NotContains(t, out, "gl-emoji")
		assert.Contains(t, out, `<a href="`+site+`/acme/widgets">repo</a>`)
		assert.Contains(t, out, "☑ done")
		assert.Contains(t, out, "😄 here", "a link inside the text it was written in is just text")
	})

	t.Run("pictures of the site are kept to be copied", func(t *testing.T) {
		out, kept := imagesOf(rendered, site)
		assert.Equal(t, 1, kept)
		assert.Contains(t, out, `<img src="`+site+`/uploads/abc/a.png" alt="shot"`)
		assert.NotContains(t, out, `<img src="https://elsewhere`)
	})

	t.Run("none", func(t *testing.T) {
		out, kept := imagesOf("<p>text</p>", site)
		assert.Empty(t, out)
		assert.Zero(t, kept)
	})
}
