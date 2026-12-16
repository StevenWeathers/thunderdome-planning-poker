package wikiimport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	apiHome  = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	apiChild = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
)

func rich(text string, extra string) string {
	return `{"type":"text","plain_text":"` + text + `","href":null,"annotations":{` + extra + `}}`
}

func block(id string, kind string, content string, children bool) string {
	has := "false"
	if children {
		has = "true"
	}
	return `{"id":"` + id + `","type":"` + kind + `","has_children":` + has + `,"archived":false,"` + kind + `":` + content + `}`
}

func results(blocks ...string) string {
	return `{"results":[` + strings.Join(blocks, ",") + `],"has_more":false}`
}

// notionServer answers as Notion does for a page with another under it
func notionServer(t *testing.T, tokens *[]string) *httptest.Server {
	t.Helper()
	title := func(name string) string {
		return `"properties":{"Name":{"type":"title","title":[` + rich(name, "") + `]}}`
	}
	answers := map[string]string{
		"GET /v1/pages/" + apiHome:  `{"id":"` + apiHome + `","archived":false,"parent":{"type":"workspace"},` + title("Home") + `}`,
		"GET /v1/pages/" + apiChild: `{"id":"` + apiChild + `","archived":false,"parent":{"type":"page_id","page_id":"` + apiHome + `"},` + title("Child") + `}`,
		"GET /v1/blocks/" + apiHome + "/children": results(
			block("b1", "heading_1", `{"rich_text":[`+rich("Welcome", "")+`]}`, false),
			block("b2", "paragraph", `{"rich_text":[`+rich("Some ", "")+`,`+rich("bold", `"bold":true`)+`,{"type":"text","plain_text":" link","href":"https://www.notion.so/Child-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","annotations":{}},{"type":"text","plain_text":" gone","href":"https://www.notion.so/Missing-cccccccccccccccccccccccccccccccc","annotations":{}}]}`, false),
			block("b3", "bulleted_list_item", `{"rich_text":[`+rich("one", "")+`]}`, false),
			block("b4", "bulleted_list_item", `{"rich_text":[`+rich("two", "")+`]}`, false),
			block("b5", "to_do", `{"rich_text":[`+rich("task", "")+`],"checked":true}`, false),
			block("b6", "code", `{"rich_text":[`+rich("a < b", "")+`],"language":"go"}`, false),
			block("b7", "image", `{"type":"file","file":{"url":"https://prod-files.s3.us-west-2.amazonaws.com/x.png"},"caption":[]}`, false),
			block("b8", "image", `{"type":"file","file":{"url":"https://evil.example.com/x.png"},"caption":[]}`, false),
			block(apiChild, "child_page", `{"title":"Child"}`, false),
			block("b10", "child_database", `{"title":"Tasks"}`, false),
			block("b11", "synced_block", `{"synced_from":{"block_id":"x"}}`, false),
			block("b12", "toggle", `{"rich_text":[`+rich("More", "")+`]}`, true),
		),
		"GET /v1/blocks/b12/children":              results(block("c1", "paragraph", `{"rich_text":[`+rich("Inside", "")+`]}`, false)),
		"GET /v1/blocks/" + apiChild + "/children": results(block("d1", "paragraph", `{"rich_text":[`+rich("Words", "")+`]}`, false)),
		"POST /v1/search": `{"results":[` +
			`{"id":"` + apiHome + `","archived":false,"parent":{"type":"workspace"},` + title("Home") + `},` +
			`{"id":"` + apiChild + `","archived":false,"parent":{"type":"page_id","page_id":"` + apiHome + `"},` + title("Child") + `}` +
			`],"has_more":false}`,
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// the file is signed, and is asked for without the token
		if r.URL.Path == "/x.png" {
			assert.Empty(t, r.Header.Get("Authorization"))
			_, _ = w.Write([]byte("png"))
			return
		}
		*tokens = append(*tokens, r.Header.Get("Authorization"))
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		answer, ok := answers[r.Method+" "+r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(answer))
	}))
}

func TestNotionAPIImport(t *testing.T) {
	var tokens []string
	server := notionServer(t, &tokens)
	defer server.Close()

	api := NewNotionAPI(context.Background(), "secret-token", server.URL, server.Client(), 0)
	// the files Notion keeps are on another host
	api.client.Transport = hostRewriter{to: server.URL}
	api.Choose([]string{apiHome})
	pages, result, err := Build(context.Background(), api, &keeper{}, options())
	require.NoError(t, err)

	require.Len(t, pages, 2)
	home, child := pages[0], pages[1]
	assert.Equal(t, "Home", home.Title)
	assert.Equal(t, home.ID, child.ParentID)
	assert.Contains(t, home.BodyHTML, "<h1>Welcome</h1>")
	assert.Contains(t, home.BodyHTML, "<strong>bold</strong>")
	assert.Contains(t, home.BodyHTML, `<a href="/wiki/`+child.ID+`"> link</a>`, "a link to a page that came across")
	assert.Contains(t, home.BodyHTML, `<a href="https://www.notion.so/cccccccccccccccccccccccccccccccc"> gone</a>`)
	assert.Contains(t, home.BodyHTML, "<ul><li>one</li><li>two</li></ul>")
	assert.Contains(t, home.BodyHTML, `aria-checked="true"`)
	assert.Contains(t, home.BodyHTML, `<pre data-language="go">a &lt; b</pre>`)
	assert.Contains(t, home.BodyHTML, "<details><summary>More</summary><p>Inside</p></details>")
	assert.Contains(t, child.BodyHTML, "<p>Words</p>")
	assert.Equal(t, 1, result.Images)
	assert.Equal(t, 1, result.SkippedImages, "an address that isn't one of Notion's isn't fetched")
	assert.NotContains(t, home.BodyHTML, "evil.example.com")
	assert.Equal(t, []string{"Tasks"}, result.SkippedDatabases)
	assert.Equal(t, 1, result.SkippedBlocks, "synced content")
	for _, header := range tokens {
		assert.Equal(t, "Bearer secret-token", header)
	}
}

func TestNotionAPISearch(t *testing.T) {
	var tokens []string
	server := notionServer(t, &tokens)
	defer server.Close()

	found, err := NewNotionAPI(context.Background(), "secret-token", server.URL, server.Client(), 0).Search()
	require.NoError(t, err)
	assert.Equal(t, []NotionPage{
		{ID: apiHome, Title: "Home"}, {ID: apiChild, Title: "Child", ParentID: apiHome},
	}, found)

	_, err = NewNotionAPI(context.Background(), "wrong", server.URL, server.Client(), 0).Search()
	assert.ErrorIs(t, err, ErrNotionToken)

	api := NewNotionAPI(context.Background(), "secret-token", server.URL, server.Client(), 0)
	api.Choose([]string{"dddddddd-dddd-dddd-dddd-dddddddddddd"})
	_, err = api.Pages(10)
	assert.ErrorIs(t, err, ErrNotionPage, "a page the integration wasn't given")
}

func TestNotionAPIUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	_, err := NewNotionAPI(context.Background(), "secret-token", server.URL, server.Client(), 0).Search()
	assert.ErrorIs(t, err, ErrUnavailable)
	assert.NotContains(t, err.Error(), "secret-token")

	// the token is never sent where a redirect leads
	var leaked string
	elsewhere := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("Authorization")
	}))
	defer elsewhere.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL, http.StatusFound)
	}))
	defer redirect.Close()
	_, err = NewNotionAPI(context.Background(), "secret-token", redirect.URL, redirect.Client(), 0).Search()
	assert.Error(t, err)
	assert.Empty(t, leaked)
}

func TestNotionPageLink(t *testing.T) {
	assert.Equal(t, "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
		notionPageLink("https://www.notion.so/team/Child-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb?pvs=4"))
	assert.Equal(t, "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", notionPageLink("/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"))
	assert.Empty(t, notionPageLink("https://example.com/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"))
	assert.Empty(t, notionPageLink("https://www.notion.so/about"))
}

// hostRewriter sends every request to the test server, as if the file were kept there
type hostRewriter struct{ to string }

func (h hostRewriter) RoundTrip(r *http.Request) (*http.Response, error) {
	target, _ := url.Parse(h.to)
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = target.Scheme, target.Host

	return http.DefaultTransport.RoundTrip(r)
}
