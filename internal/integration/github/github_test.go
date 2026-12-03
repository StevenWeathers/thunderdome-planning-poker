package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// serve starts a GitHub Enterprise Server, which is where the API is under the site's own address
func serve(t *testing.T, routes map[string]http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, handler)
	}
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	opened, err := Provider{}.Open(thunderdome.Connection{Provider: thunderdome.ProviderGitHub, BaseURL: server.URL},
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
		{"github.com", "https://github.com", "https://api.github.com", "https://github.com"},
		{"github.com typed with its API", "https://api.github.com/", "https://api.github.com", "https://github.com"},
		{"data residency", "https://octo.ghe.com", "https://api.octo.ghe.com", "https://octo.ghe.com"},
		{"data residency typed with its API", "https://api.octo.ghe.com", "https://api.octo.ghe.com", "https://octo.ghe.com"},
		{"server", "https://git.example.com", "https://git.example.com/api/v3", "https://git.example.com"},
		{"server typed with its API", "https://git.example.com:8443/api/v3/", "https://git.example.com:8443/api/v3", "https://git.example.com:8443"},
		{"server under a path", "http://example.com/github", "http://example.com/github/api/v3", "http://example.com/github"},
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
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/user": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer secret-token", r.Header.Get("Authorization"))
			assert.NotEmpty(t, r.Header.Get("User-Agent"))
			assert.Contains(t, r.Header.Get("Accept"), "application/vnd.github")
			reply(`{"id": 42, "login": "octocat"}`)(w, r)
		}})

		account, err := c.Verify(context.Background())
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ExternalAccount{ID: "42", Name: "octocat"}, account)
	})

	t.Run("a rejected token", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/user": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
		}})

		_, err := c.Verify(context.Background())
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("a rate limit, which also comes as forbidden", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/user": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "30")
			http.Error(w, `{"message":"You have exceeded a secondary rate limit"}`, http.StatusForbidden)
		}})

		_, err := c.Verify(context.Background())
		var limited *thunderdome.RateLimitedError
		require.ErrorAs(t, err, &limited)
		assert.Equal(t, "30s", limited.After.String())
	})

	t.Run("a refusal for lacking access is not a rate limit", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/user": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"Resource not accessible by personal access token"}`, http.StatusForbidden)
		}})

		_, err := c.Verify(context.Background())
		var limited *thunderdome.RateLimitedError
		require.Error(t, err)
		assert.NotErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
		assert.False(t, errors.As(err, &limited))
	})
}

const issueJSON = `{
	"id": 1001, "number": 7, "title": " Crash on save ", "state": "open",
	"html_url": "https://git.example.com/acme/widgets/issues/7",
	"repository_url": "https://git.example.com/api/v3/repos/acme/widgets",
	"labels": [{"name": "bug"}, {"name": "priority: high"}],
	"body": "It **crashes**", "body_html": "<p>It <strong>crashes</strong> <a href=\"/acme/widgets/pull/9\">#9</a></p>"
}`

func TestSearch(t *testing.T) {
	var seen string
	c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/search/issues": func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.Query().Get("q") + "|" + r.URL.Query().Get("page")
		w.Header().Set("Link", `<https://x/search/issues?page=2>; rel="next"`)
		reply(`{"items": [`+issueJSON+`]}`)(w, r)
	}})

	page, err := c.Search(context.Background(), "repo:acme/widgets label:bug", "")
	require.NoError(t, err)
	assert.Equal(t, "repo:acme/widgets label:bug is:issue|1", seen, "pull requests are left out unless asked for")
	assert.Equal(t, "2", page.NextCursor)
	require.Len(t, page.Issues, 1)
	assert.Equal(t, thunderdome.ExternalIssue{
		ID: "1001", Key: "acme/widgets#7", ContainerKey: "acme/widgets", Title: "Crash on save", Type: "Bug",
		Priority: "High", URL: "https://git.example.com/acme/widgets/issues/7",
	}, page.Issues[0])

	_, err = c.Search(context.Background(), "repo:acme/widgets is:pr", "2")
	require.NoError(t, err)
	assert.Equal(t, "repo:acme/widgets is:pr|2", seen, "a search that names what it wants is left as it is")

	t.Run("the last page", func(t *testing.T) {
		_, err := c.Search(context.Background(), "x", "11")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
	t.Run("an empty search", func(t *testing.T) {
		_, err := c.Search(context.Background(), "  ", "")
		var rejected *thunderdome.IssueQueryError
		assert.ErrorAs(t, err, &rejected)
	})
}

func TestSearchExplainsAQueryGitHubRejects(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/search/issues": func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"Validation Failed","errors":[{"message":"The listed users cannot be searched"}]}`,
			http.StatusUnprocessableEntity)
	}})

	_, err := c.Search(context.Background(), "author:nobody", "")
	var rejected *thunderdome.IssueQueryError
	require.ErrorAs(t, err, &rejected)
	assert.Equal(t, "The listed users cannot be searched", rejected.Message)
}

func TestGet(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v3/repos/acme/widgets/issues/7": reply(issueJSON),
		"/api/v3/repos/acme/widgets/issues/8": reply(strings.Replace(issueJSON, `"number": 7`, `"number": 8`, 1)),
		"/api/v3/repos/acme/widgets/issues/9": func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		},
	})

	t.Run("in the order asked for, with descriptions", func(t *testing.T) {
		issues, err := c.Get(context.Background(), []string{"acme/widgets#8", "acme/widgets#7"})
		require.NoError(t, err)
		require.Len(t, issues, 2)
		assert.Equal(t, "acme/widgets#8", issues[0].Key)
		assert.Equal(t, "acme/widgets#7", issues[1].Key)
		assert.Equal(t,
			`<p>It <strong>crashes</strong> <a href="`+c.web+`/acme/widgets/pull/9">#9</a></p>`, issues[1].DescriptionHTML)
	})
	t.Run("an issue that isn't there", func(t *testing.T) {
		_, err := c.Get(context.Background(), []string{"acme/widgets#7", "acme/widgets#9"})
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
	t.Run("what isn't a key", func(t *testing.T) {
		for _, key := range []string{"widgets#7", "acme/widgets", "acme/widgets#7/../../x", "acme/widgets#", "#7"} {
			_, err := c.Get(context.Background(), []string{key})
			assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
		}
	})
}

func TestGetFallsBackToTheMarkdown(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{"/api/v3/repos/acme/widgets/issues/7": reply(
		`{"id": 1, "number": 7, "title": "x", "body": "a <b>\nc", "repository_url": "https://h/api/v3/repos/acme/widgets"}`)})

	issues, err := c.Get(context.Background(), []string{"acme/widgets#7"})
	require.NoError(t, err)
	assert.Equal(t, "<p>a &lt;b&gt;<br/>c</p>", issues[0].DescriptionHTML)
}

func TestProjects(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v3/user/repos": reply(`[{"full_name": "acme/widgets", "has_issues": true},
			{"full_name": "acme/website", "has_issues": true}, {"full_name": "acme/widgets-wiki", "has_issues": false}]`),
		"/api/v3/repos/other/thing": reply(`{"full_name": "other/thing", "has_issues": true}`),
	})

	found, err := c.Projects(context.Background(), "WIDG")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "acme/widgets", Name: "acme/widgets"}}, found,
		"repositories without issues are left out")

	found, err = c.Projects(context.Background(), "other/thing")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "other/thing", Name: "other/thing"}}, found)

	found, err = c.Projects(context.Background(), "nobody/nothing")
	require.NoError(t, err)
	assert.Empty(t, found, "a repository that can't be seen is not an error")
}

func TestExport(t *testing.T) {
	const page = `[
		{"id": 1, "number": 1, "title": "Done", "state": "closed", "state_reason": "not_planned",
		 "html_url": "https://h/acme/widgets/issues/1", "repository_url": "https://h/api/v3/repos/acme/widgets",
		 "body": "text", "closed_at": "2026-01-02T03:04:05Z", "created_at": "2026-01-01T00:00:00Z",
		 "labels": [{"name": "enhancement"}, {"name": "P1"}], "comments": 2,
		 "user": {"login": "reporter"}, "assignee": {"login": "doer"},
		 "milestone": {"number": 3, "title": "v1.0", "state": "closed", "due_on": "2026-02-01T00:00:00Z"},
		 "parent_issue_url": "https://h/api/v3/repos/acme/widgets/issues/12"},
		{"id": 2, "number": 2, "title": "A pull request", "state": "open", "pull_request": {},
		 "repository_url": "https://h/api/v3/repos/acme/widgets"},
		{"id": 3, "number": 3, "title": "Open", "state": "open", "type": {"name": "Task"},
		 "repository_url": "https://h/api/v3/repos/acme/widgets", "comments": 0}
	]`
	var commentRequests int
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v3/repos/acme/widgets/issues": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "all", r.URL.Query().Get("state"))
			assert.Equal(t, "asc", r.URL.Query().Get("direction"))
			w.Header().Set("Link", `<https://h/next>; rel="next"`)
			reply(page)(w, r)
		},
		"/api/v3/repos/acme/widgets/issues/1/comments": func(w http.ResponseWriter, r *http.Request) {
			commentRequests++
			reply(`[{"id": 10, "body": "first", "user": {"login": "doer"}, "created_at": "2026-01-01T10:00:00Z"},
				{"id": 11, "body": "", "body_html": "", "user": {"login": "doer"}}]`)(w, r)
		},
	})

	got, err := c.Export(context.Background(), "acme/widgets", "")
	require.NoError(t, err)
	assert.Equal(t, "2", got.NextCursor)
	assert.Equal(t, 1, commentRequests, "only an issue that has comments is asked for them")
	require.Len(t, got.Items, 2, "pull requests are left out")

	done := got.Items[0]
	assert.Equal(t, "acme/widgets#1", done.Key)
	assert.Equal(t, "Feature", done.Type)
	assert.Equal(t, "Closed (not planned)", done.Status)
	assert.Equal(t, thunderdome.ItemCategoryDone, done.StatusCategory)
	assert.Equal(t, "High", done.Priority)
	assert.Equal(t, 3, done.PriorityRank)
	assert.Equal(t, "acme/widgets#12", done.ParentKey)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "doer", Name: "doer"}, done.Assignee)
	assert.Equal(t, "reporter", done.Reporter.ID)
	assert.False(t, done.ResolvedAt.IsZero())
	assert.Equal(t, "<p>text</p>", done.DescriptionHTML)
	require.Len(t, done.Releases, 1)
	assert.Equal(t, "v1.0", done.Releases[0].Name)
	assert.True(t, done.Releases[0].Released)
	assert.Equal(t, []string{"enhancement", "P1"}, done.Labels)
	require.Len(t, done.Comments, 1)
	assert.Equal(t, "<p>first</p>", done.Comments[0].BodyHTML)
	assert.Equal(t, 1, done.CommentCount)
	assert.Equal(t, 1, done.CommentsOver, "an empty comment is counted as left out")
	assert.Len(t, done.CommentAuthors, 1)

	open := got.Items[1]
	assert.Equal(t, "Task", open.Type)
	assert.Equal(t, "Open", open.Status)
	assert.Equal(t, thunderdome.ItemCategoryToDo, open.StatusCategory)
	assert.NotNil(t, open.Comments, "lists are never null in what is stored")
	assert.NotNil(t, open.Attachments)

	t.Run("what isn't a repository", func(t *testing.T) {
		_, err := c.Export(context.Background(), "acme", "")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
		_, err = c.Export(context.Background(), "acme/widgets", "x")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	})
}

func TestPriorityAndKind(t *testing.T) {
	tests := []struct {
		labels   []string
		priority string
		rank     int
		kind     string
	}{
		{nil, "", 0, "Issue"},
		{[]string{"Priority: Critical"}, "Highest", 2, "Issue"},
		{[]string{"priority/low", "bug"}, "Low", 5, "Bug"},
		{[]string{"prio-blocker"}, "Blocker", 1, "Issue"},
		{[]string{"P0"}, "Highest", 2, "Issue"},
		{[]string{"P4", "Feature Request"}, "Lowest", 6, "Feature"},
		{[]string{"priority: whenever", "good first issue"}, "", 0, "Issue"},
	}
	for _, tt := range tests {
		var i issue
		for _, name := range tt.labels {
			i.Labels = append(i.Labels, label{Name: name})
		}
		priority, rank := i.priority()
		assert.Equal(t, tt.priority, priority, tt.labels)
		assert.Equal(t, tt.rank, rank, tt.labels)
		assert.Equal(t, tt.kind, i.kind(), tt.labels)
	}

	typed := issue{Type: &typeName{Name: " Bug "}, Labels: []label{{Name: "enhancement"}}}
	assert.Equal(t, "Bug", typed.kind(), "GitHub's own type wins over a label")
}

func TestRewriteHTML(t *testing.T) {
	const web = "https://github.com"
	tests := []struct {
		name       string
		in         string
		portable   string
		withImages string
		kept       int
	}{
		{
			name:     "relative links become absolute",
			in:       `<p><a href="/acme/widgets/issues/3">#3</a> and <a href="https://x.test/y">y</a></p>`,
			portable: `<p><a href="https://github.com/acme/widgets/issues/3">#3</a> and <a href="https://x.test/y">y</a></p>`,
		},
		{
			name:     "heading permalinks and links within the text go",
			in:       `<h2><a id="user-content-t" class="anchor" href="#t"><svg class="octicon"></svg></a>Title</h2><p>see<a href="#user-content-fn-1">1</a></p>`,
			portable: `<h2>Title</h2><p>see1</p>`,
		},
		{
			name:     "emoji, task lists and details become what the editor holds",
			in:       `<p><g-emoji alias="tada">🎉</g-emoji> done</p><ul><li><input type="checkbox" checked disabled> a</li><li><input type="checkbox" disabled> b</li></ul><details><summary>More</summary><p>hidden</p></details>`,
			portable: `<p>🎉 done</p><ul><li>☑ a</li><li>☐ b</li></ul><p><strong>More</strong></p><p>hidden</p>`,
		},
		{
			name:     "code blocks lose their box and the copy button",
			in:       `<div class="highlight highlight-source-go"><pre><code>x := 1</code></pre><div class="zeroclipboard-container"><clipboard-copy value="x"></clipboard-copy></div></div>`,
			portable: `<pre><code>x := 1</code></pre>`,
		},
		{
			name:       "an image of GitHub's is copied where asked, and is a link otherwise",
			in:         `<p><a href="https://github.com/user-attachments/assets/1"><img src="https://github.com/user-attachments/assets/1" alt="shot"></a></p>`,
			portable:   `<p><a href="https://github.com/user-attachments/assets/1">shot</a></p>`,
			withImages: `<p><a href="https://github.com/user-attachments/assets/1"><img src="https://github.com/user-attachments/assets/1" alt="shot" data-full="https://github.com/user-attachments/assets/1"/></a></p>`,
			kept:       1,
		},
		{
			name:     "an image of another site shown through the proxy is a link to where it is",
			in:       `<p><img src="https://camo.githubusercontent.com/abc" data-canonical-src="https://img.example.com/a.png" alt="logo"></p>`,
			portable: `<p><a href="https://img.example.com/a.png">logo</a></p>`,
		},
		{
			name:     "emoji images are dropped",
			in:       `<p>ship <img class="emoji" src="https://github.githubassets.com/e.png" alt=":shipit:"></p>`,
			portable: `<p>ship </p>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.portable, portableHTML(tt.in, web))

			kept, n := rewriteHTML(tt.in, web, true)
			assert.Equal(t, tt.kept, n)
			if tt.withImages != "" {
				assert.Equal(t, tt.withImages, kept)
			}
			images, count := imagesOf(tt.in, web)
			assert.Equal(t, tt.kept, count)
			if count == 0 {
				assert.Empty(t, images, "no images, nothing to copy")
			}
		})
	}
}

func TestFetch(t *testing.T) {
	var sent string
	c, server := serve(t, map[string]http.HandlerFunc{
		"/user-attachments/assets/1": func(w http.ResponseWriter, r *http.Request) {
			sent = r.Header.Get("Authorization")
			_, _ = w.Write([]byte("PNGDATA"))
		},
		"/user-attachments/assets/gone": func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) },
		"/user-attachments/assets/busy": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		},
		"/user-attachments/assets/away": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://elsewhere.example/a.png", http.StatusFound)
		},
		"/user-attachments/assets/denied": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		},
	})
	ctx := context.Background()

	data, err := c.Fetch(ctx, server.URL+"/user-attachments/assets/1", 1024)
	require.NoError(t, err)
	assert.Equal(t, "PNGDATA", string(data))
	assert.Equal(t, "Bearer secret-token", sent, "the site is given the token")

	_, err = c.Fetch(ctx, server.URL+"/user-attachments/assets/1", 3)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)

	for _, foreign := range []string{
		"https://example.com/a.png", "https://camo.githubusercontent.com/a", "https://x.githubusercontent.com/a",
	} {
		_, err = c.Fetch(ctx, foreign, 1024)
		assert.ErrorIs(t, err, thunderdome.ErrFetchForeign, "%s is not the site's, and githubusercontent.com is only for github.com", foreign)
	}

	_, err = c.Fetch(ctx, server.URL+"/user-attachments/assets/gone", 1024)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)

	_, err = c.Fetch(ctx, server.URL+"/user-attachments/assets/away", 1024)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable, "a redirect off the site over HTTP is refused")

	_, err = c.Fetch(ctx, server.URL+"/user-attachments/assets/denied", 1024)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable, "a web page refusing says nothing of the token")
	assert.False(t, c.IsTemporary(err))

	_, err = c.Fetch(ctx, server.URL+"/user-attachments/assets/busy", 1024)
	require.Error(t, err)
	assert.True(t, c.IsTemporary(err))
}

func TestFetchGivesGitHubComsFilesNoToken(t *testing.T) {
	site, _ := url.Parse("https://github.com")
	for address, want := range map[string]bool{
		"https://github.com/user-attachments/assets/1":                true,
		"https://user-images.githubusercontent.com/1/a.png":           true,
		"https://private-user-images.githubusercontent.com/1/a.png?x": true,
		"http://user-images.githubusercontent.com/1/a.png":            false,
		"https://camo.githubusercontent.com/abc":                      false,
		"https://evilgithubusercontent.com/a":                         false,
		"https://example.com/a.png":                                   false,
	} {
		assert.Equal(t, want, copyable(site, address), address)
	}

	enterprise, _ := url.Parse("https://git.example.com")
	assert.True(t, copyable(enterprise, "https://git.example.com/user-attachments/assets/1"))
	assert.False(t, copyable(enterprise, "https://user-images.githubusercontent.com/1/a.png"),
		"the file hosts of github.com are not an Enterprise Server's")
}
