package jira_test

import (
	"context"
	"fmt"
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

func TestExportingAttachments(t *testing.T) {
	// an issue with a few files, and one with more than are imported
	attached := func(n int) string {
		files := make([]string, n)
		for i := range files {
			files[i] = fmt.Sprintf(`{"id":"%d","filename":"file%d.txt","mimeType":"text/plain","size":%d,`+
				`"content":"https://jira.example.com/secure/attachment/%d/file%d.txt",`+
				`"author":{"accountId":"acc-1","displayName":"Ada"},"created":"2026-01-02T03:04:05.000+0000"}`,
				i+1, i+1, 10*(i+1), i+1, i+1)
		}

		return strings.Join(files, ",")
	}
	body := func(extra string) string {
		return `{"issues":[` +
			`{"id":"1","key":"ABC-1","fields":{"summary":"Has files","issuetype":{"name":"Task"},` +
			`"status":{"name":"Open","statusCategory":{"key":"new"}},"attachment":[` + attached(2) + `,{"id":"9","filename":"x"}]}},` +
			`{"id":"2","key":"ABC-2","fields":{"summary":"Has many","issuetype":{"name":"Task"},` +
			`"status":{"name":"Open","statusCategory":{"key":"new"}},"attachment":[` + attached(thunderdome.ImportMaxAttachmentsPerItem+3) + `]}},` +
			`{"id":"3","key":"ABC-3","fields":{"summary":"None","issuetype":{"name":"Task"},` +
			`"status":{"name":"Open","statusCategory":{"key":"new"}},"attachment":[]}}]` + extra
	}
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
			search: "search", tail: `,"total":3}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/rest/api/" + tt.version + "/field":
					_, _ = w.Write([]byte(`[]`))
				case "/rest/api/" + tt.version + "/" + tt.search:
					assert.Contains(t, r.URL.Query().Get("fields"), "attachment")
					_, _ = w.Write([]byte(body(tt.tail)))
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
			require.Len(t, page.Items, 3)
			first := page.Items[0]
			// the one with no address is not a file to fetch
			require.Len(t, first.Attachments, 2)
			got := first.Attachments[0]
			assert.True(t, got.CreatedAt.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
			got.CreatedAt = time.Time{}
			assert.Equal(t, thunderdome.ImportAttachment{
				ID: "1", Name: "file1.txt", ContentType: "text/plain", Size: 10,
				URL:    "https://jira.example.com/secure/attachment/1/file1.txt",
				Author: &thunderdome.ImportPerson{ID: "acc-1", Name: "Ada"},
			}, got)
			assert.Zero(t, first.AttachmentsOver)

			many := page.Items[1]
			assert.Len(t, many.Attachments, thunderdome.ImportMaxAttachmentsPerItem)
			assert.Equal(t, 3, many.AttachmentsOver, "the others are counted")

			assert.NotNil(t, page.Items[2].Attachments, "none is an empty list, not null")
			assert.Empty(t, page.Items[2].Attachments)
		})
	}
}

func TestExportingPicturesOfDescriptionsAndComments(t *testing.T) {
	issues := `{"issues":[
		{"id":"1","key":"ABC-1","fields":{"summary":"Pictures","issuetype":{"name":"Task"},
			"status":{"name":"Open","statusCategory":{"key":"new"}},
			"comment":{"total":2,"startAt":0,"maxResults":50,"comments":[
				{"id":"10","body":"x","created":"2026-01-02T03:04:05.000+0000"},
				{"id":"11","body":"y","created":"2026-01-02T03:04:06.000+0000"}]}},
		"renderedFields":{"description":"<p>Look <img src=\"/secure/attachment/1/a.png\" alt=\"a\"/> and <img src=\"https://elsewhere.example.com/b.png\"/></p>",
			"comment":{"comments":[
				{"id":"10","body":"<p><img src=\"/secure/attachment/2/c.png\" alt=\"c\"/></p>"},
				{"id":"11","body":"<p>No picture</p>"}]}}},
		{"id":"2","key":"ABC-2","fields":{"summary":"None","issuetype":{"name":"Task"},
			"status":{"name":"Open","statusCategory":{"key":"new"}}},
		"renderedFields":{"description":"<p>Plain</p>"}}],"total":2}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/api/2/field":
			_, _ = w.Write([]byte(`[]`))
		case "/rest/api/2/search":
			_, _ = w.Write([]byte(issues))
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
	require.Len(t, page.Items, 2)
	first := page.Items[0]
	// the picture of Jira's own site is kept to be copied, the other is not Jira's to copy
	assert.Contains(t, first.DescriptionImagesHTML, `<img src="`+server.URL+`/secure/attachment/1/a.png"`)
	assert.NotContains(t, first.DescriptionImagesHTML, `<img src="https://elsewhere`)
	// the text that is shown without them still has links
	assert.NotContains(t, first.DescriptionHTML, "<img")
	require.Len(t, first.Comments, 2)
	assert.Contains(t, first.Comments[0].ImagesHTML, "/secure/attachment/2/c.png")
	assert.Empty(t, first.Comments[1].ImagesHTML, "a comment with no picture has no second text")
	assert.Equal(t, 2, first.Pictures)

	assert.Empty(t, page.Items[1].DescriptionImagesHTML)
	assert.Zero(t, page.Items[1].Pictures)
}

func TestExportingThePriorityOrder(t *testing.T) {
	issues := `{"issues":[
		{"id":"1","key":"ABC-1","fields":{"summary":"A","issuetype":{"name":"Task"},"priority":{"name":"Low"},
			"status":{"name":"Open","statusCategory":{"key":"new"}}}},
		{"id":"2","key":"ABC-2","fields":{"summary":"B","issuetype":{"name":"Task"},"priority":{"name":"Custom"},
			"status":{"name":"Open","statusCategory":{"key":"new"}}}},
		{"id":"3","key":"ABC-3","fields":{"summary":"C","issuetype":{"name":"Task"},"priority":null,
			"status":{"name":"Open","statusCategory":{"key":"new"}}}}],"total":3}`

	for _, listed := range []bool{true, false} {
		name := "from the site's list"
		if !listed {
			name = "for a site that won't give it"
		}
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.URL.Path == "/rest/api/2/field":
					_, _ = w.Write([]byte(`[]`))
				case r.URL.Path == "/rest/api/2/priority" && listed:
					_, _ = w.Write([]byte(`[{"name":"Highest"},{"name":"High"},{"name":"Medium"},{"name":"Low"},{"name":"Lowest"}]`))
				case r.URL.Path == "/rest/api/2/search":
					_, _ = w.Write([]byte(issues))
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
			require.Len(t, page.Items, 3)
			if listed {
				assert.Equal(t, 4, page.Items[0].PriorityRank, "Low is the fourth of five")
			} else {
				assert.Zero(t, page.Items[0].PriorityRank)
			}
			assert.Zero(t, page.Items[1].PriorityRank, "one the site doesn't list has none")
			assert.Zero(t, page.Items[2].PriorityRank)
			assert.Equal(t, "Low", page.Items[0].Priority, "importing is not stopped for it")
		})
	}
}
