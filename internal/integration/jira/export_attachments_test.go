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
