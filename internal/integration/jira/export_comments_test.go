package jira_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the search shows two of the four comments, and says the issue has four
const commentedIssue = `{"issues":[{"id":"1","key":"ABC-1","fields":{
	"summary":"Talk","issuetype":{"name":"Task"},"status":{"name":"Open","statusCategory":{"key":"new"}},
	"comment":{"total":4,"startAt":0,"maxResults":2,"comments":[
		{"id":"10","author":{"accountId":"acc-1","displayName":"Ada","emailAddress":"ada@example.com"},
			"body":{"type":"doc"},"created":"2026-01-02T03:04:05.000+0000","updated":"2026-01-03T03:04:05.000+0000"},
		{"id":"11","author":{"accountId":"acc-2","displayName":"Bob"},"body":{"type":"doc"},
			"visibility":{"type":"role","value":"Administrators"},"created":"2026-01-02T04:04:05.000+0000"}]}},
	"renderedFields":{"comment":{"comments":[
		{"id":"10","body":"<p>See <a href=\"/browse/ABC-9\">ABC-9</a></p><img src=\"/secure/attachment/1/a.png\" alt=\"a\"/>"},
		{"id":"11","body":"<p>Only admins</p>"}]}}}]`

// the rest, which an issue's own comments are asked for
const moreComments = `{"total":4,"startAt":2,"comments":[
	{"id":"12","author":{"accountId":"acc-1","displayName":"Ada","emailAddress":"ada@example.com"},"body":{"type":"doc"},
		"renderedBody":"<p>Again</p>","created":"2026-01-04T03:04:05.000+0000","updated":"2026-01-04T03:04:05.000+0000"},
	{"id":"13","author":{"accountId":"acc-3","displayName":"Service agent"},"body":{"type":"doc"},"jsdPublic":false,
		"renderedBody":"<p>Internal note</p>","created":"2026-01-05T03:04:05.000+0000"}]}`

func TestExportingComments(t *testing.T) {
	tests := []struct {
		name     string
		provider integration.Provider
		kind     string
		version  string
		search   string
		tail     string
	}{
		{name: "cloud", provider: providers["cloud"], kind: thunderdome.ProviderJiraCloud, version: "3",
			search: "search/jql", tail: `,"nextPageToken":""}`},
		{name: "data center", provider: providers["data center"], kind: thunderdome.ProviderJiraDataCenter, version: "2",
			search: "search", tail: `,"total":1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/rest/api/" + tt.version + "/field":
					_, _ = w.Write([]byte(`[]`))
				case "/rest/api/" + tt.version + "/" + tt.search:
					assert.Contains(t, r.URL.Query().Get("fields"), "comment")
					_, _ = w.Write([]byte(commentedIssue + tt.tail))
				case "/rest/api/" + tt.version + "/issue/ABC-1/comment":
					asked = append(asked, r.URL.RawQuery)
					_, _ = w.Write([]byte(moreComments))
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			client, err := tt.provider.Open(
				thunderdome.Connection{Provider: tt.kind, BaseURL: server.URL, APIURL: server.URL, Account: "a@example.com"},
				integration.StaticToken("token"), httpx.New(httpx.Options{}))
			require.NoError(t, err)

			page, err := client.(integration.Exporter).Export(context.Background(), "ABC", "")

			require.NoError(t, err)
			require.Len(t, page.Items, 1)
			item := page.Items[0]
			// the rest were asked for, from where the search stopped
			require.Len(t, asked, 1)
			assert.Contains(t, asked[0], "startAt=2")
			assert.Contains(t, asked[0], "expand=renderedBody")

			// those only some people can see are not brought to where more can, nor are internal notes
			assert.Equal(t, 2, item.CommentsRestricted)
			assert.Zero(t, item.CommentsOver)
			require.Len(t, item.Comments, 2)
			assert.Equal(t, item.CommentCount, 2)

			first := item.Comments[0]
			assert.Equal(t, "10", first.ID)
			assert.Equal(t, &thunderdome.ImportPerson{ID: "acc-1", Name: "Ada", Email: "ada@example.com"}, first.Author)
			assert.Contains(t, first.BodyHTML, server.URL+"/browse/ABC-9", "links are whole")
			assert.NotContains(t, first.BodyHTML, "<img", "pictures are links, as in descriptions")
			assert.True(t, first.CreatedAt.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
			assert.True(t, first.UpdatedAt.Equal(time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC)))
			assert.Equal(t, "12", item.Comments[1].ID)
			assert.Contains(t, item.Comments[1].BodyHTML, "Again")

			// each author once
			assert.Equal(t, []thunderdome.ImportPerson{{ID: "acc-1", Name: "Ada", Email: "ada@example.com"}}, item.CommentAuthors)
		})
	}
}

func TestExportingCommentsCapsThemAndShowsDataCenterText(t *testing.T) {
	var many strings.Builder
	for i := 0; i < thunderdome.ImportMaxCommentsPerItem+3; i++ {
		if i > 0 {
			many.WriteString(",")
		}
		many.WriteString(`{"id":"` + string(rune('a'+i%26)) + string(rune('a'+i/26)) + `","author":{"name":"jdoe","displayName":"J Doe"},` +
			`"body":"Line one\nLine <two>","created":"2026-01-02T03:04:05.000+0000"}`)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/api/2/field":
			_, _ = w.Write([]byte(`[]`))
		case "/rest/api/2/search":
			// as many as are asked for, so that none is asked for again
			_, _ = w.Write([]byte(`{"total":1,"issues":[{"id":"1","key":"ABC-1","fields":{"summary":"Many",
				"issuetype":{"name":"Task"},"status":{"name":"Open","statusCategory":{"key":"new"}},
				"comment":{"total":` + "503" + `,"comments":[` + many.String() + `]}}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := providers["data center"].Open(
		thunderdome.Connection{Provider: thunderdome.ProviderJiraDataCenter, BaseURL: server.URL, APIURL: server.URL},
		integration.StaticToken("token"), httpx.New(httpx.Options{}))
	require.NoError(t, err)

	page, err := client.(integration.Exporter).Export(context.Background(), "ABC", "")

	require.NoError(t, err)
	item := page.Items[0]
	assert.Len(t, item.Comments, thunderdome.ImportMaxCommentsPerItem, "the first ones are kept")
	assert.Equal(t, 3, item.CommentsOver)
	// where Jira has only text, it is shown as written, with markup made harmless
	assert.Equal(t, "<p>Line one<br>Line &lt;two&gt;</p>", item.Comments[0].BodyHTML)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "jdoe", Name: "J Doe"}, item.Comments[0].Author)
}
